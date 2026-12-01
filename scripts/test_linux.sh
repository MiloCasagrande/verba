#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

# test_linux.sh — Build and test on Linux in Docker, mirroring the CI jobs.
# Usage: scripts/test_linux.sh [command...]   (default: the full CI suite)
set -euo pipefail

IMAGE=verba-linux-test
cd "$(dirname "$0")/.."

docker build -q -t "$IMAGE" scripts/linux >/dev/null

CI_SUITE='
set -ex
npm ci --ignore-scripts
npx prettier --check "**/*.md"
npm run lint:md
go mod verify
go build ./cmd/verba
go test -race ./...
npm ci --prefix runtime/js
npm run build --prefix runtime/js
npm test --prefix runtime/js
python3 -m unittest discover -s runtime/python/tests -v
make -C runtime/core test
make -C runtime/core clean
cargo test --manifest-path runtime/rust/Cargo.toml
node examples/fullstack-ssr/test.mjs
python3 tests/verify_isomorphism.py
bash tests/test_ci_action.sh
'

if [ "$#" -eq 0 ]; then
    set -- bash -c "$CI_SUITE"
fi

# Copy the working tree into the container, so host build artifacts and
# node_modules are neither used nor overwritten.
git ls-files -z --cached --others --exclude-standard |
    COPYFILE_DISABLE=1 tar --null -T - -cf - |
    docker run --rm -i "$IMAGE" bash -c 'tar -xf - -C /work && exec "$@"' bash "$@"
