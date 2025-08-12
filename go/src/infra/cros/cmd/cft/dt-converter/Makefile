# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

build:
	@$(RM) -rf ./dt-converter
	go test ./...
	env CGO_ENABLED=0 go build -o ./dt-converter -- .

test:
	go test ./...

clean:
	$(RM) dt-converter

fmt:
	go fmt ./...
	golangci-lint run --fix ./...