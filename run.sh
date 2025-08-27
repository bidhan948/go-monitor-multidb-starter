#!/usr/bin/env bash
set -euo pipefail

# Load .env if present
if [ -f .env ]; then
  echo "Loading .env..."
  set -a
  source .env
  set +a
fi

# Build and run
make build
./bin/go-monitor-multidb-starter