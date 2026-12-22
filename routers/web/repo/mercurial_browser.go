// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"net/http"
	"net/url"
	"strings"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/markup"
	"gitea.dev/modules/markup/markdown"
	"gitea.dev/services/context"
	repo_service "gitea.dev/services/repository"
)

// renderMercurialBrowser renders native Mercurial files without opening the
// repository through the Git object layer.
func renderMercurialBrowser(ctx *context.Context) {
	revision := ctx.Req.URL.Query().Get("rev")
	treePath := ctx.Req.URL.Query().Get("path")
	data, err := repo_service.GetMercurialBrowserData(ctx, ctx.Repo.Repository, revision, treePath)
	if err != nil {
		if strings.Contains(err.Error(), "invalid Mercurial path") || strings.Contains(err.Error(), "Mercurial path not found") {
			ctx.NotFound()
		} else {
			// Command failures are server-side errors, not missing repositories.
			// Returning 404 here hid Mercurial process timeouts and permission
			// failures from operators and made the repository appear absent.
			ctx.ServerErrorAuto(err)
		}
		return
	}

	if data.Revision == "" {
		data.Revision = "tip"
	}
	if data.CurrentBranch != "" {
		ctx.Repo.Repository.DefaultBranch = data.CurrentBranch
		ctx.Data["BranchName"] = data.CurrentBranch
	}
	ctx.Data["Title"] = ctx.Repo.Repository.Owner.Name + "/" + ctx.Repo.Repository.Name
	ctx.Data["PageIsViewCode"] = true
	ctx.Data["MercurialRepository"] = true
	ctx.Data["MercurialBrowser"] = data
	ctx.Data["BranchesCount"] = len(data.Branches)
	ctx.Data["CommitsCount"] = data.TotalCommits
	ctx.Data["NumTags"] = data.TotalTags
	ctx.Data["LanguageStats"] = data.LanguageStats
	ctx.Repo.Repository.Size = data.RepositorySize
	ctx.Repo.Repository.GitSize = data.RepositorySize
	ctx.Repo.Repository.LFSSize = 0
	ctx.Data["ReadmeExist"] = data.ReadmePath != ""
	ctx.Data["MercurialReadmePath"] = data.ReadmePath
	ctx.Data["CloneButtonOriginLink"] = &repo_model.CloneLink{
		SupportHTTPS: true,
		SupportSSH:   true,
		HTTPS:        strings.TrimSuffix(repo_model.ComposeHTTPSCloneURL(ctx, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git"),
		SSH:          strings.TrimSuffix(repo_model.ComposeSSHCloneURI(ctx.Doer, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git"),
	}
	if data.Readme != "" {
		readmeContent, renderErr := markdown.RenderString(markup.NewRenderContext(ctx), data.Readme)
		if renderErr == nil {
			ctx.Data["MercurialReadmeContent"] = readmeContent
		}
	}
	ctx.Data["MercurialBrowserCloneURL"] = strings.TrimSuffix(repo_model.ComposeHTTPSCloneURL(ctx, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git")
	ctx.Data["MercurialBrowserSSHURL"] = strings.TrimSuffix(repo_model.ComposeSSHCloneURI(ctx.Doer, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git")
	ctx.Data["MercurialBrowserLink"] = func(revision, treePath string) string {
		values := url.Values{}
		if revision != "" {
			values.Set("rev", revision)
		}
		if treePath != "" {
			values.Set("path", treePath)
		}
		link := ctx.Repo.RepoLink
		if encoded := values.Encode(); encoded != "" {
			link += "?" + encoded
		}
		return link
	}
	// Render through the same repository home template used by Git repositories.
	// The Mercurial branch in repo/view_content supplies the backend-specific data
	// while preserving Gitea's native page shell, grid, sidebar, and CSS classes.
	if data.Path == "" {
		ctx.Data["TreeNames"] = nil
	} else {
		ctx.Data["TreeNames"] = strings.Split(data.Path, "/")
	}
	ctx.Data["TreePath"] = data.Path
	ctx.Data["IsViewFile"] = data.File
	ctx.Data["RefTypeNameSubURL"] = "branch/" + data.CurrentBranch
	ctx.HTML(http.StatusOK, tplRepoHome)
}
