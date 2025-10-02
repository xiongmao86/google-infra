// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements main function to start CLI.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go.chromium.org/infra/cros/cmd/cft/lsnexus/internal/server"
)

const (
	name          = "lsnexus"
	defaultLogDir = "/tmp/lsnexus"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Error: command not provided.")
		log.Println("Usage: lsnexus <command> [arguments]")
		log.Println("Available commands: server, version")
		os.Exit(1)
	}

	ctx := context.Background()
	var err error
	switch cmd := os.Args[1]; cmd {
	case "server":
		err = server.Start(ctx, name, defaultLogDir)
	case "version":
		fmt.Println(server.GetVersion())
	default:
		log.Printf("Error: unknown command %q\n", cmd)
		log.Println("Usage: lsnexus <command> [arguments]")
		log.Println("Available commands: server, version")
		os.Exit(1)
	}
	if err != nil {
		log.Println(err.Error())
		os.Exit(1)
	}
	os.Exit(0)
}
