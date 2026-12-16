#!/bin/sh
set -eu

version=$(go list -m -f '{{.Version}}' github.com/a-h/templ)
if command -v templ >/dev/null 2>&1 && [ "$(templ version)" = "$version" ]; then
    exec templ "$@"
fi
exec go run "github.com/a-h/templ/cmd/templ@$version" "$@"
