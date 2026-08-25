#!/usr/bin/env sh
set -eu
exec go run ./cmd/webauthnd -config configs/config.yaml
