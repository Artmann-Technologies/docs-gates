# Status 2026-12-12 20:02: five BuildFlow failures repaired, erraudit override root cause, capture guard

## Scope

Third report of the issues #13/#14 session line (first:
`2026-12-11_15-37_issues-13-14-routed-arrow-check-and-annotate-verbosity-status.md`,
second:
`2026-12-11_22-44_issues-13-14-closed-loose-routes-landed-ci-race-fix-status.md`).
This one covers the BuildFlow repair session: from the pasted run with five
failed steps (`paste_1.txt`) to the tree at 20:02 on 2026-12-12, pinned at
`git rev-parse --short HEAD` = `8357a8f`. It was named for the 20:02
`date` run the status request triggered and finished at 22:30, after the
host rebooted a second time. Only what this session did and noticed is
reported.

**Verified here** (command, exit status, time):

- `go build ./...` rc=0 (22:18); `go test -count=1 ./...` rc=0,
  `go test -count=1 -race ./...` rc=0, the provider module's
  `go test -count=1 -race ./...` rc=0 (20:03, after the file splits).
- golangci-lint 2.16.0 from the locked nixpkgs: `run ./...` 0 issues,
  `fmt --diff` rc=0 (20:03); the provider module 0 issues (18:12).
- `erraudit lint ./... --type-aware` rc=0; `erraudit nolint-audit .` 17
  directives, 17 needed, 0 stale (20:03). `scripts/stack-drift-check.sh`
  OK (20:03).
- `nix flake check --all-systems --no-build` rc=0, "all checks passed!"
  (20:06). `nix build --no-link --keep-going -L` over the ten named
  `checks.x86_64-linux.*` attributes plus the package: rc=0 (20:06, tree
  `8357a8f`). `nix log .#checks.x86_64-linux.package` shows the checkPhase
  `go test ./...` passing for all seventeen packages inside the sandbox
  (22:10).
- `buildflow -s <step>` for each pasted failure, one at a time (18:52 to
  18:54): `ruff-check-fix --fix` rc=0, `lychee` rc=0, `nix-build` rc=0
  (65 s, "1 package(s), 10 check(s) on x86_64-linux"), `vulnix` rc=0,
  `test-race` rc=0. `lychee` again at 19:06 after the README link fix and
  the devShell change: rc=0, no finding. `vulnix` again at 19:07 with a
  `result` link present: rc=0, "passed with warnings (17 findings)".
- `buildflow --fix --build-mode dev` (19:14): every step passed; the exit
  code 69 came from the findings gate alone (section b).
- `bash scripts/check-erraudit-rev.sh`: four PASS, rc=0 (05:10).
- `go run ./cmd/docs-gates run .` with the HEAD binary (19:17): freshness
  FRESH, audit-all FRESH (39 reports, 0 unharvested), annotate CLEAN,
  routing 0 unrouted, cadence FAIL.
- `pre-commit run docs-battery --all-files` inside the devShell (18:45):
  the leg runs; rc=1 from cadence only.
- The harvest of this report's section f: `freshness . --pre-flight` SAFE
  (21 candidate lines), `--land-parity` OK, 21 lines landed verbatim
  (22:19).

**NOT verified here:**

- CI: `main` is 19 daemon commits ahead of `origin/main` (`08c5476`);
  nothing of this session is pushed, so no CI run has seen it.
- A full-mode buildflow run, and any buildflow run after the file splits
  (the dev-mode run predates them). Both are section f items.
- Every evidence log of this session. The host rebooted twice (around
  06:52 and around 22:03) and `/tmp` is tmpfs: the logs behind the "rc=0"
  lines above were written under `/tmp/dg-bf` and are gone. They are
  session records, not re-readable files. New scratch lives under
  `~/.cache/dg-scratch-2026-12-12`.
- Why nix-go-pin-check reports `go_1_26` (the mechanism is inferred from
  the comment at `flake.nix:70`), and the number of the BuildFlow issue
  that tracks the repair phase's lockfile rewrite.

## a) Fully done

