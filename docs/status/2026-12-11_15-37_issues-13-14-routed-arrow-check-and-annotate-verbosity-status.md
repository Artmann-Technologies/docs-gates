# Issues #13 + #14 (routed-arrow check, annotate verbosity) — status after the second execution session

## Scope

Report time 2026-12-11 15:37 CET, repo `Artmann-Technologies/docs-gates`, HEAD
`42e76de` (clean tree — the auto-commit daemon swept every edit of this session;
65 daemon commits since the session baseline `db10ea8`).

VERIFIED in this session, by command:

- `go build ./...` at `42e76de` — compiles.
- `go test -count=1 ./...` at `42e76de` — 15 of 17 packages ok; RED in
  `internal/docsfreshness` (2 tests) and `internal/battery` (`TestParityGolden`,
  the routed arms). All three reds belong to the in-flight "loose route" change
  (section b).
- `golangci-lint run ./...` at `42e76de` — 5 findings, all in the in-flight
  change (section b). `go vet ./...` clean. `golangci-lint fmt --diff` clean.
- At `d359844` (04:32, the last commit before the in-flight change): root
  suite 17/17 ok, `golangci-lint` 0 findings (root and `pkg/provider`), provider
  tests ok, `erraudit lint --type-aware` rc 0, `erraudit nolint-audit` 17/17
  needed 0 stale, `scripts/stack-drift-check.sh` OK, `dprint check` clean on
  every edited markdown file.
- Dogfood battery over this repo at `d359844`: 9 gates PASS, `cadence` FAIL
  (pre-existing, section c).
