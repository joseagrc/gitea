// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gitea.dev/models/repo"
	"gitea.dev/modules/git"
	"gitea.dev/modules/git/gitcmd"
	"gitea.dev/modules/git/gitrepo"
	"gitea.dev/modules/util"
)

// cloneMercurialRepo converts a Mercurial repository to a temporary bare Git
// repository using the hg-git extension, then imports that Git repository with
// the normal Gitea Git clone path.
func cloneMercurialRepo(ctx context.Context, remoteURL string, repo *repo.Repository, timeout time.Duration, env []string) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return errors.New("Mercurial imports require the hg executable and the hg-git extension")
	}

	tmpDir, err := os.MkdirTemp("", "gitea-hg-import-")
	if err != nil {
		return fmt.Errorf("create Mercurial conversion directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	hgRepo := filepath.Join(tmpDir, "source")
	gitRepo := filepath.Join(tmpDir, "converted.git")
	if err := runMercurial(ctx, hg, env, timeout, "clone", "--noupdate", remoteURL, hgRepo); err != nil {
		return fmt.Errorf("Mercurial clone failed: %w", err)
	}
	if _, _, err := gitcmd.NewCommand("init").AddDynamicArguments(gitRepo).RunStdString(ctx); err != nil {
		return fmt.Errorf("initialize temporary Git repository: %w", err)
	}
	// hg-git exports Mercurial changesets through bookmarks. A temporary
	// bookmark also makes the conversion work with a local Git destination;
	// pushing directly to a bare repository is not supported by all hg-git
	// versions.
	if err := runMercurial(ctx, hg, env, timeout, "--cwd", hgRepo, "bookmark", "--force", "gitea"); err != nil {
		return fmt.Errorf("create Mercurial conversion bookmark: %w", err)
	}
	if err := runMercurial(ctx, hg, env, timeout, "--config", "extensions.hggit=", "--cwd", hgRepo, "push", gitRepo); err != nil {
		return fmt.Errorf("Mercurial-to-Git conversion failed (hg-git is required): %w", err)
	}
	if err := git.CloneExternalRepo(ctx, gitRepo, repo, git.CloneRepoOptions{
		Mirror:  true,
		Quiet:   true,
		Timeout: timeout,
		Env:     env,
	}); err != nil {
		return fmt.Errorf("clone converted Git repository: %w", err)
	}
	return nil
}

func cloneMercurialMirror(ctx context.Context, remoteURL string, repo *repo.Repository, timeout time.Duration, env []string) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return errors.New("Mercurial mirrors require the hg executable")
	}
	return runMercurial(ctx, hg, env, timeout, "clone", remoteURL, gitrepo.RepoLocalPath(repo.CodeStorageRepo()))
}

// SyncMercurialMirror updates a native Mercurial pull mirror in place.
func SyncMercurialMirror(ctx context.Context, repository *repo.Repository, timeout time.Duration, env []string) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return errors.New("Mercurial mirrors require the hg executable")
	}
	return runMercurial(ctx, hg, env, timeout, "--cwd", gitrepo.RepoLocalPath(repository.CodeStorageRepo()), "pull", "--update")
}

// ConfigureMercurialPath adds or updates a named path used by a native push mirror.
func ConfigureMercurialPath(ctx context.Context, repository *repo.Repository, name, address string) error {
	_ = ctx
	hgrc := filepath.Join(gitrepo.RepoLocalPath(repository.CodeStorageRepo()), ".hg", "hgrc")
	content, err := os.ReadFile(hgrc)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read Mercurial configuration: %w", err)
		}
		content = nil
	}
	lines := strings.Split(string(content), "\n")
	pathSection := -1
	pathEnd := len(lines)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.EqualFold(trimmed, "[paths]") {
			pathSection = i
			continue
		}
		if pathSection >= 0 && i > pathSection && strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			pathEnd = i
			break
		}
	}
	pathLine := name + " = " + address
	if pathSection < 0 {
		if len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, "[paths]", pathLine)
	} else {
		found := false
		for i := pathSection + 1; i < pathEnd; i++ {
			key, _, ok := strings.Cut(lines[i], "=")
			if ok && strings.TrimSpace(key) == name {
				lines[i] = pathLine
				found = true
				break
			}
		}
		if !found {
			lines = append(lines[:pathEnd], append([]string{pathLine}, lines[pathEnd:]...)...)
		}
	}
	if err := os.WriteFile(hgrc, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return fmt.Errorf("write Mercurial path: %w", err)
	}
	return nil
}

// PushMercurialMirror pushes all native Mercurial changes to a configured path.
func PushMercurialMirror(ctx context.Context, repository *repo.Repository, remoteName string, timeout time.Duration, env []string) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return errors.New("Mercurial mirrors require the hg executable")
	}
	return runMercurial(ctx, hg, env, timeout, "--cwd", gitrepo.RepoLocalPath(repository.CodeStorageRepo()), "push", remoteName)
}

func initMercurialRepository(ctx context.Context, repoPath string) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return errors.New("Mercurial repositories require the hg executable")
	}
	if err := runMercurial(ctx, hg, nil, 0, "init", repoPath); err != nil {
		return err
	}
	hgrc := filepath.Join(repoPath, ".hg", "hgrc")
	return os.WriteFile(hgrc, []byte("[hooks]\nprechangegroup.gitea = /usr/local/bin/gitea-hg-authorize\n"), 0o644)
}

// mercurialDefaultBranch returns the named branch of the repository tip.
// This is the Mercurial equivalent of Git's symbolic HEAD branch lookup.
func mercurialDefaultBranch(ctx context.Context, repository *repo.Repository) (string, error) {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return "", errors.New("Mercurial repositories require the hg executable")
	}
	output, err := runMercurialOutput(ctx, hg, nil, 30*time.Second,
		"--cwd", gitrepo.RepoLocalPath(repository.CodeStorageRepo()),
		"log", "--rev", "tip", "--template", "{branch}\\n")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func runMercurial(ctx context.Context, executable string, env []string, timeout time.Duration, args ...string) error {
	_, err := runMercurialOutput(ctx, executable, env, timeout, args...)
	return err
}

func runMercurialOutput(ctx context.Context, executable string, env []string, timeout time.Duration, args ...string) ([]byte, error) {
	cmdCtx := ctx
	cancel := func() {}
	if timeout > 0 {
		cmdCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, executable, args...)
	cmd.Env = append(os.Environ(), env...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if errors.Is(cmdCtx.Err(), context.DeadlineExceeded) {
			return nil, context.DeadlineExceeded
		}
		return nil, util.SanitizeErrorCredentialURLs(fmt.Errorf("%w: %s", err, string(output)))
	}
	return output, nil
}