- **The five pasted failures are repaired.** `lychee`, `nix-build` and
  `vulnix` failed on one root cause: two root-level
  `inputs.erraudit.inputs.<dep>.url` overrides in `flake.nix` (added
  2026-11-21) held two of erraudit's Go dependencies at revs that differ
  from erraudit's own lock. erraudit bakes every dependency into its
  go-modules fixed-output derivation, so the derivation hashed
  `sha256-+kucVhyG…` against the pinned `sha256-xOh5adav…`. The overrides
  are gone, `nix flake update erraudit` re-locked `go-composable-business-types`
  (2169c6a2 to b06b8f56) and `go-ndjson` (2a150dbb to 96d0f337), and
  `flake.nix` and AGENTS.md now say why those inputs are never overridden
  here (`2472980`, `2bbc7b6`).
- **Three red checks that the `nix-build` deadline had hidden are green.**
  `erraudit-rev` and `pre-commit-check`: the four tripwire pins follow the
  lock again (`2472980`). `golangci-drift`: CI's action follows the nixpkgs
  pin again (v2.16.0) and the dead `isStruckItem` is deleted (`2472980`).
- **`ruff-check-fix`**: both Python scripts are executable again and
  `scripts/replay-verify.py` declares the ignored exit status of its `git`
  call (`2472980`).
- **`test-race`**: the docspurge tests are serialized (12-11), and the
  static guard now forbids the whole class: `TestNoParallelTestReachesCaptureOutput`
  in `internal/gatecli` builds a name-based call graph of the root module
  and fails any test that calls `t.Parallel()` on a path to
  `gatecli.CaptureOutput`. Eighteen synthetic cases pin it; its first run
  over the repo found a fifth racy test, in
  `internal/docsannotate/config_test.go`, now serialized (`b18d599`).
- **The nix package check runs the whole suite.** `buildGoModule`'s default
  checkPhase tested `cmd/docs-gates` alone; the package pins its own
  `checkPhase` and all seventeen packages now run in the sandbox
  (`2ebd2fe`, `f1c4431`).
- **The devShell is back and carries the link checker.** golangci-lint
  2.16.0, erraudit `3daae9f`, go 1.27.4 and, new, lychee 0.24.2, so the
  `lychee` step stops falling back to an unpinned `nix run` (`1f13cf6`).
- **A dead README link is fixed**: `Artmann-Technologies/cmdguard` was a
  404; the repo lives at `LarsArtmann/cmdguard` (`36693bb`, checked with
  `gh api`).
- **Nine files over the 350-line bar are split along function boundaries**
  (`daaff76`, `8357a8f`): my two guard files and seven older ones
  (`route.go`, `battery.go`, `corpus.go`, `battery_test.go`,
  `parity_test.go`, `route_run_test.go`, `route_test.go`). Build, vet,
  tests, race, lint and formatting are green after the split (20:03).
- **Docs closed part of the loop**: CHANGELOG `[Unreleased]` carries seven
  entries for this session, landed byte-exact from a SAFE pre-flight
  (`4a083c7`); `docs/agent-notes.md` says a vendorHash mismatch is not
  always upstream (`bc3faf8`); AGENTS.md carries the two new paid-for
  facts (`2bbc7b6`, `f1c4431`).
- **Section 14 of TODO_LIST and one ROADMAP idea are harvested from this
  report** (16 rows and one bullet; ledger below the next-task list).

## b) Partially done

- **`buildflow` exits 69 on the findings gate, not on a step.** After the
  dev-mode run (19:14) 14 error findings remained. Six of them are gone
  with the file splits (nine file-size errors, two of them mine, became
  zero; no buildflow run has confirmed that yet). Still open:
  - docs-gates provider, cadence (true: 16 live reports against 15, oldest
    30 days against 21). Blocker: the cadence ritual is owner-gated
    (question 2). Effort M.
  - docs-gates provider, freshness and audit-all (false): the provider
    execs the installed `docs-gates` `36c8a7c`, which predates the #14
    route check. The HEAD binary says FRESH for both. Blocker: the host
    pin (section f item 3). Effort S.
  - go-structure-linter: AGENTS.md is 264 lines against a 220-line bar. It
    was 237 before this session and I added 27 lines. Distilling it is the
    next step of this session (section f item 4). Effort M.
  - library-policy: crypto/md5 in `internal/docsstub`, a documented
    deliberate non-fix (`docs/agent-notes.md:326`). Needs a baseline
    decision (section f item 15). Effort S.
- **The devShell row of TODO_LIST section 13 is done but not struck**: its
  work is verified above. The strike needs a clean tree and the purge
  ritual (section f item 1). Effort S.
- **The full-mode buildflow run is not done** (section f item 2). Effort S.

