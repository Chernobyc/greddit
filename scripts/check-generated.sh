#!/bin/sh
set -eu

root=$(pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

# Keep the expected files in place and generate from scratch in a temporary copy.
cp -R go.mod go.sum Taskfile.yml sqlc.yaml cmd internal migrations queries scripts web "$scratch/"
(
    cd "$scratch"
    rm -rf internal/database/sqlc
    find web -type f -name '*_templ.go' -exec rm {} +
    task generate
)

diff -ru internal/database/sqlc "$scratch/internal/database/sqlc"

templ_manifest() (
    cd "$1"
    find web -type f -name '*_templ.go' -exec sha256sum {} + | LC_ALL=C sort
)

templ_manifest "$root" > "$scratch/expected"
templ_manifest "$scratch" > "$scratch/actual"
if ! diff -u "$scratch/expected" "$scratch/actual"; then
    echo 'Templ output is stale. Run task generate, then stage the generated files.' >&2
    exit 1
fi
