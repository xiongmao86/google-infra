# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

default: lsnexus

lsnexus:
	@$(RM) -rf ./lsnexus
	go test ./...
	env CGO_ENABLED=0 go build -o ./lsnexus -- .

test:
	go test ./...
	go test ./../testing/...

clean:
	$(RM) lsnexus

fmt:
	@echo "Format code"
	go fmt ./...
	golangci-lint run --fix ./...

mhcp:
	@echo "Copy to local mobileharness directory"
	@mkdir -p /usr/local/google/mobileharness/ate/cipd_packages/
	@cp lsnexus /usr/local/google/mobileharness/ate/cipd_packages/

tfcp:
	@echo "Copy to local tradefed directory"
	@mkdir -p /tradefed/cipd_packages/
	@cp lsnexus /tradefed/cipd_packages/

ate: lsnexus mhcp tfcp