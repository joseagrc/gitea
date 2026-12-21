// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"net/http"

	"gitea.dev/models/perm"
	access_model "gitea.dev/models/perm/access"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unit"
	"gitea.dev/modules/git/gitrepo"
	"gitea.dev/services/context"
	repo_service "gitea.dev/services/repository"
)

// MercurialHTTP serves one Mercurial wire-protocol request through hgweb.
func MercurialHTTP(ctx *context.Context) {
	if ctx.Req.URL.Query().Get("cmd") == "" {
		ctx.Resp.WriteHeader(http.StatusNotFound)
		return
	}
	if ctx.Repo.Repository.Backend != repo_model.RepositoryBackendMercurial {
		ctx.Resp.WriteHeader(http.StatusNotFound)
		return
	}
	allowPush := ctx.Repo.Permission.UnitAccessMode(unit.TypeCode) >= perm.AccessModeWrite
	if ctx.Repo.Permission.AccessMode == perm.AccessModeNone {
		allowPush = access_model.IsUserRepoAdmin(ctx, ctx.Repo.Repository, ctx.Doer)
	}
	if err := repo_service.ServeMercurialHTTP(ctx, ctx.Req, ctx.Resp, gitrepo.RepoLocalPath(ctx.Repo.Repository.CodeStorageRepo()), allowPush); err != nil {
		ctx.ServerErrorAuto(err)
	}
}
