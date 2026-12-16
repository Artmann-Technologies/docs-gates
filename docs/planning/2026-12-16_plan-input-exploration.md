# Plan input: exact harvest verdicts instead of token overlap

**Date:** 2026-12-16
**Status:** Exploration complete — input to a design/ADR. Nothing implemented.
**Issue:** [#15](https://github.com/Artmann-Technologies/docs-gates/issues/15)
**Corpus read:** `LarsArtmann/AI-Speed-Test`, local checkout at `2a29435`
(2026-12-16; the issue cites `21a2473`), plan dir
`docs/planning/2026-12-10_11-06_SUPERB-three-measured-numbers-decide-local-vs-hosted/`.
**Code read:** this repo at `fcf95d3` (HEAD when this ran).

## What the plan data is (verified against the corpus)

The plan is one directory of JSON: `meta.json` plus one `tasks-<workstream>.json`
per workstream.

- `meta.sources` is a list of `[key, universe, description, home]`. `universe`
  is a count (`50`) or an id list; ids are `todo12` / `plan-A2` (a lettered id
  keeps its hyphen). The plan read here declares **20 sources, 484 items**.
- `meta.ledger` is a list of `[item, disposition, target, reason]` with
  `question`, `done`, `declined`, `roadmap`, `rule` as dispositions. The plan
  read here has **77 ledger rows**.
- A task names the items it covers in `sources`; `validate()` in
  `tools/plan_data.py` refuses the plan unless every declared item is in
  exactly one task or exactly one ledger row.
- The source's `home` names a file, but **not a heading**: the heading lives in
  the description text ("items of 'What to do next, in order'"). The `next`
  source points at `docs/status/2026-12-09_14-44_…md`, whose list sits under
  `## 4. What to do next, in order` (line 112), not under `## f)`.

## What this binary can see today (verified at `fcf95d3`)

- **No plan reader.** Fourteen verbs (`cmd/docs-gates/verbs.go`), 33 config
  keys (`internal/config/known_keys.go`), and the `run --json` document name no
  plan surface.
- **Item identity is extraction order.** `ExtractItems` returns text in file
  order; `--dump-items` prints `item N`. Nothing survives an insertion above an
  item, and nothing lets another file refer to the item.
- **The verdict is a proxy.** `tokenVerdict` (`internal/docsfreshness/check.go`)
  passes an item when 2 tokens share one living line and one is distinctive;
  a routed arrow is the only check beyond that (`routeVerdict`, `route.go`).
  A living row that names the item (`covers agent25`) is invisible to both.
- **Lists outside `## f)` are invisible.** `SectionFRe` is the only boundary;
  the near-miss WARNs cover headings shaped like `f`, a missing heading, and
  plain bullets inside a canon §f — a `## 4. What to do next` numbered list is
  outside all three. `--dump-items` on the 14:44 report extracts 0 items.
- **`rows` judges strike/routed state only** (`internal/docsrows/scan.go`). It
  cannot verify a plan's step sums, minute ranges, ratings or sort order; over
  the rendered plan every data row reads BARE, and the fine-grain table's bold
  title row (empty cells) counts as a bare data row.
- **Land parity is line-shaped.** `PreFlightParity` compares whole lines,
  lowercased and trimmed; padding inside a line is not normalised. The
  2026-12-10 `todo-sync` incident (64 appended rows, 40 second copies of padded
  rows, undone in `9fe1f97`) is the same fact seen from the writer's side.

## The decision everything hangs on: item identity

The plan's ids are **positional counts captured when the plan was written**
("next" is items 1..50 of that date's report). The gate's ids are **extraction
order captured when the gate runs**. Neither is an identity: either list can
change between the two measurements, and the plan's own header already counted
37 and 30 where the files held 50 and 50. A plan input built on positional
numbers would report false exactness.

**Recommendation: content-addressed item ids.**

- Canonical text: lowercase; strip a leading strike (`~~…~~`), a task marker
  (`- [ ]` / `- [x]`), and everything from a routed arrow on
  (`splitRoute`'s head); collapse whitespace; trim.
- `fingerprint = sha256(canonical text)` (first 12 hex characters for display,
  full digest in JSON). Collisions inside one source fall back to a stable
  ordinal suffix, never to silence.
- The plan's source record grows a `members` list: `{"id": "next12",
  "fingerprint": "…", "text": "…"}`. Tasks keep `sources: ["next12", …]`; the
  ledger keeps item ids. The join is fingerprint → plan id → task or ledger
  row, with the plan id recoverable in every finding.
- The fingerprint deliberately survives resolution: striking, ticking or
  routing an item must not change its identity, or a harvest would orphan the
  plan row that explains it.

The canonical text must live in one place in this binary (one function, one
test table), because the writer, the judge and the plan validator all need it.
That is the same "one definition, never re-copied" rule the report vocabulary
already follows.

## Answers to the nine questions

### 1. A `plan` input and matching

Yes — as an **opt-in freshness mode** (`--plan-dir=DIR`, config `plan_dir`),
read-only, stdlib JSON decode, no new verb. It reads `meta.sources`,
`tasks-*.json` `sources`, and `meta.ledger`, and flips the verdict for an
extracted item whose fingerprint is declared:

- covered by a task → passes (the task id is named in verbose output);
- a ledger row → passes and names the disposition (`done`, `declined`,
  `roadmap`, `question`, `rule`);
- declared by no task and no ledger row → the plan is invalid; that is the
  consumer's validator's finding, reported as a plan error (exit 2), not as a
  harvest finding.

Undeclared open items keep the token bar: a plan makes declared items exact,
it does not silently exempt the rest. `--plan-strict` can later turn an
undeclared item into a finding (see question 2).

### 2. Both directions

Both are findings, with names that say which direction broke:

- **PLAN STALE** — the plan declares an item the source no longer holds. A
  renamed or deleted §f row; re-key the member, or ledger it `done`.
- **PLAN GAP** — the source holds an open item the plan never declared. This is
  the failure the input exists to catch, and it is invisible to a count.

The plan's header miscount is the proof that a per-source count sees neither
(the 37/30 against 50/50). Both are exit 1; no ratchet initially (the
`audit_max` pin is the fallback if a first fleet run proves noisy, and it
ratchets down, never up).

### 3. Lists outside `## f)`

The plan is the right place to declare "this heading is a next-task list", not
the report template. A source record grows a selector:
`heading: "What to do next, in order"` (or a regexp), `grammar: "numbered"`.
The gate then extracts that report's list under the declared heading, with the
existing numbered-line grammar. Do not loosen `SectionFRe` globally: that would
make every `## 4.` list a harvest input and collide with the near-miss doctrine
(one canon shape, loud blind spots). A declarative selector is scoped, checked,
and invisible to repos without a plan.

### 4. Shared validators

The verdict slice needs only three plan facts: declared members, task coverage,
ledger dispositions. Decode those and refuse a malformed or internally
inconsistent plan (exit 2). Do **not** bundle a full plan validator with the
verdict. A `plan check` verb is a separate decision with a real payoff — one
validator for every renderer, replacing the consumer's Python `validate()` — but
if it lands, it must be the _only_ validator (the consumer calls the binary, as
fleet scripts already exec it), or two validators drift. Do not take ownership
of rendering: judge-only, per ADR 0001.

### 5. A read-only check of a rendered plan

No, not now. The rendered file is a function of the data; checking the data
plus the consumer's byte-level `check` (re-render and diff) covers it without a
second implementation. `rows` should stay a strike/routed judge; a future
`--columns` arm with named columns could recompute sums, but a plan-specific
arm would put the consumer's arithmetic inside the battery. Revisit only if a
second repo renders plans and no renderer check exists.

### 6. The routed marker

A `→ plan A21` arrow should be a **third closure resolved through the same
data**, not a new spelling of `Route`. `Route` is defined as living doc + row
title (`Route.Doc`/`Route.Title`); a plan task id is neither. Land the plan
input first, then add `planVerdict` (fingerprint → task/ledger) and let an
arrow that names a plan task resolve through it. Only with content-addressed
ids: `→ plan A21` against positional ids would rot exactly like a stale row
title. Until then, a plan-aware report is better served by the plan input than
by an arrow.

### 7. Pre-flight parity

Generated text moves the problem, it does not remove it: the `todo-sync`
incident produced 40 duplicate padded rows because the tool's row pattern knew
only its own unaligned output. Two honest paths: a renderer emits formatter-
stable bytes (dprint-equivalent), or the gate grows structured row operations
(insert/update by row key) and land-parity records row keys, not whole lines.
The second belongs to the already-listed "pre-flight model growth" in ROADMAP.
Neither belongs in the verdict slice; keep telling sessions to pre-flight the
formatted scratch copy (the harvest guide) until one of them lands.

### 8. Pareto shares as a gate output

No battery gate. Layers, minutes and the "vital layer under N percent" rule are
the plan's own arithmetic (the plan declares them; the validator enforces
step/task bounds). Emit the shares from the `plan check` verb if it lands; a
battery row would duplicate the validator and force a golden/provider re-pin for
a number no other repo has.

### 9. A JSON schema for plans

Version it inside the plan (`meta.schema_version`) and refuse an unknown major,
the same doctrine ROADMAP reserves for the config and the `--json` face. Do not
publish a separate schema document until the check lands; a schema with no
checker is a claim, not a contract. The plan input itself needs no new
`schema_version` on the battery's side until `--plan-dir` becomes a battery row.

## Recommended first slice (smallest thing worth building)

1. `freshness --dump-items --json` (additive face): report, item index,
   canonical text, fingerprint, state (open/struck/ticked/skip/routed), judged
   tokens, route. This mints the stable id and makes the join testable before a
   single verdict changes. `schema_version: 1` in the document.
2. `--plan-dir=DIR` on freshness: decode the plan (members, tasks, ledger),
   validate it enough to use it, and flip declared items exactly. Undeclared
   items keep the token bar. No new battery row, no provider change.
3. Tests: a fixture plan in the package (the real shapes: int and list
   universes, lettered ids, all five dispositions); a mutated plan proving
   PLAN GAP and PLAN STALE; a plan-less repo byte-identical to today (the
   parity invariant); a malformed plan exiting 2.
4. Docs: three domain terms (plan source, plan item, disposition), the config
   key, the usage line, the CHANGELOG entry.

Out of scope for the slice: plan validation ownership, rendered-plan checks,
Pareto gates, schema publication, `→ plan` arrows, structured pre-flight rows.

## Open owner questions

1. Does the consumer accept fingerprints in its plan format? The AI-Speed-Test
   plan (484 items, 77 ledger rows) would need a one-time migration.
2. Mode or verb? A freshness mode keeps one verdict per item and reuses the
   corpus; a `plan` verb would still need the same extraction. The mode is
   smaller.
3. Strict or fallback for undeclared items? Recommendation: fallback to the
   token bar first, strict after one repo proves clean.
4. Should a plan replace `--audit-all`'s token proxy per repo, with the ratchet
   pinned at the first honest count? Recommendation: yes, opt-in per repo, and
   never widen a plan's reach beyond its declared sources.

## Evidence

- `python3 -c` over `meta.json` (local checkout `2a29435`): 20 sources / 484
  declared items / 77 ledger rows (2026-12-16).
- `docs-gates freshness <AI-Speed-Test> --dump-items …14-44…` → 0 open items;
  `rg -n '^## 4\. What to do next, in order'` → line 112.
- `docs-gates rows --bare <rendered plan>` → every data row BARE.
- Code: `internal/docsfreshness/{reports,check,route,preflight_land}.go`,
  `internal/docsrows/scan.go`, `cmd/docs-gates/verbs.go`,
  `internal/config/known_keys.go`.
