#!/usr/bin/env bash
set -euo pipefail
FEATURE_CONFIG_HTTP_ADDR="${FEATURE_CONFIG_HTTP_ADDR:-:8083}" go run ./cmd/feature-config-service
