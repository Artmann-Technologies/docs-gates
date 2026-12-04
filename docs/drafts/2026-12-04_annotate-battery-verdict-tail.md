# Draft: docs-gates issue — annotate findings hide the offending line from the battery

- Target: Artmann-Technologies/docs-gates (own repo)
- Genre: bug report / DX, body register, board-directed (standing upstream-filings directive; no unsolicited banner), AI-drafted (Crush footer)
- Verify-before-filing gates: 5/5 passed (reproduced live on the installed binary AND at HEAD `36c8a7c`, source-level diagnosis at all three sites, no duplicates open/closed — searched "annotate", "verdict tail", "annotate finding")
- Record correction: my session note claimed the spacing gate "prints the line" — verified FALSE at `36c8a7c`; BOTH rules capture the snippet and BOTH hide it behind `--verbose`. The issue is filed against that corrected premise.

## Title

`docs-gates run` annotate findings omit the offending verdict line; the battery never passes --verbose

## Body

## Problem

A red annotate finding prints `Rule: path:line: detail` and nothing else. The two rules that need human judgment to repair — `A/evidence` ("struck item with no verdict marker") and `F/spacing` ("space stripped around inline code") — both capture the offending text in `Finding.Text`, but the shared printer hides it behind `--verbose`, and the battery builds the annotate invocation without that flag. So the surface a session actually reads (`docs-gates run .`) names a line and a rule but never shows the words that violated the rule.

Cost, measured on quotaboard 2026-12-03: 26 routed verdicts failed the marker-word contract (`markerRe` needs a marker WORD like `done|routed`, not a bare `→`), the battery printed 26 line references with no text, and root-causing the marker-word vocabulary cost a full detour that `--verbose` output would have cut to one glance. The remedy vocabulary is documented in the consumer repo's AGENTS, not in the finding — the finding itself is the teacher the repairer actually has open.

## Repro (live, installed binary and HEAD `36c8a7c` behave identically)

Fixture: a struck item with an arrow-only verdict.

```
$ docs-gates annotate /tmp/dg-fixture
A/evidence: docs/status/2026-12-04_00-00_fixture-status.md:9: struck item with no verdict marker
docs-annotate: 1 file(s), 3 struck item(s), 3 finding(s)

$ docs-gates annotate /tmp/dg-fixture --verbose
A/evidence: docs/status/2026-12-04_00-00_fixture-status.md:9: struck item with no verdict marker
    1. ~~First item awaiting disposition.~~ → TODO_LIST row 99
```

Same shape for `F/spacing`: the finding carries the glued-line snippet, default output hides it.

## Source (all at `36c8a7c`)

- `internal/docsannotate/docsannotate.go:88` — the `A/evidence` finding already carries the truncated item text (`snippet`, `snippetMax = 110` at line 57).
- `internal/docsannotate/spacing.go:62-66` — `F/spacing` likewise carries the truncated offending line.
- `internal/docsannotate/docsannotate.go:288` — `printFindings` prints `finding.Text` only `if flags["--verbose"]`.
- `internal/battery/battery.go:65-67` — `annotateArgs` is `[]string{root}` plus an optional `--annotate-max`; `--verbose` is never appended, so `run .` can never show the snippets.

The display data is already captured and already truncated for display at both sites; only the wiring keeps it out of the default surface.

## Ask

**Pass `--verbose` in the battery's annotate args** (one line in `internal/battery/battery.go`), so `docs-gates run .` — the fleet's normal reading surface — prints the offending line under each finding. Keep the bare `annotate` verb's default quiet for scripting; `--verbose` stays an opt-in there. Alternative considered: flip the verb's default to always print snippets and drop the flag — rejected because script consumers parse the one-line-per-finding shape today (quotaboard's tooling greps `A/evidence:` lines), and a per-finding continuation line would change that contract for no gain over the battery-side fix.

💘 Generated with Crush
