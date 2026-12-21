// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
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
	if _, _, err := gitcmd.NewCommand("init").AddOptionValues("--bare", gitRepo).RunStdString(ctx); err != nil {
		return fmt.Errorf("initialize temporary Git repository: %w", err)
	}

	gitURL := (&url.URL{Scheme: "git+file", Path: gitRepo}).String()
	if err := runMercurial(ctx, hg, env, timeout, "--cwd", hgRepo, "push", gitURL); err != nil {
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
	file, err := os.OpenFile(hgrc, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("open Mercurial configuration: %w", err)
	}
	defer file.Close()
	if _, err := fmt.Fprintf(file, "\n[paths]\n%s = %s\n", name, address); err != nil {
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

func runMercurial(ctx context.Context, executable string, env []string, timeout time.Duration, args ...string) error {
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
			return context.DeadlineExceeded
		}
		return util.SanitizeErrorCredentialURLs(fmt.Errorf("%w: %s", err, string(output)))
	}
	return nil
}
