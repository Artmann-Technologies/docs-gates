#!/usr/bin/env bash
# Master-tracking flake-input rev tripwires.
#
# Some inputs track a moving ref (erraudit: default branch; go-filewatcher,
# go-nix-helpers, gogenfilter: master) with the rev locked in flake.lock —
# but `nix flake update <input>` (and BuildFlow's repair phase) bumps those
# revs silently, and for erraudit the rules ARE behavior: a new rev can flag
# new sites or stop flagging old ones. This script fails until every new rev
# is recorded below, making each bump deliberate: run the checks on the new
# rev first, then update that ONE expected pin (one input at a time — a
# multi-input bump entangles rule changes with dependency noise and hides
# which update changed behavior).
#
# Follows reality (2026-11-21): go-filewatcher, go-nix-helpers, and gogenfilter
# follow erraudit's inputs, so `nix flake update erraudit` moves all four at
# once — a truly single-input bump is structurally impossible. The deliberate
# procedure is therefore: bump, verify BOTH erraudit checks (erraudit-lint,
# nolint-audit) plus `nix build .#docs-gates` for the lib consumers, then pin
# all four together in one edit.
#
# The pins live in a case statement, NOT an associative array: shfmt parses
# unquoted assoc subscripts as arithmetic and rewrites [go-filewatcher] into
# [go - filewatcher], which changed the lookup semantics under the nix-build
# bash and crashed the failure path (found twice 2026-11-21; proven with an
# shfmt round-trip diff).
#
# Precedent: go-codec scripts/check-erraudit-version.sh (the same
# two-place agreement, for an install-line pin).
#
# Usage: scripts/check-erraudit-rev.sh (run from anywhere; cd's to root)

set -euo pipefail

cd "$(dirname "$0")/.."

# input-name=expected locked rev (the deliberate-bump pins)
expected_rev() {
	case "$1" in
	erraudit) echo "3daae9f340fb294e67d2659c83d4fe4d7cd35457" ;;
	go-filewatcher) echo "3c074addbe083d8061d47476e02867d3686c8b5b" ;;
	go-nix-helpers) echo "7309f0df9da1920cd9d60e355c7fb7e562ca53b6" ;;
	gogenfilter) echo "052fc556746b2384b6925477b2710f4253612353" ;;
	*) return 1 ;;
	esac
}

failed=0

for name in erraudit go-filewatcher go-nix-helpers gogenfilter; do
	locked_rev=$(jq -r --arg n "$name" '.nodes[$n].locked.rev // empty' flake.lock)
	if [ -z "$locked_rev" ]; then
		echo "FAIL: flake.lock has no locked rev for the $name input" >&2
		failed=1
		continue
	fi
	pinned_rev=$(expected_rev "$name")
	if [ "$locked_rev" != "$pinned_rev" ]; then
		echo "FAIL: $name rev drifted: flake.lock=$locked_rev expected=$pinned_rev" >&2
		echo "      nix flake update $name changed locked behavior — run the checks on the" >&2
		echo "      new rev, then bump ONLY its expected pin in scripts/check-erraudit-rev.sh" >&2
		echo "      (one input at a time; entangled bumps hide which update changed behavior)" >&2
		failed=1
		continue
	fi
	echo "rev-tripwire: PASS $name (${locked_rev:0:12})"
done

exit "$failed"
