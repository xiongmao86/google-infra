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

clean:
	$(RM) lsnexus