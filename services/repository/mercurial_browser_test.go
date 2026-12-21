// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/setting"
)

func TestGetMercurialBrowserData(t *testing.T) {
	hg, err := exec.LookPath("hg")
	if err != nil {
		t.Skip("hg is not installed")
	}
	root := t.TempDir()
	repoPath := filepath.Join(root, "joseagrc", "tryton.git")
	require.NoError(t, os.MkdirAll(filepath.Dir(repoPath), 0o755))
	require.NoError(t, exec.Command(hg, "init", repoPath).Run())
	require.NoError(t, os.MkdirAll(filepath.Join(repoPath, "pkg"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(repoPath, "README.md"), []byte("hello\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repoPath, "pkg", "module.py"), []byte("print('ok')\n"), 0o644))
	require.NoError(t, exec.Command(hg, "--cwd", repoPath, "add").Run())
	commit := exec.Command(hg, "--cwd", repoPath, "commit", "-m", "initial", "-u", "Test User <test@example.com>")
	commit.Env = append(os.Environ(), "HGUSER=Test User <test@example.com>")
	require.NoError(t, commit.Run())

	oldRepoRoot := setting.RepoRootPath
	setting.RepoRootPath = root
	t.Cleanup(func() { setting.RepoRootPath = oldRepoRoot })

	data, err := GetMercurialBrowserData(t.Context(), &repo_model.Repository{
		Backend:   repo_model.RepositoryBackendMercurial,
		OwnerName: "joseagrc",
		Name:      "tryton",
	}, "tip", "pkg")
	require.NoError(t, err)
	assert.False(t, data.File)
	assert.Equal(t, "pkg", data.Path)
	require.Len(t, data.Entries, 1)
	assert.Equal(t, "module.py", data.Entries[0].Name)
	assert.Equal(t, "pkg/module.py", data.Entries[0].Path)
	assert.Len(t, data.History, 1)
	assert.Equal(t, "default", data.CurrentBranch)
	assert.Equal(t, []string{"default"}, data.Branches)
	assert.Equal(t, 1, data.TotalCommits)
	assert.NotEmpty(t, data.History[0].Node)
	assert.Equal(t, data.History[0].Node[:10], data.History[0].ShortNode)

	file, err := GetMercurialBrowserData(t.Context(), &repo_model.Repository{
		Backend:   repo_model.RepositoryBackendMercurial,
		OwnerName: "joseagrc",
		Name:      "tryton",
	}, "tip", "README.md")
	require.NoError(t, err)
	assert.True(t, file.File)
	assert.Equal(t, "hello\n", file.Content)
}
