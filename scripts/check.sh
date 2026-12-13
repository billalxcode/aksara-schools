#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

step() {
    printf '\n==> %s\n' "$1"
}

step "gofmt"
unformatted="$(gofmt -l . | grep -v node_modules || true)"
if [ -n "$unformatted" ]; then
    printf 'Unformatted Go files:\n%s\n' "$unformatted" >&2
    exit 1
fi

step "go build"
go build ./...

step "go vet"
go vet ./...

step "go test"
go test ./...

step "npm run check"
npm run check

step "npm run types:check"
npm run types:check

step "npm run build"
npm run build

step "npm run build:ssr"
npm run build:ssr

step "docker compose config"
docker compose config -q

step "git diff --check"
git diff --check

printf '\nAll checks passed.\n'
