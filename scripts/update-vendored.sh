#!/bin/sh
set -eu

if [ "$#" -ne 3 ]; then
    echo 'Usage: sh scripts/update-vendored.sh bootstrap|htmx VERSION SHA256' >&2
    exit 2
fi

package=$1
version=$2
checksum=$3
if ! printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' ||
    ! printf '%s\n' "$checksum" | grep -Eq '^[[:xdigit:]]{64}$'; then
    echo 'Expected a release version and a SHA-256 checksum.' >&2
    exit 2
fi

case "$package" in
    bootstrap)
        source="https://cdn.jsdelivr.net/npm/bootstrap@$version/dist/css/bootstrap.min.css"
        target=web/static/bootstrap.min.css
        ;;
    htmx)
        source="https://cdn.jsdelivr.net/npm/htmx.org@$version/dist/htmx.min.js"
        target=web/static/htmx.min.js
        ;;
    *)
        echo 'Expected bootstrap or htmx.' >&2
        exit 2
        ;;
esac

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
curl --fail --silent --show-error --location "$source" --output "$scratch/asset"
printf '%s  %s\n' "$checksum" "$scratch/asset" | sha256sum -c -
cp "$scratch/asset" "$target"
