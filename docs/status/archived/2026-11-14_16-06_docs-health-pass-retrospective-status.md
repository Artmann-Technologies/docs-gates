> **Live remainder:** archived 2026-12-13 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# docs-health superb pass — retrospective status (what I forgot, what to improve)

**Scope line.** This report covers ONE session (≈12:57–16:05 CET, docs-gates
@ `main`): the owner-demanded docs-health AUDIT (harvest + annotate +
archive + living-doc repair), already fully reported in
`2026-11-14_16-02_docs-health-superb-audit-harvest-annotate-archive.md`.
THIS report is the retrospective the owner then asked for: forgotten
legs, self-critique, residual improvements — plus the standing board
snapshot. VERIFIED fresh this pass: battery 5/5 (three times: mid-sweep,
post-format, post-commit), annotate CLEAN at 205 struck blocks, root
suite 10/10, provider suite ok, `nix flake check --all-systems
--no-build` all passed, tripwire PASS, dprint clean, nolint-audit 17/17.
NOT verified this session: golangci-lint over the tree (no Go files
touched — assumed steady), `buildflow --build-mode dev` as ONE loop (I
substituted individual commands), the nix package build, and anything on
GitHub (branch ahead 6, unpushed — per repo rule).

## a) FULLY DONE

1. The whole audit train (see the 16-02 report for the full ledger):
   200+ inline strikes, 4 files archived, 42 harvested rows, board
   repair + first real `purge --apply` (7 rows), living-doc drift fixed
   across all seven docs, battery+suites+flake+tripwire+dprint green,
   committed (`aac5c7c` + daemon-wrapped slices; tree clean).
2. The flake.lock drift caught and fixed as its own train (`2aa134b`)
   BEFORE any doc work leaned on the broken devShell — the tripwire
   did its job and the recovery followed the documented runbook.
3. Both pre-flight refusals that caught real problems were honored, not
   fought: the pingen-spike WOULD-DRIFT became a proper harvested row;
   the io-surface duplicate forced the ROADMAP wording to defer to the
   TODO §8 authority instead of forking the claim.

## b) PARTIALLY DONE

1. **AGENTS.md memory maintenance**: the session's three new paid-for
   lessons (printf-mangled candidates; the `--` blob-substring refusal
   class; fragile-anchor re-flip class) live ONLY in the 16-02 report
   §d/§e — AGENTS.md sits at 219/220 of its line budget, so nothing was
   added. The regrowth-alert row (§6) is the mechanism; the next distill
   pass should decide what graduates.
