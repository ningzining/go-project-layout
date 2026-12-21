#!/bin/bash
set -e
export VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
export COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
echo "Building version=${VERSION} commit=${COMMIT}"
docker compose build