## c) Not started

- Everything in TODO_LIST sections 13 and 14 that this report did not
  touch: the cadence ritual, the config line:column decoration, the bare
  audit-all verb decision, the item writer's exact arrow, the archive
  verb's warning, the two foreign fuel rows, the replay speed guard.
- The foreign-repo items this session surfaced (BuildFlow and erraudit
  rows of section 14).

## d) TOTALLY FUCKED UP (caught, recorded)

- **Every evidence log was lost twice.** I kept the session's scratch
  under `/tmp`, which is tmpfs here; the host rebooted around 06:52 and
  again around 22:03 and wiped it both times. The "rc=0" lines in the
  scope are session records now. Not data the repo needed, but a report
  that cannot point at its own logs is weaker for it.
- **My first file split broke the build for about three minutes**: the
  cut dropped the closing brace of `anyDistinctive`
  (`internal/docsfreshness/corpus_quorum.go`). Caught by `go build`,
  restored before the daemon committed (`daaff76` holds the fixed file).
- **I introduced two of the nine file-size errors myself**: the guard was
  written as two files of 475 and 463 lines. Split into six files, all
  under 292 lines.
- **I deepened an already red finding**: AGENTS.md was 237 lines against
  the 220-line bar before this session; my two memory bullets made it
  264. The facts were worth recording, the length was not.
- **The first diagnosis of the vendorHash mismatch was wrong.** "A stale
  upstream hash" sat in `docs/agent-notes.md` and in the previous report
  while the cause was this repo's own input overrides. A green build on a
  host that already held the expected store path had "confirmed" it.
  Corrected in `docs/agent-notes.md` and AGENTS.md.
- **One tripwire pin was typed wrong** (`…6c5b5b` for `…6c8b5b`); the
  tripwire refused it and I re-pinned from the lock.
- **The previous turn ended without the pointer it owed**: the 12-11
  22-44 report and its three questions were never shown to the owner.
  They are restated in section g.
- **A stale installed binary judges this repo in every buildflow run.**
  `docs-gates` on PATH is `36c8a7c`; the repo is its own newest rules. The
  provider therefore reports freshness and audit-all red until the host
  pin moves or a `result` link puts HEAD's binary first on PATH.
- **`vulnix` guards nothing by default here.** The step scans `./result`
  only; the repo builds with `--no-link`. With a link it reports 17
  advisories in build-tool derivations (binutils, bison, gcc) that only a
  channel bump clears.
- **The daemon lumps unrelated fixes into heuristic commits** (`2472980`
  holds five separate fixes, `daaff76` thirteen files). Nothing is pushed
  yet, so the history can still be rewritten if the owner wants it.
- **The host is unreliable under foreign load.** Load average 145 on 32
  cores during the night, then two reboots. The pasted `nix-build` and
  `vulnix` timeouts were that load, not the tree: the same steps take 65 s
  and 6 s on the idle host.

## e) WHAT WE SHOULD IMPROVE

- **Keep session scratch off tmpfs.** Evidence logs belong under
  `~/.cache` on this host; `/tmp` does not survive a reboot.
- **Read the check log, not the exit code.** The package check printed
  one `ok` line and was documented as the whole test gate. A green rc
  over a single line is not a suite. The AGENTS.md bullet now says so.
- **Split large writes and large files up front.** One `write` for a
  460-line test file ran out of output budget once and tripped the
  file-size gate the second time.
- **Prove a fixed-output hash mismatch against the dependent's own lock
  before blaming upstream.** `nix flake lock` reuses stale nodes;
  `nix flake update <input>` re-resolves the subtree.
- **Let the docs-gates provider judge with the repo's own binary**, or
  release often enough that the installed pin is never older than the
  corpus it judges. Today the gap is 110 commits.
- **A documented non-fix should leave the findings gate.** The md5 error
  is reviewed and recorded, yet it fails every run. A baseline entry is
  the honest shape, if the owner wants one.
- **Harvest wording is a token-budget exercise.** "four", "names",
  "nixpkgs" and "loop" each flipped one historical item in a pre-flight
  this session; rewording the candidate, never the old item, fixed it.
  The pre-flight caught all three cases.
- **Commit granularity.** One fix per commit would let CI and `git bisect`
  speak; the daemon's heuristic commits cannot.

## f) Up to 50 things we should get done next

