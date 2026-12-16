#!/bin/sh
set -eu

entries=$(git ls-files --eol)
printf '%s\n' "$entries" | awk -v index_only="${1:-}" '
    $1 ~ /^i\/(crlf|mixed)$/ ||
    (index_only != "--index" && $2 ~ /^w\/(crlf|mixed)$/ && $4 != "eol=crlf") {
        print "Unexpected CRLF or mixed line endings: " $0
        failed = 1
    }
    END { exit failed }
'
