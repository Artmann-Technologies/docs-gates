# Draft: docs-gates issue — explore a plan input for freshness

- Target: Artmann-Technologies/docs-gates (own repo)
- Genre: exploration issue, body register, owner-requested (no unsolicited banner), AI-drafted (Crush footer)
- Companion: LarsArtmann/SKILLS#8, the skills side of the question
- Evidence: every `file:line` was re-derived on 2026-12-11 at `db10ea8`. The installed `36c8a7c` differs there only by 26 lines added to `reports.go` at `:121-146`. `main` at `1775f9b` carries the route check of #14 and is named in the body.
- Duplicates: none among the issues 1 to 14 of this repo (list read 2026-12-10).
- Corrections of 2026-12-11, one day after filing: the footer emoji; the companion issue number, which did not exist at filing; the plan directory named and pinned to AI-Speed-Test `21a2473`; two source counts dated (37 and 30 at filing, 50 and 50 since AI-Speed-Test `4f568dd`); the padding incident of the plan's `todo-sync` added to question 7; the `Route` check on `main` added to question 6.

## Title

Explore a plan input: exact harvest verdicts instead of token overlap

## Body

## Problem

Freshness answers "is this §f item harvested?" with token overlap: an item passes when two of its tokens sit on one living-doc line and one of them is rare (`internal/docsfreshness/check.go:64-105`). That is a proxy for a fact a repo can hold as data. LarsArtmann/AI-Speed-Test now has a plan directory in which a validator gives every declared backlog item a task or a ledger disposition. The battery cannot read it. It reports accounted-for items as DRIFT and reads nothing from next-task lists that are not shaped like `## f)`.

This is an exploration, not a design. #14 is one piece of it (the routed arrow). The skills side of the question is LarsArtmann/SKILLS#8.

## The data

`docs/planning/2026-12-10_11-06_SUPERB-three-measured-numbers-decide-local-vs-hosted/meta.json` plus one `tasks-<workstream>.json` per workstream, as of `master` at `21a2473`. A task names the backlog items it covers (`"sources": ["todo13", "plan-G1", "plan-G2", "plan-G3", "next5", "next6", "next7"]`). `meta.json` lists every source as key, universe, description and file, and the universe is a count:

```json
[
  "next",
  37,
  "items of 'What to do next, in order' (2026-12-09 14:44)",
  "`docs/status/2026-12-09_14-44_load-sweeps-in-dashboard-aimeter-deploy-open.md`"
]
```

Items without a task are ledger rows `[item, disposition, target, reason]`, with `question`, `done`, `declined`, `roadmap` or `rule` as the disposition. A validator in that repo refuses the plan unless every declared item is in a task or in the ledger, never both (`validate()` in `tools/plan_data.py`).

## What the battery says about the same corpus

Installed `docs-gates 36c8a7c`, 2026-12-10 16:48 CET, over the working tree of that repo: 22 unarchived reports, no `.docs-gates.json`. A point in time, the tree is being edited.

| Command                                                                  | Result                                      |
| ------------------------------------------------------------------------ | ------------------------------------------- |
| `docs-gates freshness . --audit-all`                                     | 22 reports, 116 unharvested §f items, DRIFT |
| `docs-gates freshness . --dump-items docs/status/2026-12-09_14-44_...md` | 0 open item(s) extracted                    |
| `docs-gates routing .`                                                   | 22 reports, 0 unrouted open row(s)          |
| `docs-gates rows <plan.md>`                                              | clean                                       |
| `docs-gates rows --strict <plan.md>`                                     | every table UNTOUCHED                       |
| `docs-gates rows --bare <plan.md>`                                       | every data row BARE                         |

**A list the extractor never sees.** That report holds its next tasks as a numbered list of 50 items under `## 4. What to do next, in order`: no status marker, no checkbox, none struck. Its only `## f)` heading is "Done-verbatim check", one blockquote. Freshness extracts nothing and prints no WARN for the file. The WARNs fire on an `f`-shaped heading that misses the canon shape, on a report with no `## f)` heading at all, and on a §f section whose items are bullets (`internal/docsfreshness/nearmiss.go:23`, `:80-88`, `:105`). Routing skips the rows: `isOpenActionable` wants a status marker, an unticked checkbox or a `TODO`/`BLOCKED` cell (`internal/docsrouting/docsrouting.go:40-42`, `:135-141`).

**A row that names the item still reads as unharvested.**

```console
$ rg -n 'covers `agent25`' TODO_LIST.md
155:| 88  | **A21** Full run: `hyper/qwen4-max` on the task set  | BLOCKED  | Plan task `A21`; covers `agent25`; blocked by: OD5; ...
UNHARVESTED [2026-12-07_22-38_agentic-benchmark-research-and-self-review.md]: | 25  | Run the full set for `qwen4-max`
             tokens never share one living line: qwen4-max critical feature (each matches somewhere, never together — coincidence, not a harvest)
```

Freshness exempts a strike or the skip marker and nothing else (`internal/docsfreshness/check.go:47`). The pointer form (`TODO_LIST §15 row`) exists in routing alone (`internal/docsrouting/docsrouting.go:48`).

