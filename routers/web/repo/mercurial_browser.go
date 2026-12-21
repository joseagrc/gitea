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
		if strings.Contains(err.Error(), "invalid Mercurial path") || strings.Contains(err.Error(), "Mercurial path not found") || strings.Contains(err.Error(), "read Mercurial manifest") || strings.Contains(err.Error(), "read Mercurial file") {
			ctx.NotFound()
		} else {
			ctx.ServerErrorAuto(err)
		}
		return
	}

	if data.Revision == "" {
		data.Revision = "tip"
	}
	ctx.Data["Title"] = ctx.Repo.Repository.Owner.Name + "/" + ctx.Repo.Repository.Name
	ctx.Data["PageIsViewCode"] = true
	ctx.Data["MercurialRepository"] = true
	ctx.Data["MercurialBrowser"] = data
	ctx.Data["BranchesCount"] = len(data.Branches)
	ctx.Data["CommitsCount"] = len(data.History)
	ctx.Data["NumTags"] = 0
	ctx.Data["CloneButtonOriginLink"] = &repo_model.CloneLink{
		SupportHTTPS: true,
		SupportSSH:   true,
		HTTPS:        strings.TrimSuffix(repo_model.ComposeHTTPSCloneURL(ctx, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git"),
		SSH:          strings.TrimSuffix(repo_model.ComposeSSHCloneURI(ctx.Doer, ctx.Repo.Repository.Owner.Name, ctx.Repo.Repository.Name), ".git"),
	}
	if data.Readme != "" {
		readmeContent, renderErr := markdown.RenderString(markup.NewRenderContext(ctx), data.Readme)
		if renderErr == nil {
			ctx.Data["ReadmeExist"] = true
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
	ctx.HTML(http.StatusOK, tplRepoMercurialBrowser)
}
