# Status 2026-12-11 22:44: issues #13 and #14 closed, loose routes landed, CI race fixed

## Scope

Second resume of the issues #13/#14 session (first report:
`2026-12-11_15-37_issues-13-14-routed-arrow-check-and-annotate-verbosity-status.md`,
pinned at `42e76de`). This report covers the work from `42e76de` to the
tree at 22:44 on 2026-12-11: finishing the loose-route redesign, its
re-measurement, the doc re-sync, the report harvest, closing both issues,
and the CI reading that followed. Only what this session did and noticed
is reported; nothing else was researched.

## a) Fully done

- **Loose-route redesign is green.** Usage re-wrapped (`ec4f3c6`), the
  pre-flight bind expectation fixed (`47412ab`), five lint findings
  cleared (`a991f4a`), `docNameTokens` deleted, the `routeGrammarTokens`
  directive on its own line. `go test ./...`, `golangci-lint run`,
  `golangci-lint fmt --diff`, `go vet`, `erraudit lint --type-aware`,
  `erraudit nolint-audit` (17 needed, 0 stale) and `stack-drift-check`
  are all clean; the provider module's tests and lint pass.
- **Parity re-pinned and hand-diffed** (`e7a2055`, `5c862c7`): the three
  routed goldens changed only in the intended way (5 findings to 3, the
  `checkable` wording to `exact`/`loose`). `corpus-routed` gained items 8
  to 10 in the consumer's grammar (`**→ TODO_LIST Routed from the <date>
  sweep <row words> row**`, one with the item tail after the arrow): two
  pass by their words, one is flagged and taught the exact shape. That
  also moved `preflight-route-bind.txt` (one new bind line).
- **crm re-measured, read-only** (crm `92404df5`, baseline `db10ea8` in a
  worktree): 2381 to 2386 findings. Two coincidence passes are gone (the
  issue's repro item and one more); seven arrows that name no findable
  row are new findings, each with "pin the row". The 41 true routes the
  strict reading flagged now pass by their words.
- **Docs re-synced to exact/loose**: README, FEATURES, AGENTS.md
  (`5e9eb80`), DOMAIN_LANGUAGE (`f125391`), CHANGELOG (`5cd966e`, landed
  byte-exact from a SAFE rewrite-mode pre-flight, land-parity OK), and
  the two passages of the docs-health `SKILL.md` in SKILLS.
- **Race**: `go test -race` green on docsfreshness, battery, docsrows and
  config on an idle machine; the speed guard took 2.69 s and the
  `db10ea8` worktree passed too. Item 22 stays open as CI hardening.
- **First report closed out**: items 1 to 10 and 21 struck with evidence;
  items 11 to 16, 19, 20, 22 harvested into TODO_LIST section 13, items
  17 and 18 into ROADMAP (first wording UNSAFE on six tokens, reworded,
  then SAFE). audit-all 0 over 38 reports.
- **Issues #13 and #14 closed** on the owner's instruction, each with an
  evidence comment (voice checker 0 FAIL, 0 WARN; drafts kept in
  `docs/drafts/2026-12-11_close-issues-13-14-comments.md`).
- **CI read**: `ci` on `a1929a2` (pushed): provider green, dogfood red on
  `cadence` (expected, item 1), `go` red in `test (race)`. The race is a
  pre-existing one in `internal/docspurge` (2026-11-25 tests, not this
  session's code): four tests call the process-global `CaptureOutput`
  under `t.Parallel()`. Reproduced locally, then serialized like the
  package's other capture tests; `go test -race ./internal/docspurge/`
  green.

## b) Partially done

- **CI proof of the docspurge fix**: fixed and verified locally; the CI
  run that shows a green `go` job does not exist yet (the daemon commits,
  the owner pushes).
- **The loose-route reading of Ask A** is implemented, measured and
  documented, but the owner has not confirmed it against the strict
  reading (question 1).
- **nix-backed checks**: none ran. `nix develop` is still broken by the
  erraudit go-modules `vendorHash` mismatch (TODO_LIST section 13).

## c) Not started

- The cadence ritual itself (209 open §f items in the 11-12 and 11-14
  reports, four reports with bullet next steps and no `## f)` heading).
- Everything else now sitting in TODO_LIST section 13 and the two ROADMAP
  bullets.

## d) TOTALLY FUCKED UP (caught, recorded)

