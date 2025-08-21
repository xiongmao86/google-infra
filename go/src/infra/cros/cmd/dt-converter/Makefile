# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

build:
	@echo "Build dt-converter"
	@$(RM) -rf ./dt-converter
	go test ./...
	env CGO_ENABLED=0 go build -o ./dt-converter -- .

test:
	@echo "Test dt-converter"
	go test ./...
	go test ../../lib/duttopology/...
	go test ../../cmd/cft/execution/cros-test/...

clean:
	@echo "Clean dt-converter"
	$(RM) dt-converter

fmt:
	@echo "Format code"
	go fmt ./...
	golangci-lint run --fix ./...

mhcp:
	@echo "Copy to local mobileharness directory"
	@mkdir -p /usr/local/google/mobileharness/ate/cipd_packages/
	@cp dt-converter /usr/local/google/mobileharness/ate/cipd_packages/

tfcp:
	@echo "Copy to local tradefed directory"
	@mkdir -p /tradefed/cipd_packages/
	@cp dt-converter /tradefed/cipd_packages/


ate: build mhcp tfcp