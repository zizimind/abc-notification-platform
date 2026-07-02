#!/usr/bin/env bash
set -euo pipefail
status=$(curl -s localhost:8083/connectors/abc-outbox/status)
# Both the connector and its task must be RUNNING; a RUNNING connector with a
# FAILED task still means the pipeline is broken.
echo "$status" | grep -q '"state":"RUNNING"'
if echo "$status" | grep -q '"state":"FAILED"'; then
  echo "connector or task FAILED: $status" >&2
  exit 1
fi
echo "connector RUNNING"