- Read-only replay over `~/projects/crm` at `e83924d2` with two binaries
  (baseline `db10ea8` vs the first #14 semantic): 321 reports, 2253 vs 2292
  unharvested items (section d).
- `docs-gates archive .` (dry-run) over this repo: 6 reports archivable, 8
  skipped with 209 open §f items.

NOT verified, and why:

- The in-flight change itself: no test run passed after it, no golden re-pinned,
  no lint pass, no dogfood run (the session was interrupted mid-edit).
- crm under the in-flight semantic: not re-measured. The baseline binary and
  every measurement file of the first pass lived under `/tmp/dg-work`, which is
  gone; the before/after must be rebuilt from `db10ea8`.
- `go test -race`: `TestReplaySpeedGuard` failed once at 6.011 s against its
  6 s race limit while a background corpus replay was using the same CPU. Not
  re-run idle, not compared against a `db10ea8` worktree — noise or
  regression is undecided.
- Everything that needs the nix devShell: `nix develop` fails on the erraudit
  go-modules `vendorHash` (the input moved to `3daae9f` at 00:32), so
  `nix flake check`, `buildflow`, and the pre-commit `docs-battery` leg did not
  run. Host tools stood in (`go1.27.4`, `golangci-lint 2.15.0`, `erraudit`,
  `dprint 0.64.3`).
- CI: nothing was pushed (the daemon never pushes), so no CI run covers this
  session. The last run, `48675050073` on `1775f9b`, was red on
  `go=golangci-lint` and `dogfood=battery over this repo`.
- Both issues are still OPEN on GitHub; no comment was posted on either.

## a) Fully done

Verified at `d359844` and unchanged in `42e76de` unless named in section b.

1. ~~**Issue #13 — the battery prints the offending line under every annotate~~ done at `ec4f3c6` — the Usage paragraph is re-wrapped; `TestUsageDocumentsTheRoutedClosure` is green
   finding.** `internal/battery/battery.go` passes `--verbose` in
   `annotateArgs`; the bare `annotate` verb keeps one line per finding for
   scripts. Covered by `TestRunAnnotateFindingCarriesItsLine` (strict,
   pinned-ratchet and `--json` legs; fails when the flag is removed), by the
   new `battery-findings` parity arm, and by both help texts
   (`internal/battery` Usage, `docs-annotate --verbose`).
2. ~~**Issue #13 golden hand-diff.** `battery-findings.txt` differs from the~~ done at `47412ab` — the expectation is the lowercased candidate line
   pre-fix output by exactly the two snippet lines; nothing else moved. The arm
   needed `testdata/parity/corpus-ratchet/TODOS.md` so cadence stays green.
3. ~~**Issue #14 — a routed arrow is a checked closure.** One definition of~~ done at `a991f4a` — directive on its own line, three lines wrapped, `docNameTokens` deleted; `golangci-lint run` 0 issues
   "routed arrow" (`docsfreshness.RoutedArrow`: the writer's bold `**→ …**`
   marker or a `→ routed` tail; a prose pipeline arrow is not a route) is read
   by the freshness gate and by the rows gate (`internal/docsrows/scan.go`
   dropped its private regex). An arrow naming a living doc and quoting a row
   title passes exactly while a living-doc line carries that title; a missing
   title is a finding that names the row's likely new home.
4. ~~**Issue #14 — the arrow's words left the item's quorum.** Attributions,~~ done at `5c862c7` — three goldens re-pinned and hand-diffed; fixture items 8 to 10 carry the consumer grammar, both outcomes
   `--explain-item`, `--dump-items`, `--margins`, the pre-flight bind leg and
   the audit DRIFT hint all speak route. Tests: `route_test.go`,
   `route_check_test.go`, `route_run_test.go`, `margins_dump_test.go`,
   `usage_test.go` (a sabotage run with `RoutedArrow` forced false failed 13
   tests). Parity: corpus `corpus-routed` plus six arms and goldens
   (`audit-all-routed`, `explain-routed`, `dump-items-routed`,
   `preflight-route-bind`, `preflight-route-replace`, `battery-findings`).
5. ~~**Pre-existing CI red fixed: a malformed config refusal names line:column~~ done at `5c862c7` — measured 2026-12-11 17:40 at crm 92404df5 against a db10ea8 worktree: 2381 to 2386 findings, 2 coincidence passes gone, 7 new arrows that name no findable row
   again.** The 2026-11-29 move to `encoding/json/v2` left
   `withSyntaxLocation` matching the v1 `json.SyntaxError`, so the FATAL line
   lost its `(line N, column M)` suffix and
   `TestLoadParseRefusalNamesLineColumn` was red for twelve days behind a red
   lint step. `internal/config/errors.go` now matches
   `*jsontext.SyntacticError` (`ByteOffset` is the offending byte's own
   index); the test gained a truncated-document case. Live: `FATAL: parsing
   …/.docs-gates.json: jsontext: invalid character … (line 3, column 20)`.
6. ~~**Pre-existing CI red fixed: `isStruckItem` unused.** `isExemptItem` and~~ done at `5c862c7` — `go test -race` green on docsfreshness, battery, docsrows and config; the speed guard took 2.69 s, the db10ea8 worktree passed too
   `ExtractOpenItems` call it again (see section d for how it came back).
7. ~~**Docs for the first semantic** (now partly stale, section b): `README.md`~~ done at `5cd966e` — README 5e9eb80, DOMAIN_LANGUAGE f125391, CHANGELOG 5cd966e (land-parity OK), docs-health SKILL.md in SKILLS
   (exit-code table, adopting section, annotate section, "Routed arrows are
   checked, never exempted"), `FEATURES.md` (freshness, annotate, parity count
   24), `docs/DOMAIN_LANGUAGE.md` (routed arrow, route, quoted row title; the
   `gate` and `verb` rows said five gates and seven verbs, now ten and
   fourteen), `AGENTS.md` (three non-obvious facts, parity count),
   `CHANGELOG.md` `[Unreleased]` (two Fixed, one Changed; pre-flight SAFE,
   `--land-parity` OK, landed byte-exact), and the docs-health skill
   (`SKILL.md`: the matcher facts bullet and the 2026-11-20 routed-verdict
   passage, whose "the battery validates the shape" claim was false before).
8. ~~**Dogfood corpus kept honest.** The first semantic took this repo's~~ done at `5c862c7` — lint, fmt, vet, erraudit lint, nolint-audit, stack-drift, provider suite and the battery: only `cadence` red, the ritual debt of item 11
   `audit-all` from 0 to 4 unharvested over 37 reports. All four were closed
   the way the gate teaches, none pinned: two arrows made exact with quoted
   row titles (12-30 report §f.13 and §f.15), one evidence-backed strike
   (§f.14, D2, `done at 1502031` — the commit that raised the root floor to
   1.27), one real harvest into ROADMAP (11-14 15-52 report §f.39, the
   BuildFlow failure-detector idea; the first wording was UNSAFE on the
   boundary tokens `loop` and `nothing`, the rewording SAFE). Result:
   `audit-all` 0 unharvested, `annotate` 216 struck items 0 findings,
   `routing` 0 unrouted.

## b) Partially done

1. **IN FLIGHT (red at `42e76de`): the loose-route semantic.** Real-corpus
   verification (section d) showed the first semantic flags routes whose rows
   exist. The redesign: an EXACT route (living doc plus quoted title) is
   judged by its title alone, as before; a LOOSE route (no quoted title, or no
   living doc named — the fleet's dominant `→ TODO_LIST <section> <row> row`)
   is verified while the arrow's own destination words (minus the living docs'
   names and the grammar words `routed`, `row`, `section`) point at ONE living
   line under the harvest bar; only an unverified loose route falls back to
   the item's own words. Head and arrow vocabularies never share a quorum.
   CODE DONE: `route.go` (`exact()`, `looseReason`, `arrowEvidenceTokens`,
   `livingDocNameTokens`, `routeGrammarTokens`, new `routeDetail`),
   `check.go` (`routeVerdict`, `judgedText`), `explain.go`, `dumpitems.go`
   (`routeShape`), `preflight_report.go` (`bindViaCandidate`), `audit.go` DRIFT
   hint, the Usage text and the package doc, the `margins.go` comment.
   TESTS REWRITTEN: `route_test.go`, `route_check_test.go` (loose verified,
   stale loose, the mixed-quorum coincidence pass, outside routes, attributions),
   `route_run_test.go` (Run, explain, margins, pre-flight bind by words),
   `margins_dump_test.go`.
   STILL RED, exactly:
   - `TestUsageDocumentsTheRoutedClosure` — the Usage paragraph wraps
     `"<row title>" row` across a line break; re-wrap the text.
   - `TestPreFlightBindsALooseRouteByItsWords` — the test expects the
     candidate line in its original case; the pre-flight prints the lowercased
     living-doc line. The code is right, the expectation is wrong.
   - `TestParityGolden` — the routed goldens (`audit-all-routed`,
     `explain-routed`, `dump-items-routed`, possibly the two pre-flight arms)
     still pin the first semantic: `audit-all-routed` wants 5 unharvested, the
     loose semantic reports fewer (its item 3 resolves by its words). Re-pin
     with `PARITY_UPDATE=1`, then hand-diff.
   - Lint, 5 findings: `routeGrammarTokens` needs the package's
     `//nolint:gochecknoglobals` directive (`route.go:52`), `golines` on three
     long lines (`route.go:415`, `route_run_test.go:397`, `route_test.go:356`),
     and `(*Corpus).docNameTokens` is now unused (`route.go:378`) — delete it.
     NOT DONE: re-sync the docs of a.7 to this semantic (the CHANGELOG line is
     landed and stamped, so it needs a rewrite-mode pre-flight with `--replace`),
     re-measure crm, re-run the dogfood battery and the whole quality loop.
2. **Issue closing.** Neither #13 nor #14 is closed or commented; both wait for
   a green tree and the owner's word.
3. **The docs-health skill edit** (`~/projects/SKILLS/docs-health/SKILL.md`,
   daemon-committed there, not pushed) describes the first semantic ("an arrow
   without one leaves the item's OWN words to the token bar") — stale against b.1.
4. **Quality loop at HEAD.** Green at `d359844` for everything except the race
   guard (scope); red at `42e76de` for the b.1 reasons only.

## c) Not started

1. **The cadence ritual** (`ARCHIVE-OVERDUE`, oldest unarchived report 29 days
   against 21). Dry-run: 6 reports are archivable now, 8 are skipped with 209
   open §f items (47, 46, 47, 3, 16, 50 by report). Deliberately NOT applied:
   four of the six "archivable" reports carry no `## f)` heading, and their
   bullet next steps are invisible to the harvest (the gate's own WARN) —
   archiving them would bury open work behind a zero-open count.
2. **nix devShell repair.** `nix develop` fails: erraudit `3daae9f`
   go-modules `vendorHash` mismatch (`specified sha256-xOh5adav…`, `got
   sha256-+kucVhyG…`). Owner lane until said otherwise; it blocks `nix flake
   check`, `buildflow` and the pre-commit `docs-battery` leg.
3. Pushing the train (65 unpushed commits) and watching CI.
4. `docs/drafts/2026-12-10_freshness-plan-input.md` — an issue draft that
   appeared at 03:00 during this session, not written by it. Untouched.
5. The smaller ideas of section f, items 14 and below.

## d) TOTALLY FUCKED UP (caught, recorded; the fix is in flight)

1. **The first #14 semantic was wrong for the fleet.** It was designed from
   the issue's canonical quoted arrow and from this repo's four items, and
   shipped with tests, goldens and docs. The crm replay then showed 41 newly
   flagged items whose rows exist (`→ TODO_LIST Funnel UI redesign follow-ups
   F29 Deploy the unreleased tree row …`; the gate's own hint named the row
   while counting the item unharvested) against 2 fixed — the exact pain the
   issue was filed to remove, made larger. Root cause: no consumer corpus was
   replayed before the design was frozen. The loose-route redesign (b.1) is
   the fix; it is unverified.
2. **A silent revert.** Daemon commit `5da651d` (00:32) replaced both
   `isStruckItem` call sites with the inline `strings.Contains(item, "~~")`
   and left the function unused — the CI lint red came back. Whether that was
   the previous session's restore step or a foreign write is unknown. Caught by
   `golangci-lint` at the start of this session and restored. The handoff
   summary still claimed the fix was done: a summary is a claim, the tree is
   the state.
3. **Docs and a stamped CHANGELOG line landed for a semantic that then
   changed.** `--land-parity` now pins words that are no longer true until b.1
   re-syncs them.
4. **`TestReplaySpeedGuard` under `-race`: 6.011 s against 6 s.** Measured
   under CPU contention; not classified.
5. **The measurement workspace evaporated.** `/tmp/dg-work` held the baseline
   binary, the crm outputs and the pre-fix golden copy; after the ten-hour gap
   it is gone. Evidence quoted in this report is what was read at the time,
   not what can be re-read now.
6. **A throwaway debug test was written into the package** (`zz_debug_test.go`,
   three attempts, one of them not compiling) and trashed again; none reached a
   commit window.

## e) WHAT WE SHOULD IMPROVE

1. **Replay a consumer corpus before freezing a design, not after.** For a
   gate change the order is: read the consumer's real grammar, replay
   before/after on the consumer, then tests, goldens, docs. Here the docs and
   the CHANGELOG came before the crm replay and had to be retracted.
2. **Put the consumer's grammar in the parity corpus.** `corpus-routed` carries
   the issue's canonical shapes only; the shape that broke the design
   (`→ TODO_LIST <section> <row> row`, bold, sometimes swallowing the item's
   tail) is in unit tests now and should be a golden too.
3. **Treat a handoff summary as claims to verify.** The first ten minutes of
   this session (tree diff, lint, the 00:32 revert) found what the summary
   denied. Do that pass first, always.
4. **Finish before documenting.** The CHANGELOG entry should be written once
   the behavior survived its first real-corpus replay.
5. **Give the race guard a margin or isolate it.** A 6 s limit met at 6.011 s
   under a loaded machine is a flake waiting for CI's `test (race)` step
   (it has failed there before: run `f6900ed`).
6. **Write measurement artifacts somewhere that outlives `/tmp`** when a
   before/after will be quoted later (a `docs/drafts/` or `/tmp` path that is
   re-created is not evidence).
7. **The archive verb's "zero open §f" is not "nothing left".** A report with
   no `## f)` heading archives as resolved while its bullet next steps are
   invisible to the harvest. The verb could refuse (or warn) on the same
   near-miss signal freshness already prints.
8. **Observability for loose routes.** A count of "verified by words" routes
   per replay would let a maintainer tighten arrows to quoted titles over
   time; today only `--explain-item` shows it.

## f) Up to 50 things we should get done next

Items 1 to 9 were the in-flight work of this session; each is struck with
evidence now, item 9 too, on the owner's instruction. Items 11 to 22 are
harvested into TODO_LIST section 13 and ROADMAP.

1. Re-wrap the freshness Usage paragraph so `"<row title>" row` sits on one line (fixes `TestUsageDocumentsTheRoutedClosure`). <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
2. Fix the expectation of `TestPreFlightBindsALooseRouteByItsWords` to the lowercased candidate line. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
3. Clear the five lint findings of the loose-route change (the `gochecknoglobals` directive on `routeGrammarTokens`, three `golines` lines, the unused `docNameTokens`). <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
4. Re-pin the routed parity goldens with `PARITY_UPDATE=1`, hand-diff every changed line, and add the consumer's prose arrow as a fixture item. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
5. Re-measure crm under the loose semantic against a rebuilt `db10ea8` baseline; expect the 41 newly flagged routes to pass by their words and list every item that stays red with its reason. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
6. Re-run `go test -race` on the touched packages on an idle machine and compare `TestReplaySpeedGuard` against a `db10ea8` worktree. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
7. Re-sync README, FEATURES, AGENTS.md, DOMAIN_LANGUAGE, the CHANGELOG line (rewrite-mode pre-flight with `--replace`) and the docs-health skill to the exact/loose semantic. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
8. Run the whole quality loop again at the final HEAD (lint, fmt, vet, erraudit, nolint-audit, stack-drift, provider suite, dprint) and the dogfood battery. <!-- fresh:skip: in-flight in the tree at 42e76de, resumed on owner instruction, then struck with evidence -->
9. ~~Close #13 and #14 with an evidence comment each, on the owner's word. <!-- fresh:skip: owner-gated — the issues close on the owner's word, not this session's -->~~ done at `a1929a2` — closed on the owner's instruction 2026-12-11 22:35 with an evidence comment each (issuecomment-7635681720, issuecomment-7635683023)
10. ~~Harvest items 10 and below of this section into TODO_LIST or ROADMAP (the newest-report freshness gate is red until then).~~ done at `TODO_LIST.md` — items 11 to 16, 19, 20 and 22 sit in TODO_LIST.md section 13, items 17 and 18 in ROADMAP.md; pre-flight SAFE
11. ~~Run the cadence ritual properly: annotate the 209 open §f items of the six skipped reports dated 11-12 and 11-14, harvest the bullet next steps of the four reports without a `## f)` heading, then `docs-gates archive . --apply` until cadence is green.~~ done: the 2026-12-12/13 cadence ritual gave 275 next-step entries across thirteen reports a verified verdict, harvested the uncarried ones and archived twelve reports; cadence is ARCHIVE-HEALTHY and the battery 10/10 (the 12-12 20-02 report addendum)
12. ~~Repair the nix devShell (erraudit go-modules `vendorHash` at `3daae9f`), then run `nix flake check --all-systems --no-build`, `buildflow --build-mode dev` and the pre-commit `docs-battery` leg.~~ done at `2472980`: the two erraudit input overrides are gone, the lock follows erraudit's own, and the flake checks, the dev-mode loop and the battery leg are green (the 12-12 20-02 report, section a)
13. ~~Push the train and read the CI runs: `go` should be green for the first time since 2026-11-29, `dogfood` stays red until item 11.~~ done: `origin/main` moved to `8357a8f` by a push I did not make; CI run 49023228194 reads `go` green for the first time since 2026-11-29 and `dogfood` red on cadence only, paid by item 11
14. Decorate a wrong-typed config value (`*json.SemanticError`, which already names the JSON pointer) with line:column as well — the 11-14 18-31 report §f.36 asked for the key, the position is one `ByteOffset` away.
15. Decide whether the bare `freshness --audit-all` verb should honor the config `audit_max` (today only the battery passes the flag, while the bare `annotate` verb honors its config key); align or document.
16. In the SKILLS repo: let the docs-health writer's `r` kind render an exact arrow (quoted row title) so every new route is pinned from the day it is written, and add the route grammar to `resolving-items.md`.
17. A freshness summary line per replay — `closed: X done · Y routed (open work) · W not-do` — the docs-health `upstream-notes.md` proposal; the route check now knows the verified routes.
18. Report a count of loose routes verified by words per replay, so arrows can be tightened to quoted titles over time.
19. Make the archive verb warn or refuse on a report whose next steps are bullets outside a `## f)` section (the freshness near-miss WARN, applied where it buries work).
20. File the two remaining "foreign-repo fuel" rows of the archived 11-14 15-52 report (§f.38, §f.40) upstream in BuildFlow, or harvest them into ROADMAP like §f.39 was.
21. ~~Add a fixture for the bold arrow that swallows the rest of its item (`… in **→ TODO_LIST <section> <row> row <item tail>**`) to `corpus-routed`.~~ done at `5c862c7` — fixture item 9 of corpus-routed
22. Settle `TestReplaySpeedGuard`: a wider race margin or an isolated run, so CI's `test (race)` step stops flaking on a loaded runner.

## g) Questions I cannot answer myself

1. **Loose or strict?** The in-flight change verifies an unquoted arrow when
   its own words point at one living row. A strict reading of #14's ask A
   would instead require the quoted title and flag every other arrow — which
   is 41 more findings on crm for routes whose rows exist. I recommend loose.
   Which one do you want? The answer decides whether b.1 is finished or
   reverted.
2. **Who runs the cadence ritual?** Making `cadence` (and with it the CI
   dogfood job) green means annotating 209 open §f items across six reports,
   many of them owner-gated rulings, plus the buried bullet next steps of four
   reports without a `## f)` heading. Is that a session's job on your word, or
   an owner docs-health window?
3. **Is D2 ruled?** I struck "Ruling: D2 (owner-gated)" in the 12-30 report as
   `done at 1502031` because the root floor is 1.27 since that commit, AGENTS
   carries the one-floor sentence, and the TODO row was purged as done on
   2026-11-25. The item is labelled owner-gated: did you rule, or should it
   go back to routed?
