#!/usr/bin/env bash
# Verify the original Linux profile in place. Never copy a checkout or test logs.
set -euo pipefail
export LC_ALL=C
report=.artifacts/coverage.out
test -d .artifacts && test ! -L .artifacts || exit 1
test -f "$report" && test ! -L "$report" || exit 1
test -s "$report" && test "$(wc -c < "$report")" -le 1048576 || exit 1

expected=$(git ls-files -- cmd internal | grep '\.go$' | grep -v '_test\.go$' | sort)
actual=$(awk '
  NR == 1 { if ($0 != "mode: atomic") exit 1; next }
  !/^github\.com\/Storm-Harbor\/storm-harbor-control-plane\/(cmd|internal)\/([a-zA-Z0-9_-]+\/)*[a-zA-Z0-9_-]+\.go:[1-9][0-9]*\.[1-9][0-9]*,[1-9][0-9]*\.[1-9][0-9]* [0-9]+ [0-9]+$/ { exit 1 }
  {
    split($1, parts, ":")
    sub(/^github\.com\/Storm-Harbor\/storm-harbor-control-plane\//, "", parts[1])
    print parts[1]
  }
' "$report" | sort -u)
test -n "$expected" && test "$expected" = "$actual" || exit 1
