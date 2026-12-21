// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"time"
)

const mercurialHookPath = "/usr/local/bin/gitea-hg-authorize"

// ServeMercurialHTTP proxies one Mercurial wire-protocol request through the
// canonical hgweb implementation for a single managed repository.
func ServeMercurialHTTP(ctx context.Context, request *http.Request, response http.ResponseWriter, repoPath string, allowPush bool) error {
	hg, err := exec.LookPath("hg")
	if err != nil {
		return fmt.Errorf("Mercurial HTTP support requires the hg executable: %w", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("allocate Mercurial HTTP listener: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	serverCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	command := exec.CommandContext(serverCtx, hg,
		"--config", "hooks.prechangegroup.gitea="+mercurialHookPath,
		"--config", "web.allow_push=*",
		"-R", repoPath, "serve",
		"--address", "127.0.0.1", "--port", strconv.Itoa(port))
	command.Env = append(os.Environ(), "GITEA_HG_ALLOW_PUSH="+strconv.FormatBool(allowPush))
	if err := command.Start(); err != nil {
		return fmt.Errorf("start hgweb: %w", err)
	}
	commandDone := make(chan error, 1)
	go func() { commandDone <- command.Wait() }()

	baseURL := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(port), Path: "/"}
	ready := false
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		conn, dialErr := net.DialTimeout("tcp", baseURL.Host, 100*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			ready = true
			break
		}
		select {
		case waitErr := <-commandDone:
			return fmt.Errorf("hgweb exited before becoming ready: %w", waitErr)
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !ready {
		return fmt.Errorf("hgweb did not become ready")
	}

	proxyRequest := request.Clone(serverCtx)
	proxyRequest.URL = &url.URL{Scheme: baseURL.Scheme, Host: baseURL.Host, Path: "/", RawQuery: request.URL.RawQuery}
	proxyRequest.Host = baseURL.Host
	proxyRequest.Header.Del("Authorization")
	proxyResponse, err := http.DefaultClient.Do(proxyRequest)
	if err != nil {
		return fmt.Errorf("proxy Mercurial HTTP request: %w", err)
	}
	defer proxyResponse.Body.Close()
	for key, values := range proxyResponse.Header {
		for _, value := range values {
			response.Header().Add(key, value)
		}
	}
	response.WriteHeader(proxyResponse.StatusCode)
	_, err = io.Copy(response, proxyResponse.Body)
	return err
}
