#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh
#

set -uo pipefail
cd "$(dirname "$0")/.."

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l examples internal migrate highlight)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

# go.mod sits next to node_modules, which can hold Go files, so the packages
# are named and never ./...
step gofmt gofmt_clean
step "go vet" go vet ./examples/... ./internal/...
step "go test" go test ./examples/... ./internal/...
# migrate/ is a module of its own, so that cobra, viper, urfave/cli and kong
# stay out of go.mod.
step "go vet migrate" go -C migrate vet ./...
step "go test migrate" go -C migrate test ./...
# highlight/ is a module of its own, because transit needs a newer Go than the
# programs of the site (D11).
step "go vet highlight" go -C highlight vet ./...
step "go test highlight" go -C highlight test ./...
step "node test" node --test "src/lib/*.test.mjs"
step prettier pnpm exec prettier --check .
step "astro check" pnpm exec astro check
step build pnpm --silent run build
step "third-party loads" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
