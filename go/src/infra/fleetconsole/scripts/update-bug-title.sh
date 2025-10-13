#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
# This script automates the process of updating one or more bugs' titles and
# descriptions by using the Gemini CLI to generate summaries from the bugs' HTML

# content.
#
# It supports a -y flag to automatically accept all changes.
#
# Usage:
#   ./update_bug_summaries.sh [-y] <bug_id1> [<bug_id2> ...]
#
# Before running, please ensure that 'bugged', 'gemini', and 'parallel' are installed
# and you are authenticated.

# --- Option Parsing ---
AUTO_ACCEPT=false
while getopts ":y" opt; do
  case ${opt} in
    y )
      AUTO_ACCEPT=true
      ;;
    \? )
      echo "Invalid option: -$OPTARG" 1>&2
      exit 1
      ;;
  esac
done
shift $((OPTIND -1)) # Remove the options from the argument list.

# --- Main Script ---
# Check if at least one bug ID was provided as an argument.
if [ "$#" -eq 0 ]; then
  echo "Usage: $0 [-y] <bug_id1> [<bug_id2> ...]"
  exit 1
fi

# Create a temporary directory for the proposal files.
PROPOSAL_DIR=$(mktemp -d "$(pwd)/bug_proposals_XXXXXX")
trap 'rm -rf -- "$PROPOSAL_DIR"' EXIT

# Define the function to generate a proposal for a single bug.
generate_proposal() {
  BUG_ID=$1
  PROPOSAL_DIR=$2

  # Get the bug's HTML content into a variable.
  BUG_CONTENT=$(bugged show "$BUG_ID")

  if [ -z "$BUG_CONTENT" ]; then
    echo "Failed to fetch content for bug $BUG_ID."
    return 1 # Return a non-zero exit code to indicate failure.
  fi

  # Define the improved prompt for the Gemini CLI, with the bug content embedded.
  PROMPT="You are a bug triaging assistant. Your task is to analyze the following HTML content of a bug report and generate a new, clear title and a structured description.

**Bug Report HTML:**
\`\`\`html
$BUG_CONTENT
\`\`\`

Your response MUST be in the following format, and nothing else:

**New Title:** <Your new title here>
**New Description:**
<Your new description here>

Here is an example of the expected output:

**New Title:** gRPC Error in ListResourceRequests: Failed to extract page token
**New Description:**
*   **Error Summary:** The service \`fleet-console-prod\` is failing to process \`ListResourceRequests\` calls due to an issue with extracting the page token, resulting in a gRPC error.
*   **Error Location:**
    *   File: \`go.chromium.org/infra/fleetconsole/internal/consoleserver/list_resource_requests.go\`
    *   Line: \`144\`
    *   Function: \`(*FleetConsoleFrontend).ListResourceRequests\`
*   **Relevant Context:**
    *   **Service:** \`fleet-console-prod\`
    *   **Version:** \`ci-2025.10.11-76918-1f21eb3\`
    *   **Endpoint:** \`prpc/fleetconsole.FleetConsole/ListResourceRequests\`
    *   **Log Trace ID:** \`projects/fleet-console-prod/traces/282c90af2c7a63b97352d993abde6f09\`"

  # Call the Gemini CLI with no tools and the 2.5-flash model.
  gemini  -m gemini-2.5-flash -p "$PROMPT" > "$PROPOSAL_DIR/$BUG_ID.proposal"
}

export -f generate_proposal

# Stage 1: Generate all proposals.
echo "Generating proposals for all bugs..."
if [ "$#" -eq 1 ]; then
  # If there is only one bug ID, generate the proposal directly.
  generate_proposal "$1" "$PROPOSAL_DIR"
else
  # If there are multiple bug IDs, use GNU parallel to generate them concurrently.
  # --timeout 300: Kill a job if it runs for more than 300 seconds (5 minutes).
  # --retries 5: Retry a failed or timed-out job up to 5 times.
  # --delay 2: Wait 2 seconds before starting each new job.
  printf "%s\n" "$@" | parallel -j 4 --timeout 300 --retries 5 --delay 2 --eta generate_proposal {} "$PROPOSAL_DIR"
fi

# Stage 2: Loop through the proposals and ask for confirmation or apply changes directly.
echo "All proposals have been generated."
if [ "$AUTO_ACCEPT" = false ]; then
  echo "Please review and confirm the changes."
fi

for BUG_ID in "$@"; do
  PROPOSAL_FILE="$PROPOSAL_DIR/$BUG_ID.proposal"
  if [ -f "$PROPOSAL_FILE" ]; then
    NEW_TITLE=$(sed -n 's/\*\*New Title:\*\* //p' "$PROPOSAL_FILE")
    NEW_DESCRIPTION=$(sed -n '/\*\*New Description:\*\*/,$p' "$PROPOSAL_FILE" | sed '1d')

    if [ -z "$NEW_TITLE" ] || [ -z "$NEW_DESCRIPTION" ]; then
      echo "Could not parse the LLM's response for bug $BUG_ID."
      continue
    fi

    echo "---------------------------------"
    echo "Proposed Changes for bug $BUG_ID:"
    echo -e "\e[1mNew Title:\e[0m $NEW_TITLE"
    echo -e "\e[1mNew Description:\e[0m\n$NEW_DESCRIPTION"
    echo "---------------------------------"

    if [ "$AUTO_ACCEPT" = true ]; then
      REPLY="y"
    else
      read -p "Do you want to apply these changes for bug $BUG_ID? (y/n) " -n 1 -r
      echo
    fi

    if [[ $REPLY =~ ^[Yy]$ ]]; then
      bugged edit-title "$BUG_ID" <<< "$NEW_TITLE"
      bugged edit "$BUG_ID" <<< "$NEW_DESCRIPTION"
      echo "Bug $BUG_ID has been updated successfully!"
    else
      echo "Operation for bug $BUG_ID aborted by the user."
    fi
  fi
done

echo "All bug processing complete."

