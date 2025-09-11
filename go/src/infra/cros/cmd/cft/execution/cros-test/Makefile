# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

build:
	@echo "Build cros-test"
	@$(RM) -rf ./cros-test
	go test ./...
	env CGO_ENABLED=0 go build -o ./cros-test -- .

test:
	@echo "Test cros-test"
	go test ./...
	go test ./../../../../lib/duttopology/...
	go test ./../../../dt-converter/...

clean:
	@echo "Clean cros-test"
	$(RM) cros-test

fmt:
	@echo "Format code"
	go fmt ./...
	golangci-lint run --fix ./...
