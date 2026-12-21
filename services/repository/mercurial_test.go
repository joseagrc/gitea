// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestRunMercurialWithoutTimeout(t *testing.T) {
	truePath, err := exec.LookPath("true")
	if err != nil {
		t.Skip("true executable is unavailable")
	}
	if err := runMercurial(t.Context(), truePath, nil, 0); err != nil {
		t.Fatalf("runMercurial with no timeout: %v", err)
	}
}

func TestRunMercurialHonorsTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()

	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep executable is unavailable")
	}
	err = runMercurial(ctx, sleepPath, nil, time.Second, "1")
	if err != context.DeadlineExceeded {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}