- **The first harvest wording was UNSAFE** ("harvest", "docs-health",
  "ritual", "erraudit", "count", "today" pushed over the generic bar;
  four historical items would have flipped). Caught by the pre-flight
  against a pre-edit worktree, reworded. The daemon had already committed
  the bad version; it was rewritten in place within minutes.
- **Two clumsy scripted edits**: one dropped a function signature line
  (build broke, restored in two steps), one restored a tracked file from
  `HEAD` with `git show >` before checking whether HEAD already held the
  append (it did; recovered from the saved pre-edit copy). Both were my
  own files, nothing foreign was touched.
- **A `comm` on unsorted input** produced a wrong first crm diff; caught
  by its own warnings and redone with sorted keys and full reason blocks.
- **Final lint was reported as "not finished"** in the session summary
  while the host was saturated; rerun at 22:30: 0 issues.

## e) WHAT WE SHOULD IMPROVE

- **Pre-flight before the first write, not after**: the harvest rows were
  appended, formatted, then judged. Judge a draft against a pre-edit
  worktree first, then land once.
- **The daemon commits mid-edit**: an unsafe living-doc wording can be in
  history for minutes. Keep living-doc edits to one atomic write.
- **Capture tests should be impossible to parallelize**: the
  `CaptureOutput` footgun is documented, yet four more tests grew around
  it. A helper that takes `*testing.T` and forbids `t.Parallel()` (or a
  build-tag guard) would remove the class.
- **`corpus-routed` should carry every consumer grammar**: the crm shape
  was missing; a fixture per known grammar would have surfaced the
  strict/loose gap before the crm replay did.
- **LSP diagnostics in this repo are stale cache artifacts**: they still
  show the three route.go findings that golangci reports as fixed.

## f) Up to 50 things we should get done next

1. Run the cadence ritual for the 11-12 and 11-14 reports **→ routed to TODO_LIST.md section 13, the "Run the cadence ritual for the 11-12 and 11-14 reports" row**
2. Repair the nix devShell, then run the nix-backed checks **→ routed to TODO_LIST.md section 13, the "Repair the nix devShell (go-modules" row**
3. Read the next CI run: the go job green for the first time since 2026-11-29 once the docspurge serialization is pushed; the dogfood job stays red until item 1 **→ routed to TODO_LIST.md section 13, the "Push the train and read the CI runs" row**
4. Decorate a wrong-typed config value with line:column as well **→ routed to TODO_LIST.md section 13, the "Decorate a wrong-typed config value" row**
5. Decide whether the bare audit-all verb honors the config ratchet **→ routed to TODO_LIST.md section 13, the "Decide whether the bare" row**
6. Let the item writer render an exact arrow, and add the route grammar to its docs **→ routed to TODO_LIST.md section 13, the "render the" row**
7. Make the archive verb warn on bullet next steps outside a f) heading **→ routed to TODO_LIST.md section 13, the "Make the archive verb warn or refuse" row**
8. File the two remaining foreign-repo fuel rows upstream, or park them **→ routed to TODO_LIST.md section 13, the "File the two remaining foreign-repo fuel rows" row**
9. Settle the replay speed guard for loaded CI runners **→ routed to TODO_LIST.md section 13, the "a wider race margin or an isolated run" row**
10. A freshness summary line per replay **→ routed to ROADMAP.md ideas section, the "A freshness summary line per replay" row**
11. Count the loose routes verified by words per replay **→ routed to ROADMAP.md ideas section, the "Report how many loose routes were verified" row**
12. Decide the loose versus strict reading of issue #14 Ask A; strict means reverting the loose part of the route check to the `d359844` semantic. <!-- fresh:skip: owner-gated decision, asked as question 1 in section g -->

## g) Questions I cannot answer myself

1. **Loose or strict?** Ask A of #14 reads strict (a quoted title is
   required; anything else is judged on the item's own words). Strict
   flagged 41 true routes on crm; loose flags 7 arrows that name no
   findable row and keeps the coincidence fix. Loose is what is shipped
   and what issue #14 was closed on. Keep it, or revert to strict?
2. **Who runs the cadence ritual?** 209 open §f items keep `cadence`, and
   with it the dogfood CI job, red. It is annotation work over old
   reports; I can do it in a session, but it touches many reports I did
   not write.
3. **May a session close issues?** You told me to close these on done;
   TODO_LIST section 13 still carries the older "owner-gated" habit for
   issue closing. Which is the rule going forward?
