#!/bin/sh
# Decides whether bava passes on this machine: 0 means yes, anything else means no.
# It needs Go, Node and a running Docker. CI runs the same checks as jobs of their
# own, and adds what only it can do: the other systems, the packages and the walks
# through the real app (docs/testing.md).
set -eu
cd "$(dirname "$0")/.."

step() { printf '\n== %s\n' "$1"; }

docker info > /dev/null 2>&1 || { echo "Docker is not running; the browser tests need it." >&2; exit 1; }

step "packages"
(cd frontend && npm ci)

step "types, lint and unit tests of the frontend"
(cd frontend && npm run check && npm run lint && npm test)

# Before any Go step: main.go embeds frontend/dist, which git does not keep.
step "release bundle"
(cd frontend && npm run build)
for word in "internal/e2e.Service" "data-force"; do
  if grep -rl "$word" frontend/dist; then
    echo "The release bundle contains $word, which belongs to the tests." >&2
    exit 1
  fi
done

step "gofmt"
unformatted=$(gofmt -l internal ./*.go)
if [ -n "$unformatted" ]; then
  echo "Not formatted: $unformatted" >&2
  exit 1
fi

# Not ./...: node_modules holds a Go package of its own.
step "go vet and go test"
go vet ./internal/... .
go vet -tags e2e ./internal/... .
GOOS=windows go vet ./internal/... .
go test ./internal/... .

step "bindings"
made=$(mktemp -d)
trap 'rm -rf "$made"' EXIT
wails=github.com/wailsapp/wails/v3
go run "$wails/cmd/wails3@$(go list -m -f '{{.Version}}' $wails)" generate bindings -d "$made/bindings" -f '' -clean=true -ts -i
if ! diff -r "$made/bindings" frontend/bindings; then
  echo "frontend/bindings differ from the bound Go; regenerate them." >&2
  exit 1
fi

# Last and alone: they fail now and then when other work loads the machine.
step "browser tests"
tests/scripts/browser.sh

printf '\nbava passes.\n'