1. ~~Strike the section 13 devShell row with evidence (`2472980`) and purge it into CHANGELOG: its work is verified in this report~~ done at `8d27f11` — the row is struck and purged into CHANGELOG **→ routed to TODO_LIST.md section 13, the "Repair the nix devShell (go-modules" row**
2. ~~Finish the buildflow proof: one full-mode run on the repaired tree with a `result` link built from HEAD, so the docs-gates provider judges with HEAD's rules and vulnix scans the real closure~~ done at `e364c20` — full mode ran on that tree with a `result` link built from HEAD: no failed step, two recorded error findings left (the addendum has the numbers) **→ routed to TODO_LIST.md section 14, the "Finish the buildflow proof" row**
3. Cut the next docs-gates release and bump the host pin: the installed binary is `36c8a7c`, so the buildflow docs-gates provider judges HEAD's corpus with the pre-#14 rules **→ routed to TODO_LIST.md section 14, the "Cut the next docs-gates release" row**
4. ~~Distill AGENTS.md back under the 220-line bar (264 lines today)~~ done at `e364c20` — AGENTS.md is 216 lines; eleven entries moved verbatim to `docs/agent-notes.md` **→ routed to TODO_LIST.md section 14, the "Distill AGENTS.md back under" row**
5. ~~Run the cadence ritual for the 11-12 and 11-14 reports (209 open §f items, 16 live reports against 15, oldest 30 days against 21)~~ done: the 2026-12-12/13 cadence ritual gave 275 next-step entries across thirteen reports a verified verdict, archived twelve reports and left five live; the battery is 10/10 (the addendum has the ledger) **→ routed to TODO_LIST.md section 13, the "Run the cadence ritual for the 11-12 and 11-14 reports" row**
6. ~~Push the train and read the CI runs: 19 daemon commits sit on `main` ahead of `origin/main`** → routed to TODO_LIST.md section 13, the "Push the train and read the CI runs" row~~ done: `origin/main` moved to `8357a8f` by a push I did not make (21:36); its CI run 49023228194 reads `go` and `provider` green and `dogfood` red on cadence only, which the ritual paid; the later commits are a new, unpushed train
7. Add a flake check that refuses erraudit input overrides at the root of `flake.nix` **→ routed to TODO_LIST.md section 14, the "Add a flake check that fails while" row**
8. Give the erraudit-rev tripwire a write mode that re-pins every rev from `flake.lock` **→ routed to TODO_LIST.md section 14, the "a write mode that re-pins every rev" row**
9. Silence the 46 `undefined: finding` lines the `erraudit-lint` check prints while loading `pkg/provider` **→ routed to TODO_LIST.md section 14, the "Silence the 46" row**
10. (repo: erraudit) Bump the eight lock pins from 2026-09-22 to 2026-10-19 before they cross the 90-day staleness line **→ routed to TODO_LIST.md section 14, the "Bump the eight lock pins from" row**
11. (repo: BuildFlow) Make the repair phase behind `--fix` update only the input it repaired **→ routed to TODO_LIST.md section 14, the "Make the repair phase behind" row**
12. (repo: BuildFlow) When a step dies at its deadline, print the checks that already failed before it **→ routed to TODO_LIST.md section 14, the "When a step dies at its deadline" row**
13. (repo: BuildFlow) Make nix-go-pin-check read the pinned attribute instead of the first `go_1_2x` token it meets **→ routed to TODO_LIST.md section 14, the "nix-go-pin-check reports" row**
14. Decide the `nix-build` deadline: ten minutes fired at host load 145 while the same build takes about a minute on an idle host **→ routed to TODO_LIST.md section 14, the "which fired at host load 145" row**
15. Decide whether the standing md5 library-policy error becomes a buildflow baseline entry **→ routed to TODO_LIST.md section 14, the "Decide whether the standing library-policy error" row**
16. Make the Python tooling honest: the mypy warning in `scripts/citation-sweep.py`, a `ruff.toml` that mirrors the buildflow rules, and a skip for `pytest-test` **→ routed to TODO_LIST.md section 14, the "Make the Python tooling honest" row**
17. Mark or delete the Go block that md-go-validator rejects in the 2026-11-23 BuildFlow draft **→ routed to TODO_LIST.md section 14, the "Mark the Go block at" row**
18. Clear the flake nits: two statix warnings and the missing `maintainers` attribute **→ routed to TODO_LIST.md section 14, the "Clear the flake nits" row**
19. Read the 14 govulncheck warnings, GO-2026-7038 first **→ routed to TODO_LIST.md section 14, the "Read the govulncheck warnings" row**
20. Make the vulnix step scan a built flake output instead of a `./result` link **→ routed to ROADMAP.md ideas section, the "Make the vulnix step scan a built flake output" row**
21. Decide the loose versus strict reading of issue #14 Ask A; strict means reverting the loose part of the route check to the `d359844` semantic <!-- fresh:skip: owner-gated decision, asked as question 1 in section g -->
22. Decorate a wrong-typed config value with line:column as well **→ routed to TODO_LIST.md section 13, the "Decorate a wrong-typed config value" row**
23. Decide whether the bare audit-all verb honors the config ratchet **→ routed to TODO_LIST.md section 13, the "Decide whether the bare" row**
24. Let the item writer render an exact arrow, and add the route grammar to its docs **→ routed to TODO_LIST.md section 13, the "render the" row**
25. Make the archive verb warn on bullet next steps outside a f) heading **→ routed to TODO_LIST.md section 13, the "Make the archive verb warn or refuse" row**
26. File the two remaining foreign-repo fuel rows upstream, or park them **→ routed to TODO_LIST.md section 13, the "File the two remaining foreign-repo fuel rows" row**
27. Settle the replay speed guard for loaded CI runners **→ routed to TODO_LIST.md section 13, the "a wider race margin or an isolated run" row**
28. A freshness summary line per replay **→ routed to ROADMAP.md ideas section, the "A freshness summary line per replay" row**
29. Count the loose routes verified by words per replay **→ routed to ROADMAP.md ideas section, the "Report how many loose routes were verified" row**

