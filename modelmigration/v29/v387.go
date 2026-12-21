// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v29

import (
	"context"

	"gitea.dev/modelmigration/base"

	"xorm.io/xorm"
)

// AddRepositoryBackend adds an explicit repository backend while preserving Git
// as the default for every existing repository.
func AddRepositoryBackend(_ context.Context, x base.EngineMigration) error {
	type Repository struct {
		Backend string `xorm:"VARCHAR(16) NOT NULL DEFAULT 'git' INDEX"`
	}
	_, err := x.SyncWithOptions(xorm.SyncOptions{
		IgnoreConstrains:  true,
		IgnoreDropIndices: true,
	}, new(Repository))
	return err
}
