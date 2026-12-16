#!/bin/sh
set -eu

unformatted=$(gofmt -l cmd internal tests web)
if [ -n "$unformatted" ]; then
    printf 'Run task fmt to format these Go files:\n%s\n' "$unformatted" >&2
    exit 1
fi

# templ fmt -fail can write formatted files. Run it on a copy.
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cp -R web "$scratch/"
sh scripts/templ.sh fmt -fail "$scratch/web"