Twenty-nine items, not fifty: the list was not padded. Items 21 to 29 are
carried over from the 12-11 22-44 report and were not re-verified here.

## Harvest ledger (this report's section f)

- §f.1: `existing row`, TODO_LIST.md section 13 (the row the item asks to
  strike); premise re-checked 2026-12-12.
- §f.2, §f.3, §f.4, §f.7 to §f.10, §f.16 to §f.19: `new row`, TODO_LIST.md
  section 14; premise re-checked 2026-12-12 against the commands and logs
  named in the scope.
- §f.11 to §f.13: `new row`, TODO_LIST.md section 14, each tagged with its
  owning repo; premise re-checked 2026-12-12 (§f.13 by inference only).
- §f.14, §f.15: `new row`, TODO_LIST.md section 14, as decisions; premise
  re-checked 2026-12-12.
- §f.20: `new row`, ROADMAP.md ideas section (foreign-repo fuel); premise
  re-checked 2026-12-12.
- §f.5, §f.6, §f.22 to §f.29: `existing row`, kept as harvested from the
  12-11 15-37 report.
- §f.21: `declined` as a task, it is a question (section g, question 1).

## g) Questions I cannot answer myself

1. **Loose or strict?** Ask A of #14 reads strict (a quoted title is
   required; anything else is judged on the item's own words). Strict
   flagged 41 true routes on crm; loose flags 7 arrows that name no
   findable row and keeps the coincidence fix. Loose is what is shipped
   and what issue #14 was closed on. Keep it, or revert to strict?
2. **Who runs the cadence ritual?** It is the last red gate and the one
   error finding the buildflow docs-gates provider would still report with
   HEAD's binary: 209 open §f items in the 11-12 and 11-14 reports, 16
   live reports against a limit of 15. It is annotation work over reports
   I did not write; I can do it in a session if you say so.
3. **Release and push.** `main` carries 19 heuristic daemon commits
   (`2472980` to `8357a8f`) and nothing is pushed; I never push on my own.
   Do you want them pushed as they are, split per fix first (still
   possible, `origin/main` has not seen them), and should v0.7.0 be cut so
   the host's `docs-gates` pin (`36c8a7c`) and CI move together?

## Addendum 2026-12-13 00:55 — the cadence ritual, the CI read, and what the sweep got wrong

Written after the body above; nothing above was rewritten. Section f
items 1, 2, 4, 5 and 6 carry their verdicts inline. Question 2 of
section g is answered by doing; question 3 is half answered: the train
to `8357a8f` was pushed, by someone else.