**Two universes that disagree.** The plan header records one direction: "Added at 12:30: the 105 open items that `docs-gates freshness . --audit-all` names unharvested in eight reports that were no source before". The other direction is open: at `21a2473` the header counted the list above as 37 items and another report's next-task table as 30, and both hold 50 rows, none struck. Render, check and validator passed; a review of the plan found it (50 and 50 since `4f568dd`, 19:31). A count typed per source sees neither surplus nor gap.

**The destinations are copied by hand.** A separate task of that plan (S14) writes the verdicts onto the reports with the docs-health writer. The data that says where each item went is already there.

## Source (`db10ea8`)

- `internal/docsfreshness/check.go:24` `GenericDF = 8`; `:28` `matchQuorum = 2`; `:47` the only two exemptions.
- `internal/docsfreshness/tokens.go:38` `MinTokenLen = 4`; `internal/docsfreshness/reports.go:18` `SectionFRe`.
- `internal/docsrouting/docsrouting.go:40-48` the candidate patterns and `pointerRe`; `:149-167` `routed()`.
- `internal/docsrows/scan.go:96-99` an unstruck `→ routed` row is ROUTED; `:133` the scanner walks tables and skips fences; it judges strike state only. `internal/docsannotate/items.go:25-33` accepts `routed` as the verdict word of a struck item.
- `cmd/docs-gates/verbs.go:26-41` fourteen verbs; none reads a plan. `internal/config/known_keys.go:15-47` 33 config keys; none names a plan.

Line numbers are as of `db10ea8`. In the files cited here, the installed `36c8a7c` differs from `db10ea8` only by the 26 lines that `db10ea8` adds to `reports.go` at `:121-146`. `main` at `1775f9b` (2026-12-11, 42 commits later, not the installed build) carries the route check asked for in #14: `check.go`, `scan.go` and the tail of `reports.go` moved there (`routeVerdict` at `check.go:78`, `tokenVerdict` at `:116`, `isRouted` at `scan.go:98`); every other file cited in this issue is unchanged.

## Questions to explore

1. **A `plan` input.** Should freshness take a plan directory and turn the verdict into an exact one: an open §f item passes when a task covers it or a ledger row gives its disposition? Matching is the hard part. The plan's ids are numbers a session counted in a list. The gate's ids are its own extraction, and it read zero items from that list. What bridges the two: the ledger as the source, a mapping file, or ids minted by `--dump-items`?
2. **Both directions.** A plan source that covers fewer items than its file holds. An open §f item that no source declares. Should both be findings?
3. **Lists outside `## f)`.** A numbered next-task list without status markers is invisible to both gates and to both WARNs. Is the plan the right place to declare "this heading is a next-task list", or is that a report-template question?
4. **Shared validators.** Step cap, task range, cycles, ratings, order. Should this binary own them, so that a renderer in any language is checked by one program, or should it only check a rendered file? The root module is stdlib-only, so the decode is hand-written.
5. **A read-only check of a rendered plan.** `rows` already walks every table of the plan. An arm with named columns could recompute the step sums, the minute ranges and the sort order, as the consumer's `check` command does. The fine-grain table carries a bold title row per task with empty cells, and `rows` counts it as a bare data row.
6. **The routed marker.** Should the "exemption that is a real check" asked for in #14 resolve through the same lookup as question 1, so `→ plan A21` is one more spelling of one rule? `main` at `1775f9b` has that check as a `Route` (`internal/docsfreshness/route.go`): an arrow that names a living doc and quotes a row title is held to that title; a `→ plan A21` arrow would carry a task id where a route carries a row title.
7. **Pre-flight parity.** Land-parity compares whole lines, lowercased and trimmed; padding inside a line is not normalised (`internal/docsfreshness/preflight_land.go:101-144`). That is why the harvest guide tells sessions to land rows unformatted or to pre-flight a formatted scratch copy (`docs-health/references/harvest-guide.md:60-67`, LarsArtmann/SKILLS). Could a renderer emit formatter-stable bytes for plan tables? TODO rows are still reformatted after they land: the consumer prints them unaligned and dprint pads them. Does generated text remove the problem or move it? It moved it on 2026-12-10: the first run of the plan's `todo-sync` appended 64 rows to `TODO_LIST.md`, 40 of them second copies of padded rows, because its row pattern matched only the unaligned cells the tool prints (`28df32d`, undone in `9fe1f97`).
8. **Pareto shares as a gate output.** Minutes per layer with ratchet pins, in the shape of `audit_max` and `annotate_max` (`internal/config/config.go:35-37`): no step over the cap, the vital layer under N percent of the minutes.
9. **A JSON schema for plans, published with the binary.** `ROADMAP.md:18-29` reserves `schema_version` for the config and for the `--json` face. A plan schema would be a third.

## What shapes the answers

- Judge and writer: "A public binary may judge a corpus; it may not rewrite one" (`docs/adr/0001-marker-grammar-ownership.md:47-48`). Validation and checks fit. A renderer fits only on stdout.
- A new battery row re-pins the golden and the provider tests together (`ROADMAP.md:21-29`).
- Exit codes `0` clean, `1` findings, `2` usage.

💘 Generated with Crush
