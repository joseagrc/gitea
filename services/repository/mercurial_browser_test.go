// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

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

func TestLanguageStatsFromSizesUsesBytePercentages(t *testing.T) {
	stats := languageStatsFromSizes(map[string]int64{
		"Go":         995,
		"JavaScript": 5,
	})

	require.Len(t, stats, 2)
	assert.Equal(t, int64(995), stats[0].Size)
	assert.Equal(t, float32(99.5), stats[0].Percentage)
	assert.Equal(t, float32(0.5), stats[1].Percentage)
}

func TestParseMercurialDate(t *testing.T) {
	parsed := parseMercurialDate("2025-02-03 04:05 +0000")
	assert.Equal(t, time.Date(2025, 2, 3, 4, 5, 0, 0, time.UTC), parsed)
}

func TestLanguageStatsFromSizesAggregatesOtherAndRounds(t *testing.T) {
	stats := languageStatsFromSizes(map[string]int64{
		"Go":         50,
		"JavaScript": 20,
		"Python":     10,
		"HTML":       8,
		"CSS":        7,
		"Shell":      3,
		"Lua":        2,
	})

	require.Len(t, stats, 6)
	assert.Equal(t, "other", stats[5].Language)
	var total float32
	for _, stat := range stats {
		total += stat.Percentage
	}
	assert.Equal(t, float32(100), total)
	for _, stat := range stats {
		assert.Equal(t, float32(int(stat.Percentage*10))/10, stat.Percentage)
	}
}

func TestLanguageStatsFromSizesRoundsEveryPercentageToOneDecimal(t *testing.T) {
	stats := languageStatsFromSizes(map[string]int64{
		"Go":         1,
		"JavaScript": 1,
		"Python":     1,
	})

	require.Len(t, stats, 3)
	var total float32
	var roundedUp int
	for _, stat := range stats {
		total += stat.Percentage
		assert.Equal(t, float32(int(stat.Percentage*10))/10, stat.Percentage)
		if stat.Percentage == float32(33.4) {
			roundedUp++
		}
	}
	assert.Equal(t, float32(100), total)
	assert.Equal(t, 1, roundedUp)
}