**CI, read for the first time.** `origin/main` sits at `8357a8f` since a
push from this clone at 21:36 that I did not make. Its run 49023228194:
the `go` and `provider` jobs pass, so the golangci 2.16.0 bump, the
stack-drift check and the race suite hold on a real runner. The
`dogfood` job failed on one gate, cadence, the ritual recorded below.

**Two full-mode buildflow loops with a `result` link built from HEAD**
(so the docs-gates provider judges with HEAD's rules and `vulnix` scans
the real closure):

- 22:33, tree `e364c20`: no failed step, exit 69 on exactly two error
  findings, docs-gates cadence and the library-policy md5 error.
- 00:49, tree `1454c88`: no failed step, 105 steps succeeded and 0
  failed, the `docs-gates` step passes, exit 69 on exactly one error
  finding, the library-policy md5 error in `internal/docsstub` (the
  documented deliberate non-fix, left as it is). `vulnix` reports 17
  advisories in build-tool derivations (binutils, bison, gcc), all
  warnings; `lychee`, `test-race`, `nix-build` (29.9 s, the package's
  own checkPhase runs `go test ./...`) and `go-structure-linter` pass.
  The link was trashed after each loop.

**The cadence ritual** (TODO_LIST section 13, the row the 12-11 15-37
report asked for; now purged into CHANGELOG):

- 275 next-step entries across thirteen reports carry a verdict: the
  271 open entries of the ten 2026-11-12 to 11-23 reports, and four rows
  in three archived 2026-11-04/06 reports that pre-flights flagged.
  Every verdict names something checkable: a commit that resolves, a
  tag that exists, a living-doc row whose title the gates resolve, or
  the report that records the decision.
- How the evidence was gathered: six read-only triage passes by
  subagents against the living docs, the git history, the sibling
  checkouts and gh; a script re-verified every hash, tag and quoted row;
  I read every verdict and spot-checked the claims against the code and
  the sibling repos. Twelve verdicts are mine rather than the triage's:
  the four items that were the ritual itself, three the triage left open
  that I closed against the code (the JSON pointer refusal, the dogfood
  job's `go-version-file`, the modernize audit), one where a subagent
  credited a later commit with an older item's work, three trivial
  fixes I made on the spot, and one follow-on routed to its ruling row.
- What had no verdict and no row was pulled, not dropped: 21 rows in
  TODO_LIST section 15 (3 of them owner decisions, SURFACED) and 25
  ROADMAP bullets (4 gate candidates, 4 fuel ideas, 17 foreign-repo
  legs). Three pre-flights refused first, each on two historical items;
  the fix was a reworded candidate or a struck row that was verifiably
  done, never an edited old item.
- Eight TODO rows whose work had already shipped were purged in the
  ritual: the adopting README section, the FATAL UX trio, the freshness
  refusal UX, the erraudit push, the tripwire generalization, the
  pbx-artmann pin, the cmdguard v4-to-v5 question (moot, cmdguard ships
  v5), and the ritual's own row.
- Twelve reports moved to `docs/status/archived/` with the archive verb
  (git records renames R096 to R099, the banner sits on each). The live
  corpus is five reports; cadence reports ARCHIVE-HEALTHY (5 of 15, the
  oldest 18 days of 21).
- Fixed on sight: the README harness row no longer hard-codes a case
  count; the v0.2.0 bullet no longer lists a dropped gofmt CI step; the
  three 2026-11-14 near-miss narratives live in `docs/agent-notes.md`;
  two path citations point into the archive again.

**What the sweep got wrong.** My apply script keyed its pending edits by
line, and three triaged lists shared the item numbers 1 to n. The last
entry for a number silently replaced the first, so 15 items in two
reports wore another report's verdict for about ten minutes (two daemon
commits). A read-back pass that compares every struck block's tail with
the intended verdict found and repaired all 15 before the archive; it
is part of the sweep now, and the lesson sits in `docs/agent-notes.md`.
Separately, a purge pre-flight refused the stale-row batch and the
daemon committed the struck rows in the minutes before the purge landed
by hand; the rows were purged one commit later and never reached a hook
pass.

**State at 00:55.** The battery is 10/10; nothing is pushed by me. The
installed host binary is still `36c8a7c`, so a host run of the battery
judges this corpus with the pre-#14 rules. Questions 1 and 3 of section
g stand; one row was added for the noise the ritual exposed (audit-all
prints 17 section-f gap WARNs for archived reports on every replay).
