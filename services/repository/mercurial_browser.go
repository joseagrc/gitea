// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"sort"
	"strings"
	"time"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/git/gitrepo"
)

// MercurialBrowserEntry is one file or directory visible at a repository path.
type MercurialBrowserEntry struct {
	Name  string
	Path  string
	IsDir bool
}

// MercurialBrowserRevision contains the small revision summary shown by the web browser.
type MercurialBrowserRevision struct {
	Revision    string
	Node        string
	Branch      string
	Author      string
	Date        string
	Description string
}

// MercurialBrowserData is the read-only data needed by the native Mercurial page.
type MercurialBrowserData struct {
	Revision      string
	Path          string
	Entries       []MercurialBrowserEntry
	File          bool
	Content       string
	History       []MercurialBrowserRevision
	Branches      []string
	CurrentBranch string
	Readme        string
}

const mercurialBrowserTimeout = 30 * time.Second

// GetMercurialBrowserData reads a Mercurial manifest, file, and revision history
// without creating a Git representation of the repository.
func GetMercurialBrowserData(ctx context.Context, repository *repo_model.Repository, revision, treePath string) (*MercurialBrowserData, error) {
	if repository.Backend != repo_model.RepositoryBackendMercurial {
		return nil, errors.New("repository is not Mercurial")
	}
	revision = strings.TrimSpace(revision)
	if revision == "" {
		revision = "tip"
	}
	treePath, err := cleanMercurialBrowserPath(treePath)
	if err != nil {
		return nil, err
	}

	hg, err := exec.LookPath("hg")
	if err != nil {
		return nil, errors.New("Mercurial web browsing requires the hg executable")
	}
	repoPath := gitrepo.RepoLocalPath(repository.CodeStorageRepo())
	// Mercurial's manifest command emits one path per line by default. The
	// command-specific template context does not expose a `file` keyword on
	// all supported Mercurial versions, so using the default output keeps the
	// browser compatible with both current and older hg releases.
	manifest, err := runMercurialOutput(ctx, hg, nil, mercurialBrowserTimeout, "--cwd", repoPath, "manifest", "--rev", revision)
	if err != nil {
		return nil, fmt.Errorf("read Mercurial manifest: %w", err)
	}
	files := strings.Split(strings.TrimSpace(string(manifest)), "\n")
	data := &MercurialBrowserData{Revision: revision, Path: treePath}
	if treePath != "" && slicesContains(files, treePath) {
		content, err := runMercurialOutput(ctx, hg, nil, mercurialBrowserTimeout, "--cwd", repoPath, "cat", "--rev", revision, "--", treePath)
		if err != nil {
			return nil, fmt.Errorf("read Mercurial file %q: %w", treePath, err)
		}
		data.File = true
		data.Content = string(content)
	} else {
		data.Entries = manifestEntries(files, treePath)
		if treePath != "" && len(data.Entries) == 0 {
			return nil, fmt.Errorf("Mercurial path not found: %s", treePath)
		}
	}
	if treePath == "" {
		for _, file := range files {
			base := strings.ToLower(path.Base(file))
			if base != "readme" && base != "readme.md" && base != "readme.rst" {
				continue
			}
			if readme, readmeErr := runMercurialOutput(ctx, hg, nil, mercurialBrowserTimeout, "--cwd", repoPath, "cat", "--rev", revision, "--", file); readmeErr == nil {
				data.Readme = string(readme)
			}
			break
		}
	}

	logOutput, err := runMercurialOutput(ctx, hg, nil, mercurialBrowserTimeout, "--cwd", repoPath, "log", "--rev", revision, "--limit", "20", "--template", "{rev}\\t{node}\\t{branch}\\t{author|person}\\t{date|isodate}\\t{desc|firstline}\\n")
	if err == nil {
		data.History = parseMercurialHistory(string(logOutput))
		if len(data.History) > 0 {
			data.CurrentBranch = data.History[0].Branch
		}
	}
	// `hg branches` only lists open heads by default. Closed named branches are
	// still part of the repository history and must remain selectable in the UI.
	if branchOutput, branchErr := runMercurialOutput(ctx, hg, nil, mercurialBrowserTimeout, "--cwd", repoPath, "branches", "--closed"); branchErr == nil {
		data.Branches = parseMercurialBranches(string(branchOutput))
	}
	return data, nil
}

func cleanMercurialBrowserPath(treePath string) (string, error) {
	treePath = strings.TrimSpace(strings.TrimPrefix(treePath, "/"))
	if treePath == "" || treePath == "." {
		return "", nil
	}
	cleaned := path.Clean(treePath)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("invalid Mercurial path %q", treePath)
	}
	return cleaned, nil
}

func slicesContains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func manifestEntries(files []string, prefix string) []MercurialBrowserEntry {
	seen := map[string]MercurialBrowserEntry{}
	if prefix != "" {
		prefix += "/"
	}
	for _, file := range files {
		if file == "" || !strings.HasPrefix(file, prefix) {
			continue
		}
		remainder := strings.TrimPrefix(file, prefix)
		name := remainder
		isDir := false
		if idx := strings.IndexByte(remainder, '/'); idx >= 0 {
			name, isDir = remainder[:idx], true
		}
		entryPath := name
		if prefix != "" {
			entryPath = strings.TrimSuffix(prefix, "/") + "/" + name
		}
		seen[entryPath] = MercurialBrowserEntry{Name: name, Path: entryPath, IsDir: isDir}
	}
	entries := make([]MercurialBrowserEntry, 0, len(seen))
	for _, entry := range seen {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Name < entries[j].Name
	})
	return entries
}

func parseMercurialHistory(output string) []MercurialBrowserRevision {
	var revisions []MercurialBrowserRevision
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		fields := strings.SplitN(line, "\t", 6)
		if len(fields) != 6 {
			continue
		}
		revisions = append(revisions, MercurialBrowserRevision{
			Revision: fields[0], Node: fields[1], Branch: fields[2], Author: fields[3], Date: fields[4], Description: fields[5],
		})
	}
	return revisions
}

func parseMercurialBranches(output string) []string {
	seen := map[string]struct{}{}
	var branches []string
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if _, ok := seen[fields[0]]; ok {
			continue
		}
		seen[fields[0]] = struct{}{}
		branches = append(branches, fields[0])
	}
	sort.Strings(branches)
	return branches
}