2. **The skill↔repo archive-canon divergence** was documented (16-02 §g
   manifest) but not reconciled: the docs-health skill's `check-rows
   --strict`/`bare-rows` archive bar conflicts with this repo's
   Live-remainder banner ritual (10 pre-existing archived files carry
   zero strikes). I followed the repo canon; the skill (crush-config)
   was not updated with the lesson.
3. **fmt-stability of my own strikes**: I re-gated after `dprint fmt`
   (annotate + battery + check-rows all re-ran) — but I did not diff
   the formatter's reflow of the struck rows cell-by-cell; the gates
   passing is the evidence, not a read of the diff itself.

## c) NOT STARTED (this session deliberately did not touch)

1. golangci-lint + erraudit type-aware runs over the final tree (no Go
   changes; both ran green earlier today per the 15-52 report).
2. `buildflow --build-mode dev` as the canonical one-loop quality gate.
3. The push (branch is ahead 6: `2aa134b` restore, 4 daemon-wrapped
   slices, `aac5c7c` close — owner pushes own trains).
4. Any sibling-repo leg (SystemNix window, pbx bump, erraudit
   `f5a40b3a` push, BuildFlow train) — all live board rows, all
   owner-gated.

## d) TOTALLY FUCKED UP (mine, all caught, none landed as damage)

1. **I let the daemon wrap the big train.** After committing the
   flake.lock restore immediately, I batched ~25 file edits (strikes,
   harvest, board repair) across two hours before any commit of my own
   — the daemon fossilized the intermediate states into FOUR heuristic
   commits (`feef865..d11fd3e`). The exact lesson the repo's own reports
   keep re-learning ("commit each verified step") and I violated it in
   the same session I annotated seven other sessions' versions of it.
2. **The `| tail` exit-code mask bit me once** mid-annotation (a §c
   strike failed invisibly behind the pipe; only the "exit status 1"
   tail line betrayed it). Re-ran unmasked. This is the THIRD session in
   the corpus to pay for the same shape.
3. **Two pre-flight refusals were my own printf mangling**, not gate
   findings — the candidate never reached the gate ("Present: --" was
   the mangled line). Files + `%s` form fixed it; ~10 minutes burned
   proving the gate right the wrong way.
4. **One multiedit failed on a stale-memory old_string** (FEATURES
   parity row) — I quoted the row from my early read instead of the
   current file; re-read and fixed. Cheap, but it is the exact
   read-before-edit rule the corpus keeps paying for.
5. **The purge verdict-tail loss**: the two rows I rebuilt as proper
   strikes carried their `done at` evidence in the Evidence cell — the
   purge collector cuts at the table pipe, so CHANGELOG's purge bullets
   for the erraudit-repin and Cut-v0.2.0 rows landed WITHOUT their hash
   tails. Evidence still exists (git history, v0.2.0 section), but the
   purge entry is weaker than the ritual intends. Known tool shape; my
   rebuild should have put the verdict where the collector keeps it.

## e) WHAT WE SHOULD IMPROVE

1. **Commit cadence under the daemon is THE recurring failure mode** —
   this corpus now contains eight sessions that lost history shape to
   heuristic wrappers. A `docs-gates`-adjacent guard (a pre-write hook
   reminding "N files dirty > 10 min") would pay for itself.
2. **The on-disk refusal's `--` substring class**: any candidate naming
   a double-dash flag can false-collide with the corpus blob. The TODO
   §5 duplicates-implicit row treats a sibling; a word-boundary matcher
   fixes the family.
3. **Fragile generic anchors flip on every batch** (the fail-fast item
   cost three pre-flight rounds across two batches) — the margins
   report exists precisely for this; a pre-flight hint that names
   near-bar tokens the batch would push over would have saved the
   round-trips.
4. **The purge collector should keep verdict tails** past the last pipe
   (or the strike tool should place evidence where the collector
   preserves it) — small tool fix, one test.
5. **`check-rows --strict` + `bare-rows` need a historical-table
   exemption** (like the ledger marker, but for point-in-time
   verification tables) — then the skill's archive bar and the repo's
   banner canon stop diverging.

## f) Up to 50 things we should get done next

The board IS the routed backlog (TODO_LIST §1–§8, 40+ open rows); the
top of it, as of this session's close:

| #      | Item                                                                                                                                                                                                                            | Routes to             |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| ~~1~~  | ~~Owner: push the 6-ahead docs-gates train (restore + audit + close)~~ done: the train reached origin/main (fb35564, that day's docs commit, is an ancestor of origin/main, checked 2026-12-12)                                 | this repo, one push   |
| ~~2~~  | ~~Owner: v0.3.1 cut ruling (land-parity fix rides it; cmdguard pin follows)~~ done: tag `v0.3.1` was cut 2026-11-14 and cmdguard's pin has since moved on (v0.6.0)                                                              | TODO_LIST 4b          |
| ~~3~~  | ~~Owner: cross-repo pushes (erraudit f5a40b3a, BuildFlow train)~~ done: erraudit f5a40b3a sits on erraudit's origin master and the BuildFlow fix train was pushed (1d474a028), checked 2026-12-12                               | TODO_LIST 4b          |
| ~~4~~  | ~~Watch first CI run of test (race) on 9005c5d-class pushes~~ done: CI runs the test (race) step green on later pushes (the go job passed on 8357a8f, run 49023228194)                                                          | TODO_LIST 6           |
| ~~5~~  | ~~SystemNix float/deploy/switch window~~ routed to TODO_LIST.md section 3, the "Float SystemNix to the hardened flake" row (the deploy and switch rows sit beside it)                                                           | TODO_LIST 3           |
| ~~6~~  | ~~pbx-artmann pin bump off v0.1.0~~ done: pbx-artmann bumped to v0.5.0 on 2026-11-23 (their commit 8f7ac739, on their origin master)                                                                                            | TODO_LIST 3           |
| ~~7~~  | ~~Purge verdict-tail tool fix (§e.4)~~ done: the purge collector keeps the verdict tail after the strike pair and safe-strike's --purge mode strikes and purges in one pass (the 2026-12-12 purge bullets carry their verdicts) | TODO_LIST 5 candidate |
| ~~8~~  | ~~Refusal `--` matcher + near-bar push hints (§e.2-3)~~ routed to TODO_LIST.md section 15, the "Pre-flight on-disk refusal" row                                                                                                 | TODO_LIST 5           |
| ~~9~~  | ~~Carrier tests + FATAL UX trio + refusal UX~~ done: tag `v0.3.1` carries it (the carrier tests, the FATAL UX trio and the refusal UX)                                                                                          | TODO_LIST 5           |
| ~~10~~ | ~~Land-parity parity golden + --clear-stamp + provider hints~~ done at `d2ced1f`: the land-parity goldens; --clear-stamp landed at a8c2cff and the pinned provider hint at 88b04d1, all inside tag `v0.3.1`                     | TODO_LIST 5           |
| ~~11~~ | ~~Consumer-facing "adopting docs-gates" README section~~ done: tag `v0.3.1` carries it (the README adopting section)                                                                                                            | TODO_LIST 5           |
| ~~12~~ | ~~Investigate the io-surface regression (+962%); the adoption ruling rides TODO_LIST 4~~ routed to TODO_LIST.md section 6, the "Investigate the io-surface regression" row                                                      | TODO_LIST 6           |
| ~~13~~ | ~~Arm local pre-commit hooks (still unexercised)~~ done: hooks armed and the docs-battery pre-commit leg ran end to end (CHANGELOG v0.6.0 purge bullet, tag `v0.6.0`)                                                           | TODO_LIST 6           |
| ~~14~~ | ~~Tripwire generalization to master-tracking inputs~~ done at `1ab5d32`: the tripwire pins every master-tracking input (erraudit, go-filewatcher, go-nix-helpers, gogenfilter)                                                  | TODO_LIST 6           |
| ~~15~~ | ~~skill↔repo archive-canon reconciliation (crush-config lesson)~~ decided: accepted, freshness owns that jurisdiction (AGENTS.md, the rows note)                                                                                | §e.5 above            |
| ~~16~~ | ~~AGENTS distill decision for this session's three lessons~~ done at `39bed4d`: the AGENTS.md distill to the 220-line budget settled where the three lessons live                                                               | TODO_LIST 6           |

## g) Questions I can NOT figure out myself

1. **Push the train now?** Branch is ahead 6 (erraudit lock restore +
   the whole docs-health audit + close). "PUSH YOUR OWN TRAINS" makes
   the push mine to execute — but the same tree gates CI's first
   race-step run and the 15-52 session held ITS cross-repo pushes for
   you, so: push docs-gates now, or bundle with the erraudit/BuildFlow
   push window (§4b row)?
2. **Archive canon: which bar is law?** The docs-health skill demands
   `check-rows --strict` + `bare-rows` clean before archiving (every
   row struck or exempted); this repo's established ritual archives
   behind Live-remainder banners with open rows bare (all 10 pre-
   existing archived files, gate+CI green). I followed the repo. Do you
   want the skill's stricter bar adopted here (a one-time corpus pass
   over archived/), the skill updated to the banner canon, or the
   divergence left documented?
3. **AGENTS.md at 219/220 lines:** this session's three new lessons
   (printf candidates, `--` refusal class, fragile-anchor flips) are
   report-only right now. Graduate any of them into AGENTS by trading
   existing prose, keep them report-only, or let the regrowth-alert row
   (§6) collect them at the next distill?
