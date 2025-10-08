#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# This script downloads and prepares the v4 GAPIC clients for Android Build Internal API.
# It should be run from the root of the chromium workspace.

set -euo pipefail
set -x

# Setup a temporary directory for our work
TMP_DIR=$(mktemp -d -t ci-build-v4-XXXXXX)
# Cleanup the temp directory on script exit
trap 'rm -rf -- "$TMP_DIR"' EXIT

readonly X20_PATH='/x20/projects/android/ci/build/v4/gapic_clients'
readonly GO_TARBALL_NAME='gapi-cloud-ci-build-v4-go.tar.gz'
readonly LATEST_TARBALL_PATH="${X20_PATH}/latest/${GO_TARBALL_NAME}"

TARBALL_PATH="${TMP_DIR}/${GO_TARBALL_NAME}"

echo "Copying ${LATEST_TARBALL_PATH} to ${TMP_DIR}"
fileutil cp -f "$LATEST_TARBALL_PATH" "${TMP_DIR}"

echo "Verifying downloaded file..."
# Check if the downloaded file is a valid gzip archive.
# If not, it's likely an HTML login page due to auth failure.
if ! file "${TARBALL_PATH}" | grep -q 'gzip compressed data'; then
    echo "Error: Downloaded file is not a valid gzip archive. It might be an HTML page due to authentication failure." >&2
    echo "Please make sure you are authenticated (e.g. via gcert)." >&2
    echo "File content:" >&2
    cat "${TARBALL_PATH}" >&2
    exit 1
fi

echo "Unarchiving tarball in ${TMP_DIR}..."
tar -xvzf "${TARBALL_PATH}" -C "${TMP_DIR}"

CLIENT_SRC_DIR="${TMP_DIR}/google.golang.org/google/android/ci/build/v4"
PROTO_SRC_DIR="${TMP_DIR}/google.golang.org/genproto/googleapis/android/ci/build/v4"

# Destination directories are relative to the script's location.
SCRIPT_DIR=$(dirname "$0")
CLIENT_DEST_DIR="${SCRIPT_DIR}/androidbuildinternal/v4/clients"
PROTO_DEST_DIR="${SCRIPT_DIR}/androidbuildinternal/v4/proto"

echo "Cleaning up extracted files..."
# Remove the internal/snippets folder.
if [ -d "${CLIENT_SRC_DIR}/internal" ]; then
    rm -rf "${CLIENT_SRC_DIR}/internal"
fi

# Remove files with _test and _go123 suffixes.
find "${TMP_DIR}" -type f -name '*_test.go' -delete
find "${TMP_DIR}" -type f -name '*_go123.go' -delete
find "${TMP_DIR}" -type f -name '*.json' -delete

echo "Updating Go import paths..."
OLD_IMPORT='buildpb "google.golang.org/genproto/googleapis/android/ci/build/v4"'
NEW_IMPORT='buildpb "go.chromium.org/infra/cros/cmd/common_lib/ants/androidbuildinternal/v4/proto"'
find "${CLIENT_SRC_DIR}" -type f -name '*.go' -print0 | xargs -0 sed -i "s|${OLD_IMPORT}|${NEW_IMPORT}|g"

set +x
echo "Copying files to destination directories..."
# Ensure destination directories exist and are empty.
mkdir -p "${CLIENT_DEST_DIR}"
mkdir -p "${PROTO_DEST_DIR}"
rm -rf "${CLIENT_DEST_DIR:?}"/*
rm -rf "${PROTO_DEST_DIR:?}"/*

# Copy the processed files.
cp -R "${CLIENT_SRC_DIR}"/* "${CLIENT_DEST_DIR}/"
cp -R "${PROTO_SRC_DIR}"/* "${PROTO_DEST_DIR}/"

echo "Formatting Go files..."
find "${CLIENT_DEST_DIR}" -type f -name '*.go' -exec gofmt -w {} +

echo "Removing execute permission from Go files..."
find "${CLIENT_DEST_DIR}" -type f -name '*.go' -exec chmod a-x {} +
find "${PROTO_DEST_DIR}" -type f -name '*.go' -exec chmod a-x {} +
set -x

echo "Script finished successfully."
