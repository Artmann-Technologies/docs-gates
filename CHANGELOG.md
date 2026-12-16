# CHANGELOG

All notable changes. Dates are 2026 unless stated. Version sections
match the annotated git tags; anything after the newest tag sits under
[Unreleased].

## [Unreleased]

### Added

- **a static guard against parallel capture tests**: `TestNoParallelTestReachesCaptureOutput` in `internal/gatecli` builds a name-based call graph of the root module and fails on any test that calls `t.Parallel()` on a path to `gatecli.CaptureOutput` or `CaptureOutputWithTimeout`. The race detector sees that race only while two captures overlap, so the docspurge tests lived with it for two weeks; the guard's first run over the repo turned up a fifth, in `internal/docsannotate`, now serialized.

- **the nix package build runs the whole root suite**: `buildGoModule`'s default checkPhase tests the `subPackages` only, which left `cmd/docs-gates` as the one package the flake's `package` check ever tested; the package now pins `checkPhase = go test ./...`, so all seventeen packages run in the sandbox.

### Fixed

- **a §f written as a checklist is harvested again**: `ExtractItems` opened an item only on a numbered line or a numbered table row, so a report holding unticked `- [ ]` rows extracted zero items and passed freshness as harvested; a markdown task row now opens an item, a ticked row is exempt like a strike, the checklist pattern is one definition shared with routing, and the extraction dump names how many §f lines a zero could not read. (#16)

- **`docs-gates run` prints the offending line under every annotate finding**: the battery never passed `--verbose`, so the surface a session actually opens named a rule and a line number but never the words that violated it (26 arrow-only verdicts on quotaboard cost a detour a glance would have cut). The bare `annotate` verb stays one line per finding for scripts; `--verbose` remains the opt-in there. (#13)

- **a malformed config refusal names line:column again**: the 2026-11-29 move to `encoding/json/v2` left the line:column decoration matching the v1 `json.SyntaxError`, so the FATAL line lost its `(line N, column M)` suffix. It now matches `*jsontext.SyntacticError` (`ByteOffset` is the offending byte's own index).

- **the nix devShell and every flake check build again**: two root-level `inputs.erraudit.inputs.<dep>.url` overrides in `flake.nix` (added 2026-11-21) held two of erraudit's Go dependencies at revs that differ from erraudit's own lock. erraudit bakes every dependency into its go-modules fixed-output derivation, so the mismatch hashed `sha256-+kucVhyG…` against the pinned `sha256-xOh5adav…` and took `nix develop`, the `lychee`, `vulnix` and `nix-build` steps and three flake checks down with it. The overrides are gone, `nix flake update erraudit` re-locked `go-composable-business-types` (2169c6a2 to b06b8f56) and `go-ndjson` (2a150dbb to 96d0f337), and `flake.nix` and AGENTS.md say why those inputs are never overridden here.

- **the erraudit-rev tripwire and the pre-commit check pass again**: the revs pinned in `scripts/check-erraudit-rev.sh` follow the lock again (erraudit `3daae9f3`, go-filewatcher `3c074add`, go-nix-helpers `7309f0df`, gogenfilter `052fc556`), pinned after the erraudit checks and the package build passed on that rev.

- **`golangci-drift` passes again**: CI's `golangci-lint-action` follows the nixpkgs pin (v2.15.0 to v2.16.0, moved by a lockfile rewrite); the dead `isStruckItem` that the newer linter flagged in `internal/docsfreshness/reports.go` is deleted.

- **`ruff-check-fix` passes again**: `scripts/citation-sweep.py` and `scripts/replay-verify.py` are executable again, and the `git` call in `replay-verify.py` declares its ignored exit status (`check=False`).

- **`test-race` passes again**: the docspurge tests that captured output under `t.Parallel()` are serialized (2026-12-11); the guard above covers the fifth.

- **two stale statements corrected**: the README's safe-strike harness row no longer hard-codes a case count (it said 11; the harness header outgrew it), and the v0.2.0 release bullet no longer lists a `gofmt` CI step that the same section records as dropped.

### Changed

- **a routed arrow is a checked closure, not an exemption**: an open §f item closed with `→ routed to TODO_LIST <section>, the "<row title>" row` (or the writer's bold `**→ …**` marker) used to ride the token match like any open item, arrow words included: it passed when the arrow's own vocabulary happened to be distinctive and failed when every token was generic, with the row never consulted. The freshness gate now holds the arrow to its claim: an EXACT arrow (a living doc named plus a quoted row title) passes exactly while a living-doc line carries that title (a missing title is a finding that names the row's likely new home); every other arrow is LOOSE and passes while its own words point at one living row under the harvest bar, else the item's own words must harvest. The item's words and the arrow's never share one quorum. Strikes and `<!-- fresh:skip -->` still close an item first. Finding attributions, `--explain-item`, the extraction dump, `--margins`, the pre-flight bind and the audit DRIFT hint all speak route; `docs-gates rows` shares the same arrow definition. A red audit can grow on corpora that passed on arrow vocabulary: annotate the flagged items (quote the row title, harvest them, or add the skip marker) — never pin them. (#14)

- **the cadence ritual is paid and the battery is green on all ten gates**: 275 next-step entries in thirteen reports from 2026-11-04 to 2026-11-23 carry a verdict with evidence (a commit, a tag, a living-doc row or the record of a decision), including the candidate boards three 2026-11-23 reports kept outside their `## f)` section. The entries no verdict and no row covered became twenty-one TODO_LIST rows (section 15) and twenty-five ROADMAP bullets instead of being dropped; eight TODO rows whose work had already shipped were purged (seven found by the triage, the ritual's own row last); and the twelve finished reports moved into `docs/status/archived/` with the archive verb. The live corpus went from 17 reports (limit 15; the oldest 30 days against 21) to five, and cadence reports ARCHIVE-HEALTHY.

- TODO_LIST purge (2026-11-25): Cut the release that carries the judge-integrity fixes (fail-closed freshness, the struck-row check, the purge fixes, the panic guard): CHANGELOG section, both annotated tags, proxy check — done at tag v0.6.0 + pkg/provider/v0.6.0 — pushed, both live on the module proxy

- TODO_LIST purge (2026-12-12): Repair the nix devShell (go-modules `vendorHash` mismatch at rev `3daae9f`), then run `nix flake check --all-systems --no-build`, `buildflow --build-mode dev` and the pre-commit `docs-battery` leg — done at `2472980`
- TODO_LIST purge (2026-12-12): Finish the buildflow proof: one full-mode run on the repaired tree with a `result` link built from HEAD, so the docs-gates provider judges with HEAD's rules and vulnix scans the real closure — done at `e364c20`
- TODO_LIST purge (2026-12-12): Distill AGENTS.md back under the 220-line bar (264 lines today; buildflow's go-structure-linter counts it as an error finding): relocate the narratives to `docs/agent-notes.md`, as on 2026-11-14 — done at `e364c20`

- TODO_LIST purge (2026-12-13): Bump pbx-artmann's docs-gates pin off v0.1.0 to the current release (v0.3.0 today; v0.3.1 pending the release ruling in 4b) + their battery re-run — done: pbx-artmann bumped to v0.5.0 on 2026-11-23 (their commit 8f7ac739, on their origin master; the flake input now follows main and audit_max is back at 0)
- TODO_LIST purge (2026-12-13): cmdguard v4-to-v5 adjudication: the repair phase's major bump was reverted — stay on v4.x deliberately, or plan the v5 update + validation? — moot: cmdguard shipped v5 (sibling tags v5.0.0 and v5.1.0)
- TODO_LIST purge (2026-12-13): Consumer-facing "adopting docs-gates" README section: config + CI dogfood job + pre-commit leg + stamp gitignore, the cmdguard session as the worked example, plus the pinned go run @version pattern for non-fleet hosts — done at `67d7d27`: the README adopting section (battery, CI dogfood job, pre-commit leg, stamp gitignore, cmdguard as the worked example), shipped in tag `v0.3.1`
- TODO_LIST purge (2026-12-13): FATAL UX trio: config parse refusal surfaces the json.SyntaxError offset as line:column; the purge missing-anchor refusal names the nearest heading; the strike refusal prints a correct example invocation — done at `67d7d27`: the three refusal UX legs (config line:column, nearest heading, retypable example invocation), shipped in tag `v0.3.1`
- TODO_LIST purge (2026-12-13): Freshness refusal UX: the on-disk collision prints the matching DISK line beside the candidate; pre-flight refuses out-of-corpus candidate files by name — done at `67d7d27`: the on-disk collision echoes the DISK line and an out-of-corpus --replace target is named with its file, shipped in tag `v0.3.1`
- TODO_LIST purge (2026-12-13): Push erraudit f5a40b3a (the upstream vendorHash fix) + the BuildFlow fix train (flake-pin-consistency + roundtrip sandbox) — both committed locally, unpushed; consumers stay broken until they land — done: erraudit f5a40b3a sits on erraudit origin master and the BuildFlow fix train was pushed (1d474a028), checked 2026-12-12
- TODO_LIST purge (2026-12-13): Extend the erraudit-rev tripwire pattern to the other master-tracking inputs (go-filewatcher, gogenfilter, go-nix-helpers) + move them to deliberate one-at-a-time bumps — done at `1ab5d32`: the tripwire pins every master-tracking input (erraudit, go-filewatcher, go-nix-helpers, gogenfilter)

- TODO_LIST purge (2026-12-13): Run the cadence ritual for the 11-12 and 11-14 reports: annotate their 209 open §f items, pull the bullet next steps of the four reports without a `## f)` heading, then `docs-gates archive . --apply` until cadence is green — done: the 2026-12-12/13 cadence ritual gave 275 next-step entries across thirteen reports a verified verdict, pulled the uncarried ones into TODO_LIST.md section 15 and ROADMAP.md, purged seven rows whose work had shipped and archived twelve reports; the battery is 10/10

## [v0.6.0] - 2026-11-25

### Added

- **`archive` verb (the fourteenth)**: the cadence ritual's mechanical core as one gated command — fully-resolved reports (zero open §f items, the dump-items extraction) get the Live-remainder banner prepended and are `git mv`'d into the archived subdir. Dry-run by default; `--apply` writes; open reports print as SKIP and never move; a second banner is a FATAL refusal. The proof legs (freshness `--audit-all`, routing, annotate green first) stay gates — the banner claims what the battery proves.

- **two §f-grammar WARNs on freshness/routing/audit stdout**: a report whose next steps carry no `## f)` heading (the harvest passes by omission — the blind spot is now loud) and a §f-section bullet line that reads like a next step but is not a harvestable item (only numbered lines and table rows are). WARN only; never a verdict flip.

- **the cadence gate names SHIFTED STRIKEs** instead of counting them as healthy struck rows: nine TODO rows carried a bare `~~` in the Task cell while the actual task text sat unwrapped in the Status column, and one row's wrap swallowed the leading pipe (invisible to the struck count entirely). The gate now faults on four shapes — empty Task wrap, wrap in a non-Task cell, cell count against the governing header, wrap before the pipe — naming file and line; a canonical `~~task~~` strike stays silent. Ten real rows on this repo's board were riding the purge threshold as healthy debt.

- **the purge collector parses cells, not markers**: a strike whose wrap swallowed the leading pipe no longer drafts a CHANGELOG bullet made of the whole pipe-laden row — the task text comes from its cell, and a one-cell strike whose verdict lives in the status cell (`~~task~~ | ✅ DONE date | …`) now carries that verdict into the bullet. The two-write window flipped its order: the CHANGELOG is written FIRST and the TODO file SECOND, so a crash between the writes can only leave the board purged with the verdicts already preserved — never deleted rows with the evidence lost (a crash in the old order lost exactly that).

- **the battery survives a panicking gate**: a gate that panics used to kill the whole battery process (goroutine panic, exit 2, no matrix at all). The panic is now recovered per gate and renders as a FAIL row — the matrix prints `FAIL  <gate> (in …, panic)`, the stderr heartbeat names the panic value, the `--json` face carries a `panicked` field on the row (provider updated to decode and message it), and the gates behind the panic still run.

- **the unknown-config-key warning suggests the nearest real key**: a typo within two edits of exactly one known key prints `did you mean "…"?`; two keys at the same minimal distance suggest nothing (guessing between `audit_corpus` and `annotate_corpus` is how wrong keys get "fixed"). The Levenshtein helper is one shared implementation — the verb did-you-mean and the config warning ride the same distance. The strike refusal's example verdict is now retypable verbatim (`--verdict "landed in <sha>"`), where the old `"<evidence>"` placeholder invited a leading verdict word and a double-wrap refusal.

### Changed

- **the freshness judge binds on a shared line, not a shared corpus**: an open §f item now passes only when ONE living-doc line co-carries its matched tokens (two by default, one for single-token items) with at least one distinctive (document frequency below `generic_df`). Tokens scattered across separate lines — each matching somewhere, never together — were false harvests; the verdict now names the coincidence instead of passing it. The routing gate judges open-row binding with the same per-line bar, so freshness and routing cannot disagree about whether a row is represented. Corpus-wide hit counts no longer satisfy the judge; run `--dump-items` to see each item's tokens and `--pre-flight` before drafting rows.

- TODO_LIST purge (2026-11-25): File/fix the upstream BuildFlow issue for the nix-fmt/treefmt roundtrip `/nix/store` walker failure
- TODO_LIST purge (2026-11-25): Fix BuildFlow#87 upstream (constant result-cache key over an empty FileContract), then drop the `BUILDFLOW_NO_RESULT_CACHE=1` bypass from AGENTS.md's verification ritual
- TODO_LIST purge (2026-11-25): Submit `lib.maintainers.LarsArtmann` upstream to nixpkgs (absence re-verified by eval 2026-11-04), then reference it in flake meta.maintainers — owner-gated external PR
- TODO_LIST purge (2026-11-25): | Root go.mod floor unification decision (1.26 vs 1.27; provider pins 1.27, the flake builds 1.27 either way) — when decided, simplify the AGENTS toolchain paragraph to one floor sentence — recommendation now written (floor 1.27 with v0.2.0): docs/planning/2026-11-04_21-02_owner-decision-preps-D1-D2.md                                                                        | 🟡 SURFACED | P3       | S      | D2 rides the 04-50 report §g.5; the new go-floors flake check already enforces both floors stay within the pinned toolchain mechanically | — done — both modules say go 1.27
- TODO_LIST purge (2026-11-25): | Cut v0.3.1 (CHANGELOG cut + annotated tag + push) carrying the land-parity case fix, the stamp-gitignore warning, and the post-v0.3.0 flake/meta work, or accumulate to the next minor — the cmdguard CI pin bump rides whichever release lands | 🟡 SURFACED        | P2       | M      | 11-14 report §g Q2 + §f.2; the [Unreleased] section is seeded (2026-11-14 pass)                          | — done — tag v0.3.1 exists, followed by v0.4.0 and v0.5.0
- TODO_LIST purge (2026-11-25): Cross-repo push ruling: erraudit f5a40b3a + the BuildFlow fix train sit committed-but-unpushed — push now so the fleet gets the fixes?
- TODO_LIST purge (2026-11-25): | golangci posture ruling: .golangci.yml analyzes at run.go 1.27 (daemon-carried) while the root go.mod floor stays 1.26 — intended posture, or one deliberate floor-raise train (retires the go-version warning; folds D2)?                      | 🟡 SURFACED        | P3       | S      | 15-52 report §g Q3 + §f.12/13                                                                            | — obsolete — the root go.mod floor is 1.27 since the unification
- TODO_LIST purge (2026-11-25): | Pin the land-parity DRIFT/OK message shapes with a parity golden (the only unpinned output face; a wording change would sail today)                                                                                       | 🔴 `TODO`          | P3       | S      | 11-14 report §f.23; the parity goldens cover fifteen invocations, land-parity not among them | — done — land-parity.txt + land-parity-drift.txt goldens wired in parity_test
- TODO_LIST purge (2026-11-25): | Direct carrier tests: errors.AsType classification round-trips + byte-exact Error() tables for loadError/missingAnchorError/strikeInputsError (today's FATAL-contract safety is transitive)                               | 🔴 `TODO`          | P2       | M      | 12-30 report §b.1 + §f.4/5                                                                   | — done — config, docspurge and docsstrike carrier tests exist
- TODO_LIST purge (2026-11-25): | safe-strike UX: refusals echo parsed positionals (file/anchor/verdict shapes); multi-anchor batches in one invocation                                                                                                     | 🔴 `TODO`          | P3       | M      | 07-33 report §e.8 + §f.25/34                                                                 | — done — safe-strike prints its usage on refusal and has --batch
- TODO_LIST purge (2026-11-25): Provider: matrix gate name to rerun-verb mapping pinned by a table test (audit-all is special-cased; a new gate would silently mis-hint)
- TODO_LIST purge (2026-11-25): | Provider HealthCheck hint suggests a pinned @version instead of @latest (version-drift-prone install advice)                                                                                                              | 🔴 `TODO`          | P3       | S      | 11-14 report §f.26                                                                           | — done — provider.go suggests @v0.5.0
- TODO_LIST purge (2026-11-25): Write erraudit's own AGENTS note: its daemon's go.sum sweep broke the flake hash, nix-hash-fix is the remedy, and why its own vendor-drift gate missed it
- TODO_LIST purge (2026-11-25): Cut the release carrying the agents gate (v0.5.0 candidate: `internal/docsagents` + provider AGENTS.md trigger) — accumulates with the v0.3.1 ruling row in §4b; gate name, knobs, and enforce defaults documented in README

- TODO_LIST purge (2026-11-25): | Stamp ergonomics: a --clear-stamp flag (the DRIFT message says hand-delete) + a skip-if-no-git guard for the stamp-warning test                                                                                           | 🔴 `TODO`          | P3       | S      | 11-14 report §f.21 + §f.30                                                                   | — done — preflight_land.go carries --clear-stamp
- TODO_LIST purge (2026-11-25): | Provider without the binary on PATH: exercise the install-hint failure mode (untested since the provider's birth)                                                                                                         | 🔴 `TODO`          | P3       | M      | 11-14 report §f.32                                                                           | — done — TestHealthCheckReportsMissingBinary
- TODO_LIST purge (2026-11-25): | Structural-heading duplicates: pre-flight treats a second Changed heading as implicitly modeled (the deliberate-duplicates first-run refusal friction)                                                                    | 🔴 `TODO`          | P3       | S      | 12-30 report §d.3 + §f.27                                                                    | — done — the --duplicates flag in preflight_refusals.go
- TODO_LIST purge (2026-11-25): | Watch the first GitHub CI run of the test (race) step on 9005c5d — never ran on CI hardware; the 6s race-aware speed-guard budget under CI slowness is the risk point; split the job out if it doubles the go job | 🔴 `TODO`          | P2       | S      | 15-52 report §f.5/§f.19/§f.48 + §a.13                                                | — done — CI runs -race in both jobs; green since 11-23
- TODO_LIST purge (2026-11-25): | File the treefmt sandbox hooks-noise (Cowardly refusing with core.hooksPath set) in BuildFlow's tracking                                                                                                          | 🔴 `TODO`          | P3       | S      | (repo: BuildFlow) 15-52 report §f.7                                                  | — done — BuildFlow's AGENTS.md carries hooksPath and the refusal
- TODO_LIST purge (2026-11-25): | Arm the local pre-commit hooks (git config --unset core.hooksPath) + one end-to-end pre-commit run docs-battery --all-files exercise                                                                              | 🔴 `TODO`          | P3       | S      | 15-52 report §f.10; standing since the 12-30 report §f.17                            | — done — .git/hooks/pre-commit present; ran on b152739
- TODO_LIST purge (2026-11-25): | Provider CI job: add -race coverage (currently plain go test)                                                                                                                                                     | 🔴 `TODO`          | P3       | S      | 15-52 report §f.20                                                                   | — done — the provider job runs go test -race

- TODO_LIST purge (2026-11-25): | One deliberate --json timeout run: verify the watchdog line rides stderr and the stdout document stays pure post-LiveErrf                                                                                         | 🔴 `TODO`          | P3       | S      | 15-52 report §f.29                                                                   | — done — TestRunJSONTimeoutRow + TestRunGateTimeoutBoundsTheBattery
- TODO_LIST purge (2026-11-25): | Annotate: a visible marker when hash verification is skipped (synthetic git repos look real; today's skip is silent)                                                                                              | 🔴 `TODO`          | P3       | S      | 15-52 report §f.30                                                                   | — done — docsannotate prints the hash and tag skip
- TODO_LIST purge (2026-11-25): | Record the six-layer masked-latent incident (flake checks red 10 days behind a cascade) as a narrative in docs/agent-notes.md                                                                                     | 🔴 `TODO`          | P3       | S      | 15-52 report §f.31                                                                   | — done — docs/agent-notes.md carries the narrative
- TODO_LIST purge (2026-11-25): | gatecli_test.go at 339 lines — pre-split before the next test lands (ceiling 350)                                                                                                                                 | 🔴 `TODO`          | P3       | S      | 15-52 report §f.42                                                                   | — done — 168 lines today, ceiling 350
- TODO_LIST purge (2026-11-25): | Make scripts/safe-strike.sh discoverable from the docs-battery failure output (it is the tool the ritual names)                                                                                                   | 🔴 `TODO`          | P3       | S      | 15-52 report §f.43                                                                   | — done — the battery prints the hint on failure
- TODO_LIST purge (2026-11-25): | File the io-surface findings into that repo's tracking (5 pilot findings + the CLEAN-BUILD probe re-run of 2026-11-06: d1 NOT reproduced at HEAD f0e9ca5 — claims survive init --force, the dirty pilot build's destruction evidently repaired by the sibling's committed scaffold work; b7 REVISED — the --json failure face at HEAD puts human text on stdout and NO JSON (the pilot's dirty build had valid JSON there), so the machine-face-on-failure contract does NOT hold on the committed tree; extractor: 26 sites over docs-gates, all resolved-tier, all 34 locations line-accurate); the blocker is the sibling's active session — file only when its tree is clean/quiescent | 🟡 SURFACED | P2       | S      | 00-33 report §e.5, §f.2; 01-36 report §a.16, §b.1; clean-build probes 2026-11-06 | — done — io-surface's TODO_LIST mentions docs-gates

### Fixed

- **the 37-report corpus replay surfaced 34 open items whose "matches" were line-scattered coincidences**; each now carries an honest verdict (`<!-- fresh:skip: reason -->`) — done/routed/declined/obsolete/dormant — so audit-all replays the corpus at 0 unharvested instead of inheriting a backlog the old judge never saw.

## [v0.5.0] - 2026-11-23

### Fixed

- **the provider's rerun-hint covers all ten battery gates**: the binary-driven matrix guard caught stub/citations/stamps/vocabulary/agents replaying through a vocabulary rerunHint never learned (CI skips without a PATH binary — a local-only catch); the guard now probes each matrix row's verb through the dispatcher's `--help` face, so the next gate catches itself.

- **the agents gate refuses a directory `agents_file`** as a FATAL misconfiguration (typed refusal carrier, exit 2) instead of computing a verdict from a directory's mtime; the unstatable-target path is covered too.

- **annotate accepts `routed` verdict markers on struck rows** — striking a routed row (`~~item~~ **→ routed to TODO_LIST #32**`) is the natural harvest closure and the routing gate already treats it as closed; the two gates no longer disagree on the same row (closed #3).

- **freshness and routing WARN on near-miss §f headings** (`## §f — …` instead of the canon `## f)`): the section stays invisible to harvest, but the blind spot is now loud on the gates' stdout instead of silently green — the io-surface reports sat machine-unharvestable for 6 days behind exactly that shape (closed #9).

- **purge refuses strikes on rows whose status cell still reads OPEN** (TODO/BLOCKED/IN_PROGRESS): stray `~~` edit noise on open rows was collected as done work and deleted from TODO_LIST — the io-surface incident recovered six rows from git only because the loss was noticed. An unrecognized status cell collects under a loud warning; the status-cell predicates are shared with cadence (closed #10).

- **strike derives the row shape from the table's own header** instead of the hardcoded 5-column TODO_LIST layout: Task/Status/Evidence cells are located by header name, so the fleet's 4- and 6-column shapes (`# Task Evidence Status`, `# Task Status Impact Effort Evidence`) and tables without a Status column all strike correctly; `--evidence` on a table without an Evidence column is refused (closed #6).

- **the freshness tokenizer splits tokens on `/`**: a report item slash-joining its keywords (`grouping/valid-args/positional`) no longer reads as ONE unmatchable token — the false-DRIFT that hid three real harvest hits at timesheets. Path-like tokens match as segments (closed #5).

### Added

- **`agents` gate (the battery's tenth row)**: AGENTS.md must exist and stay fresh — the gate stats the file's mtime and flags it WARN past `agents_warn_days` (default 7), FAIL past `agents_max_days` (default 14, the proven bar go-structure-linter's agent-config rule carried before it retired its freshness check); a missing file is fail severity (the agent contract is fleet-mandatory). Warn-mode rollout follows the docsstub doctrine (`agents_enforce` flips WARN to FAIL).

- **`annotate_corpus` config knob** mirrors `audit_corpus`: `"all"` (default) keeps the archived subdir in the annotate corpus; `"unarchived"` drops it — archived strikes are history-locked and can never be legitimately repaired, so repos whose archive alone could never green no longer need to skip the whole gate (closed #4).

- **`vocabulary` gate (the battery's ninth row)**: every FEATURES.md table Status-column token must be defined by the file's own `## Status legend` section — the legend table AND the prose around it define tokens; extraction is cell-aware through the docsrows table walk (`JSON` in a Notes cell never flags), unused legend entries stay informational, and the warn-mode rollout follows the docsstub doctrine (`vocabulary_enforce` flips WARN to FAIL; closed #11).

- **README documents the annotate verdict rules** (A–G plus the P placement rules): the marker vocabulary (including `routed`), the hash/path/tag evidence checks, rule F spacing with its `<!-- format:allow -->` opt-out, and the per-cell table-strike rule — previously source-only knowledge (closed #2).

- **pre-commit rev-tripwire leg**: staging `flake.lock` now runs `scripts/check-erraudit-rev.sh` (bash + jq only, sandbox-safe), so BuildFlow's repair-phase lockfile rewrites — five damage events 11-06..11-23 — refuse at commit time instead of surfacing at the next push-time flake check.

## [v0.4.0] - 2026-11-21

### Added

- **`audit_corpus` config knob** scopes the freshness replay
  (`--audit-all` and `--pre-flight`): `"all"` (default — both the report
  dir and its archived subdir, the historical behavior) or
  `"unarchived"` (drop the archived subdir). An archived backlog stops
  moving the unharvested count with unrelated living-doc prose edits
  (the 122 → 123 → 120 drift go-sse measured across three prose-only
  edits). Unknown values are a loud exit 2; the usage text now matches
  the implementation (closed #8).

- **Three content gates over the domain-language glossary** (`stub`,
  `citations`, `stamps`), born from the 2026-11-21 fleet census (38
  byte-identical bare-template glossaries; citations rotting silently —
  CV's glossary still cites `career-pipeline/profileagent/…` after the
  code moved to `internal/profileagent`; verification stamps aging with
  no bar). All three ship **warn-mode**: findings print WARN and stay
  exit-clean until the repo flips `stub_enforce` / `citation_enforce` /
  `stamp_enforce` (the fleet-wide flip rides a TODO row, one week after
  ship).
  - `docs-gates stub` — a glossary whose md5/sha256 matches the pinned
    bare-template digests (`stub_checksums`, census-pinned by default)
    is an unfilled stub. Exemptions via `stub_exempts` (the template
    host, honest stubs).
  - `docs-gates citations` — every backticked repo-relative code path
    (extension-listed via `citation_exts`, `:line`/`:line-range`
    suffixes ignored) must resolve to a real file. URLs, globs, env
    tokens and absolute paths are prose, not citations.
  - `docs-gates stamps` — the oldest verify-word stamp per file
    (`verified` / `re-verified` / `refreshed` / `rebuilt` + ISO date)
    flagged past `stamp_warn_days` (90) and `stamp_fail_days` (180).
- Config keys: `stub_files`, `stub_checksums`, `stub_exempts`,
  `stub_enforce`, `citation_files`, `citation_exts`,
  `citation_enforce`, `stamp_files`, `stamp_warn_days`,
  `stamp_fail_days`, `stamp_enforce`; battery gate names `stub`,
  `citations`, `stamps` join the `skip_gates` vocabulary.
- **`rows` verb (the read-only half of the docs-health writer).**
  `docs-gates rows [--strict] <file>...` is the table-row completeness gate
  (the writer's `check-rows`): PARTIAL rows and mixed struck tables fail;
  `--strict` adds the UNTOUCHED arm for the archive decision.
  `docs-gates rows --bare <file>...` lists every bare data row outside
  ledger-marked tables. Explicit file paths, its own exit contract (0 clean,
  1 findings, 2 usage/environment), and no write path at all.
- **Marker-grammar contract test.** One fixture line per rendered kind
  (`h/v/p/w/n/r/s`), a round-trip run over every strike verdict, a sabotage
  case that fails on a renamed phrase, and a negative case pinning the
  routed kind as intentionally unstruck.
- **Writer-oracle parity test** for `rows`: the same fixtures run through
  this verb and the skill's `annotate.go`, requiring identical finding lines
  and exit codes (skips where the local skill fan-out is absent).
- **ADR 0001 (marker grammar ownership) and ADR 0002 (destructive
  authority)**, plus the split and mutator-migration planning documents.

### Changed

- The battery runs eight gates (was five); `run` usage, the root help,
  and the JSON face's gate rows carry the three new PASS rows — parity
  goldens re-pinned (three additions, no existing row changed).
- `cmd/docs-gates` split: the verb tables live in `verbs.go`; the
  content-gate config surface lives in `internal/config/content_gates.go`
  and the unknown-key machinery in `known_keys.go` (file-size gate).
- The docs-stamps gate split its printing/failure logic so the battery
  stays under the fleet lint budget; CI's golangci-lint-action digest
  re-pinned (dependabot PR #1, merged 2026-11-21).
- The read-only row gates are the supported surface; `annotate.go
  check-rows` / `bare-rows` remain aliases for callers pinned to the writer.
- AGENTS.md compressed to the 220-line gate with no facts dropped.

### Fixed

- A formatter pass had rewritten whole-row strikes in an archived report and
  lost tasks 6-11; the text is restored from history and encoded in per-cell
  strikes, and the repo's own annotate gate is green again.
- The erraudit rev tripwire worked for the first time: its associative-array
  keys contained spaces, so every lookup died under `set -u` instead of
  naming drift. The verified lock pins were restored after a repair-step
  rewrite.
- `result` points at the package build rather than a drift-check derivation.

## [v0.3.1] - 2026-11-14

### Added

- Repo meta: CONTRIBUTING.md, SECURITY.md, .editorconfig, .gitattributes
  (community + tooling baselines), and docs/agent-notes.md — the full
  paid-for incident narratives relocated when AGENTS.md was distilled to
  its 220-line budget (nothing deleted, only moved).
- Pre-flight stamp hygiene: `writePreflightStamp` probes
  `git check-ignore` after a SAFE write and notes on stderr when the
  stamp is not ignored (a TRACKED stamp is the reported worst case);
  two-arm git-fixture test, probe failure skips silently.
- Adopting section in the README: the three-step adoption (battery run,
  CI dogfood job, stamp gitignore) with cmdguard as the worked example,
  and pinned install lines (`go install ...@v0.3.1`, the nix ref pinned
  to the tag) — floating installs can drift from the battery CI judged.
- `docs-freshness --clear-stamp`: the deliberate-divergence escape
  hatch the land-parity DRIFT message names, as a flag instead of a
  hand-delete; a missing stamp is a clean no-op.
- Provider verb-map guard: `rerunHint`'s gate-name → replay-line table
  is pinned by tests driven from the real binary's matrix, so a new
  battery gate cannot silently mis-hint through the naive fallback;
  the HealthCheck install hint pins the release tag instead of
  `@latest`.
- `scripts/safe-strike.sh --batch`: multi-anchor strikes in ONE
  invocation (ANCHOR=VERDICT positionals; every anchor uniquely
  verified before any write — one bad anchor refuses the whole batch —
  one write pass, one gate/battery leg), and every usage refusal now
  echoes the parsed positionals so a missing `<file>` names itself.

### Changed

- Refusal UX across the FATAL paths: a malformed config names the
  decoder's byte offset as line:column, a purge missing-anchor refusal
  names the nearest same-level heading line, and the strike
  missing-input refusals print a correct example invocation (retypable
  — the example verdict carries no leading verdict word).
- Freshness pre-flight refusals: an on-disk collision echoes the DISK
  line beside the candidate (the WHERE beside the WHAT), and a
  `--replace` target that lives outside the corpus (AGENTS.md, …) is
  named with its file instead of a bare not-found — a rewrite landing
  outside the corpus moves no corpus DF.
- Pre-flight treats a repeated structural heading (`### Changed`) as an
  implicit `--duplicates` — a CHANGELOG landing batch legitimately
  re-includes the section heading; duplicated CONTENT lines still
  refuse.
- Typed refusal carriers carry verified-carrier tests (`errors.AsType`
  round-trips, byte-exact `Error()` tables, loud out-of-range defaults)
  in config, docspurge, and docsstrike.
- TODO_LIST purge (2026-11-14): ANNOTATE sweep over the older unarchived reports (8 unarchived vs threshold 15): resolve carried rows inline, archive the fully-resolved ones — scoped down 2026-11-04 late session: the ledgers hold 28-49 open rows EACH (harvest fuel, correctly routed), no report is fully-resolvable (every one keeps sibling/owner legs), a first sweep attempt corrupted three reports (reverted ef14e11; safe mechanics in AGENTS.md) — redo only at cadence pressure or per-report on demand — done (in the 2026-11-14 docs-health pass — 200+ landed items struck corpus-wide with evidence, the 11-04 trio + planning v1 archived)
- TODO_LIST purge (2026-11-14): F94: AGENTS.md simplification pass (the non-obvious-facts section keeps accreting; a periodic compression is owed) — owner-gated tier — done (at 39bed4d + b329b15 (the 220-line distill))
- TODO_LIST purge (2026-11-14): Assess a heading-token exclusion in margins: the golden names `notes` (the `# NOTES` heading token) as near-bar vocabulary — decide whether headings SHOULD claim budget — done (won't do — headings ARE budget (AGENTS carries the reasoning))
- TODO_LIST purge (2026-11-14): safe-strike bulk mode: promote the annotate `--gate` leg to strike-batch (`status-items`) so bulk sweeps get the same rails — done (won't do — bulk sweeps are false-strike factories (AGENTS strike-sweep lesson))
- TODO_LIST purge (2026-11-14): Push erraudit 5c841cf2 upstream (the nix-hash-fix rev), then update this repo's erraudit input + re-pin the tripwire deliberately
- TODO_LIST purge (2026-11-14): Cut v0.2.0 (CHANGELOG section cut + annotated tag, go-release ritual; collapse the same-day 2026-11-06 purge entries)
- TODO_LIST purge (2026-11-14): Merge dependabot PR #1 (golangci-lint action SHA bump only — `version: v2.15.0` untouched, the golangci-drift contract holds, CI green on the PR; merging is a push, owner-gated) — done (at 0bbced2 (merged 2026-11-12))

### Fixed

- `--land-parity` case bug: the living-docs corpus lens lowercases
  while the stamp keeps typed case, so every mixed-case landing
  false-DRIFTed since 2026-11-11; parity now compares through the same
  trim+lower lens as `--replace` matching (regression tests: case lens,
  trailing whitespace, retyped/no-stamp/malformed set).
- golangci-drift counted pins after `sort -u` (two identical job pins
  demanded 2 but counted 1) and shell-lint referenced a missing file —
  both checks pass again.
- The pre-commit docs-gate batch no longer fires on the auto-commit
  daemon's heuristic commits (real commits only).
- flake.lock restored to the verified erraudit rev 5c841cf2 after a
  repair-step bump to a master rev with a stale vendorHash
  (tripwire-caught, second instance — the upstream fix belongs in
  erraudit).
- safe-strike's batch summary counted rows off a literal `\n` (always
  "1 row(s)"); the seen-lines ledger carries real newlines again.

## [v0.3.0] - 2026-11-12

### Added

- `docs-freshness --land-parity` (the nginx-exit plan's L1-23): every
  SAFE `--pre-flight` verdict now records its candidate batch
  (`.docs-gates-preflight.json`, gitignored local state), and the new
  verb verifies the recorded lines landed BYTE-EXACT — a retyped edit
  that sailed through on a verdict earned by different bytes (the
  2026-11-11 retyped-bullet flip class) is refused with every missing
  line named. No stamp = OK (the guard is opt-in state); a malformed
  stamp = usage with the recovery (delete + re-run pre-flight).

### Changed

- Internal error handling: the config loader, the purge draft's anchor
  refusals, and the strike input validator now return typed refusal
  carriers instead of raw fmt.Errorf/errors.New values (unexported
  struct + newXxxError constructor + Unwrap, error return kept — a
  concrete *T return is the typed-nil landmine): loadError names its
  read/parse/validate step, missingAnchorError its anchor scope,
  strikeInputsError its refusal kind. Refusal messages are
  byte-identical, so the FATAL-line contract holds; erraudit's strict
  --max audit (generic_return enforced) is now clean over both modules.

## [v0.2.0] - 2026-11-12

### Added

- Verdict-placement check mode (the pbx-artmann e.4 lane):
  `docs-strike [repo-root] --check-verdict-outside` gates the annotate
  corpus for the two repairable placement defects — a verdict word
  INSIDE a strike span (`P/verdict-inside`: the marker exists but
  renders deleted) and the list-item number inside the strike
  (`P/number-inside`: the 2026-09-26 dprint-renumber class, detected on
  raw column-zero lines because the swallowed anchor IS the hazard —
  ExtractItems rightly refuses the line as an item). Neither `--row`
  nor `--verdict` is required in check mode; exit 0/1/2 =
  clean/findings/usage. Table rows, checkbox rows, prose strikes,
  indented continuations, inline code, and fenced content are exempt,
  pinned in placement_test.go (serial like every CaptureOutput test).
  The five gates' own outputs are unchanged — no parity-golden path
  moves (the golden set pins no docsstrike arm, no --help bytes).
- dprint excludes `testdata/parity/**`: the corpus fixtures are a
  byte-contract feeding the goldens, and a `dprint fmt` pass over them
  reformatted corpus/NOTES.md (living-doc line count) into a
  TestParityGolden drift. The collateral formatting was reverted and
  the exclusion added so the formatter can never re-dirty the fixtures
  (`.config/metadata.yaml` keeps its legitimate formatting).
- CLI help surface, end to end: `docs-gates help [verb]`, `--help`/`-h`
  (root and per-verb) print the gate packages' exported `Usage` texts —
  intercepted in the dispatcher before the gate parsers, in the same
  slot as `--version`. Unknown verbs get did-you-mean suggestions
  (unique prefix first, then edit distance <= 2; ambiguous prefixes
  refuse to guess). Usage-class FATALs now end with a
  `usage: docs-gates <verb> --help` pointer via `gatecli.FatalUsage`
  (argv-shaped errors only; config/environment failures keep the bare
  FATAL shape). Each gate's usage_test.go pins its Usage against the
  parser's flag vocabulary in both directions, so the help cannot drift
  from the behavior. None of the parity-golden paths change.
- erraudit adoption (the TODO erraudit-adopt coin): the `//nolint:erraudit`
  directives are live via a private git+ssh flake input + devShell package
  (erraudit's own hermetic flake build, rev pinned in flake.lock), and a
  `nolint-audit` flake check staleness-checks every directive on each
  `nix flake check` (root module; sandboxed with the pinned go toolchain,
  GOPROXY=off). All 15 directives verified needed, 0 stale; the check is
  discrimination-proven against a planted stale directive.
- Golden parity corpus: TestParityGolden pins the five gates + battery
  byte-for-byte over testdata/parity/corpus (custom config, `{{DATE}}`
  token substitution keeps report ages stable); goldens under
  testdata/parity/golden, re-pin via `PARITY_UPDATE=1`. A second corpus
  (corpus-ratchet: annotate_max pinned at 2 over two unannotated strikes)
  goldens the annotate RATCHET arm byte-for-byte, with a discrimination
  assertion that a stricter pin fails REGRESSION. A third corpus
  (corpus-warn) goldens the `config: unknown key` warning through the
  cadence verb, and `preflight-safe` goldens the strike pre-flight
  stdin candidate leg (a swapped os.Stdin fixture) plus its
  already-on-disk refusal arm (exit 2).
- CI workflow (build / vet / stack-drift / test on push + PR) and
  `scripts/stack-drift-check.sh`, which fails CI the moment the root
  go.mod grows a require/replace/exclude (the stdlib-only contract); a
  second `provider` job runs build/vet/test from pkg/provider so the
  nested module is gated too (go-finding verified public, no CI creds).
- gatecli unit coverage pins the shared CLI scaffolding's contract:
  CutIntFlag last-wins + exact FATAL bytes + untouched-rest sentinels, and
  LoadConfig warnings-before-error ordering with clean-config silence
  (captured-stderr assertions).
- nolint-audit discrimination test (internal/battery): plants a
  finding-free `//nolint:erraudit` directive in a temp module and asserts
  erraudit reads it STALE with a failing rc — proof the flake's
  nolint-audit check cannot rot into a no-op. Wired as a leg of that
  check; skips on hosts without erraudit on PATH (CI runners).
- Freshness debuggability train: `--margins` prints the proactive
  token-margin report (every living-docs token within 2 DF of the
  generic bar, worst first, with its remaining line budget — so drafts
  avoid boundary words first-try instead of through a failed gate);
  `--dump-items <report>` makes the §f extraction inspectable (section
  found, items extracted, per-item tokens) without test scaffolding; and
  every UNHARVESTED finding now carries harvest attributions — matched
  tokens with their DF (generic-tagged at the bar) plus example living
  lines, the preflight culprit idea extended to the harvest findings
  themselves. All informational: goldens untouched.
- Pre-flight rewrite-mode + heading-awareness (the preflight-bind-check
  remaining legs): `--replace=OLD` removes the named living-doc line
  before the replay, so a REWRITE is judged by its new words alone — an
  item anchored only by the replaced line flips to WOULD-DRIFT, the
  class the additions-only model could not see (discrimination-proven:
  the same candidate is SAFE without --replace, UNSAFE with it). The
  delta baseline stays the pre-edit corpus, so damage the rewrite did
  not cause stays unblamed and a rewrite that repairs drift binds
  visibly. Heading candidates carry the split-landing advisory (land
  heading + batch through ONE run); a candidate equal to its own replace
  target is exempt from the on-disk refusal.
- legacy-wrappers smoke v2: the flake check now asserts each of the six
  names stamps the ACTUAL version string (the ldflags `-X main.version`
  value from the same `version` binding the package builds with), not
  just exit 0 — proven both directions (a wrong expected stamp fails the
  check naming both values). The nixpkgs maintainer-list still lacks a
  LarsArtmann entry (re-verified by eval), so the meta.maintainers half
  of that row stays open pending the owner-gated upstream PR.
- art-dupl calibration audit: `--show-suppressed` shows six groups — all
  test-file similarity, the intentional class — and a `--structural`
  spot-check found no hidden actionable clones (the one non-test group is
  const-declaration shape). The audit's `-t 1` self-scan also caught the
  fresh docsannotate settings projection mirroring docsfreshness's: both
  now carry in-source accepts with rationale (baseline re-proven at 0
  shown groups). The `gatecli.Truncate` canonical-helper triage landed as
  a deliberate non-fix — the width-budgeted go-output helper would break
  the stdlib-only contract and the byte-precise golden shapes.
- Shared-helper round 2 (zero behavior change, goldens byte-identical):
  docsfreshness.Corpus is now the ONE prepared living-docs corpus (raw +
  squashed lines, Contains/Count) — docsrouting's hand-rolled
  tokenIn/squashContains/livingLineCount predicates are deleted and the
  routing triage rides the same squash-arm semantics as the harvest
  (for tokenized input the two conditions were equivalent, and now they
  cannot drift); the double report-dir glob collapsed into one
  unarchivedReports site via Settings.reportGlobPath. The CutStringFlag
  survey ruled docsstrike's next-arg value style a deliberate non-fix:
  its `--file X` shape is fleet API and only CutIntFlag ever had two
  consumers.
- Code-health train (zero behavior change, goldens byte-identical):
  docsannotate gained the settings.go projection (Settings +
  DefaultSettings/SettingsFromConfig/loadSettings, Run no longer touches
  config.Config directly); docscadence.go pre-split along its two seams
  into classify.go (TODO purge counting) and archive.go (report
  inventory), the host file down to 192 lines ahead of the 350 gate; and
  docscadence's TodoFile/ReportDir fallbacks now spell the
  `cmp.Or(override, Defaults)` convention (int cadence bars stay explicit
  if-forms). One parity trap documented in-source: annotate_extra_globs
  needs NO OrSlice fallback — an explicit `[]` means "no extra globs",
  and OrSlice's len>0 check would resurrect the planning-glob defaults.
- erraudit posture sweep (audit-only, never a gate): `erraudit fix`
  dry-run finds zero auto-fixable sites in either module; the `--max`
  audit (suppressions bypassed) reports root 34 / provider 2 violations —
  the dominant "project enforces samber/oops" class is deliberate (the
  stdlib-only contract forbids the dependency), and the one CRITICAL
  (context_loss at docscadence's bare err return) is judged a false
  positive in-source: the sole caller frames the FATAL with the report
  dir, so a wrap would duplicate the context.
- `erraudit-lint` flake check: the findings axis joins the staleness
  axis — erraudit's type-aware legacyerrors audit (errors.As/Is → AsType)
  runs over the root module inside the same hermetic sandbox, so a new
  unmigrated site fails `nix flake check`. Discrimination-proven (planted
  errors.As turns the check red, naming the site; sentinel errors.Is is
  deliberately exempt).
- Provider e2e battery run (the T12 provider-path leg):
  TestDetectEndToEndOverRealBinary builds the
  real cmd/docs-gates from the root module and runs provider Detect over
  a fixture that is red in exactly one gate (an unharvestable §f item —
  zero reports is a vacuous PASS, which the probe caught), asserting one
  finding per red gate against the live binary instead of canned matrix
  text.
- `provider` flake check: the nested module's suite now gates under
  `nix flake check` — its own buildGoModule (go 1.27 override, pinned
  vendorHash over the public go-finding deps, GOTOOLCHAIN=local), so
  provider regressions fail the nix gate too, not just CI/local. The
  suite's fake-binary helper moved from `#!/usr/bin/env bash` to
  `#!/bin/sh`: nix sandboxes have no `/usr/bin`, so every Detect test
  failed with `fork/exec … no such file or directory` until the shebang
  went portable POSIX.
- `erraudit-rev` tripwire (scripts/check-erraudit-rev.sh as a flake
  check): the erraudit input tracks master, so a `nix flake update` can
  silently swap the rule set — the check pins the locked rev and fails
  until the pin is bumped deliberately (go-codec's
  check-erraudit-version.sh precedent). Proven both directions at the
  flake level (wrong pin → red naming both revs; restored → green).
- docs/DOMAIN_LANGUAGE.md: the gate vocabulary (verdict matrix, ratchet,
  struck row, harvest, distinctive token, living/historical docs) in one
  greppable glossary.
- CI dogfood job: every push runs the battery over THIS repo (full
  history checkout so annotate's hash/tag claims resolve against the
  real commit graph — a depth-1 checkout false-fails them, caught on
  the job's first run). The gates that define green now judge their own
  repo in CI; a red dogfood row is the docs ritual coming due, never a
  pin.
- CI audit-all cliff benchmark arm: the CV-shaped
  BenchmarkCheckReportReplay at 100 iterations under an OS `timeout
  45s` — ~9x noise headroom on CI-class hardware while any regression
  past ~10x (the pre-memoization cost) exits 124. The harness's own
  -timeout never fires inside a benchmark loop (probe-proven), so the
  ceiling is the OS wrapper; TestReplaySpeedGuard stays the sharper
  contract in the plain test step.
- golangci-drift flake check: the ci.yml golangci action `version:`
  input and the flake's nixpkgs golangci pin must move in one train —
  the check interpolates the locked golangci version at eval time and
  fails on divergence (red-controlled with a planted v9.9.9).
- go-floors flake check: the root (1.26) and provider (1.27) go floors
  must both stay within the pinned toolchain (`sort -V` comparison) —
  the AGENTS toolchain invariant becomes mechanical (red-controlled
  with a planted go 1.28).
- shell-lint devShell + flake check: shellcheck (severity warning) over
  every script and actionlint over the workflow YAML — the workflow and
  bash scripts finally have standing validators (the 2 SC2155 findings
  in safe-strike.sh it surfaced were fixed in the same train).
- Dependabot enrollment (`.github/dependabot.yml`): weekly grouped
  updates for the workflow action SHAs and both go modules — the
  checkout/setup-go/golangci pins age without a renewal mechanism no
  more.
- `scripts/safe-strike-test.sh`: safe-strike's nine-case refusal matrix
  is now an in-repo bash harness (11 rails over a scratch git repo, all
  green) — the matrix lived only in a session transcript, so the
  script's next edit had no regression net.
- safe-strike `--battery` flag: the per-batch gate leg can run the
  WHOLE five-gate battery (`--battery`) instead of only the annotate
  verb (`--gate`) — bulk sweeps now see freshness/routing drift their
  own strikes cause.
- The battery's `--json` machine face (2026-11-06): `docs-gates run
  [root] --json` prints exactly one verdict document on stdout —
  snake_case (tagliatelle-pinned): per-gate name/verdict/exit_code/
  skipped/timed_out/duration_ms plus the gate's captured stdout/stderr
  embedded verbatim; every human line (heartbeat, red-gate output,
  final PASS/FAIL) detours to stderr; exit contract unchanged. Pinned
  byte-for-byte by a battery-json parity golden (a `duration_ms`-
  normalizing regex joins the harness). Consumers parse data instead of
  scanning human matrix rows.
- The battery's half-budget watchdog: once a gate burns past half its
  `gate_timeout_sec` cap, a live line names the budget and the
  abandonment point (`gate X over half its <cap> budget — abandoned at
  the cap`) while the gate still runs. The human face writes it to the
  REAL stdout mid-capture via the new gatecli.Livef (the capture swap
  would otherwise park the warning inside the gate's own buffer —
  exactly when it stops being an early warning); the JSON face keeps
  stdout pure and warns on stderr. Red-controlled with a 300ms-cap
  slow gate.
- The BuildFlow provider migrated onto the JSON face: Detect execs
  `docs-gates run --json` and decodes the verdict document (the old
  human-text matrix scan is gone). The decoder refuses unknown fields —
  a renamed or removed row field fails the decode and surfaces as a
  `battery-exit-without-report` finding instead of silently reading
  zero values (the provider-side half of the row-shape contract; the
  battery-json parity golden is the battery-side half). Canned-document
  tests pin every row shape the battery can emit (PASS/FAIL/SKIP,
  rc=timeout rows with duration columns, document order), Detect trusts
  rows over the pass summary, and the old human matrix is red-proven to
  be a shape break. The real-binary e2e leg passes unchanged through
  the JSON face.

### Changed

- Capture-pipe deadlock fixed (2026-11-05, found by the first
  post-fix fleet run): a gate whose captured output exceeded the pipe
  buffer (~64KB — crm's 179-finding attribution dump) parked its write
  on the full pipe while io.ReadAll waited for the gate to return
  first, netpoll-parked at 0% CPU forever — THE fleet-wedge mechanism,
  now confirmed by live reproduction (crm audit-all: 5m rc=timeout →
  790ms honest findings verdict after the fix). Both capture functions
  now drain the pipes concurrently (readers only; EOF stays
  deterministic because the write ends close only after the gate
  returns). Regression test: 4MB per stream through CaptureOutput,
  red-controlled against the sequential-read plant (45s hang → 50ms
  pass). The per-gate timeout remains as the bound for any future
  wedge class.
- Per-gate wall-clock timeout in the battery (2026-11-05): every gate
  runs under a cap (config `gate_timeout_sec`, default 300, 0 =
  disabled) via gatecli.CaptureOutputWithTimeout — an expired gate
  becomes a FAIL row `(rc=timeout)` naming the gate and its cap while
  the battery moves on, so a wedged gate can never hang the whole run
  (the CV wedge class, now bounded). Gates take no context, so an
  expired gate is ABANDONED, not killed: it keeps running as a
  goroutine whose late writes fall through to the restored streams
  (cosmetic at worst; the observed class blocks at 0% CPU and never
  writes again) and os.Exit discards it. Discrimination-proven with a
  planted select{} wedge: runGates returns past the cap, the row fails
  rc=timeout, the gate behind the wedge still runs, the battery exits
  1. Run split into runGates/renderMatrix for exactly that injection.
- audit-all performance cliff fixed (2026-11-05 fleet dogfood): the
  prepared Corpus now memoizes token presence and raw-line document
  frequency per corpus, so a replay pays one full-corpus scan per
  DISTINCT token instead of per occurrence per report — the same tokens
  recur across every report, and CV-shaped corpora made every call a
  full rescan. Measured on the committed CV-shaped benchmark
  (1,600 reports × 2,000 living lines): 2,753ms → 47ms per replay
  (59×); a memo≡naive equivalence test guards every verdict class
  (red-controlled with a planted inverted cache), and the parity goldens
  stayed byte-identical with NO re-pin — a pure cache of a pure
  function. Corpus now flows as one value through the freshness gate
  (CheckReport/itemVerdict/harvestAttributions/TokenTable/preflight
  ride it; the lines+squashed+DF-closure triple is gone), so
  docsrouting shares the same warmed caches.
- TODO_LIST purge (20 struck rows → this entry): the 2026-11-04
  freshness-diagnostics, parity-net, CI-lint, safe-strike and
  golangci-lint-lsp-wrapper batches left the board — harvest
  attributions, --margins golden, --dump-items and the dated-DONE
  struck-row parity arm, the gitignore-trap regression net, the
  pre-commit nolint-audit leg, the settings-projection export, the CI
  lint jobs, the e2e sentinel proof: substance lives in the commits
  named in their evidence cells (d92f7f8, ff7cfcd, 510ff58, 94350f5,
  7a16061, 4777163, 9fa4a3a, e3226d7, 4e87b4a, 2508f53) and the
  CHANGELOG entries above; the board reopens at two freshly struck rows
  (the token-memoization win and its subsumed audit-all short-circuit
  sibling, both closed 2026-11-05).
- Three diagnostic surfaces joined the byte-parity net: `--margins` pins
  its near-bar token report, `--dump-items` pins the extraction dump
  (now including a struck-row arm — WHY a `~~row~~` is exempt — plus the
  no-§f refusal bytes), and the corpus carries a dated-DONE struck row
  plus a struck report item so the cadence dated-cell classify fix and
  the strike exemption ride the golden contract. The parity harness
  gained per-gate expected exit codes (the rewrite/refusal arms are
  SUPPOSED to be non-clean) and corpus-root normalization for
  path-carrying outputs.
- Directive honesty now has a commit-time leg (the bank-sync pre-commit
  pattern): git-hooks.nix drives the same `erraudit nolint-audit .`
  staleness check on every Go-touching commit — one hook config shared
  by the sandboxed `pre-commit-check` flake check and the devShell hook
  install, red-controlled live (a planted stale directive fails the
  hook, naming the count). Auto-install needs `core.hooksPath` unset
  locally; the manual command is in AGENTS.md.
- The pre-flight `--replace` rewrite-mode contract is pinned in the
  byte-parity net: a dedicated corpus-replace fixture drives the binary
  to the UNSAFE bytes (the flipped item naming its vanished anchors),
  and a discrimination arm proves the same candidate is SAFE without the
  flag — the flip is provably the rewrite's delta, not the candidate's
  words. The parity harness now supports per-gate expected exit codes
  (the rewrite arm is SUPPOSED to be a findings exit).
- The `--margins` item-claimed exclusion is byte-pinned through the
  binary: a margins-replace parity arm rides corpus-replace, whose
  generic_df drops to 2 so the one-line living doc's whole vocabulary
  sits inside the near-bar window — the golden names only the unclaimed
  tokens (cycle, notes, ships) while the four item-claimed ones would
  headline the report the moment the exclusion regresses. The
  rewrite-mode UNSAFE golden is byte-untouched by the bar change.
- The `.gitignore` `reports/` trap is now a failing suite instead of a
  surprise: a battery test asserts every testdata file is tracked
  (`git ls-files`) and none matches an ignore rule (`git check-ignore
  --no-index` — the plain form is blind to tracked files), both legs
  red-controlled live (a swallowed fixture names itself with the exact
  2026-11-04 failure shape). Rides the existing `go test` CI job.
- The fleet golangci-lint now gates CI (it ran on developer machines
  only, so a lint regression could land behind a green CI): v2.15.0 —
  the flake's pin — over the root module and over the nested provider
  module through the same walked-up config the repo's lint command
  uses. The runner's unknown-linter warning about the
  `//nolint:erraudit` directives is expected and warning-only.
- The strike-sweep safety rails are now a script, not tribal memory:
  `scripts/safe-strike.sh` refuses anchors that match zero or several
  lines (printing the full inventory), anchors that carry no task text
  (the bare-row-number corruption machine), cell rewrites that could
  swallow a neighboring cell, and writes to a file that is not at a
  clean commit boundary; dry-run is the default and `--gate` runs the
  annotate gate after every applied batch. Landed by striking its own
  TODO row through the script.
- The nix provider check now proves its end-to-end skip arm: the
  check's phase greps the test log for the sentinel's sanctioned skip
  ("root module source not adjacent" — the sandbox vendors only
  pkg/provider), so a green check is evidence the e2e coverage is
  accounted for rather than a leg that silently vanished or skipped
  for the wrong reason. Red-controlled in the sandbox: a bogus
  sentinel string fails the build while the Go suite itself passes.
- The provider's end-to-end Detect leg can no longer vanish silently: a
  skip inside the nix provider sandbox (root source not adjacent, no go
  on PATH) records a ledger note that a sentinel cross-checks against an
  independent environment probe — any other skip reason, a leg that ran
  where it could not, or a deleted leg now fails the suite instead of
  hiding in a green `ok` line; a decision-table test pins every
  combination (the CI-visible form of the 19:01 §e.3 silent-skip
  observation).
- Audit-all findings now carry the same harvest attributions as the
  newest-report leg (matched tokens with DF + example living-docs lines
  under each UNHARVESTED row); a battery corpus arm asserts the lines so
  the two render sites cannot drift apart again. Parity goldens
  untouched — the fixture corpus replays FRESH, the change only colors
  red runs.
- File-size refactor (26 files, zero behavior change): the two oversized
  gate files and their tests split along package seams — docsfreshness.go
  (1203 lines → 8 files), docsannotate.go (853 → 4), their test files
  mirroring the split, docsrouting gaining settings.go, docsstrike
  gaining parse.go + strike.go. Declaration-losslessness proven against
  the pre-split commits; parity goldens untouched and green. Verified
  through the `BUILDFLOW_NO_RESULT_CACHE=1` bypass (upstream
  LarsArtmann/BuildFlow#87, constant result-cache key — see AGENTS.md).
- Deduplication pass (art-dupl at threshold 1 → zero actionable groups):
  five shared helpers extracted — `gatecli.CutIntFlag` (one valued
  `--flag=N` parser for `--audit-max`/`--annotate-max`, identical FATAL
  wording), `gatecli.LoadConfig` (one config-load + `config:` warnings
  shape for all six verbs; warnings now also print on the malformed-config
  FATAL path instead of being dropped, and cadence/strike/battery switch
  from `WARN:` to the shared `config:` wording), `docsfreshness.LivingDocsLines`
  (the lowercased raw-line living-docs corpus has exactly one reader for
  freshness + routing), exported `SectionFRe`/`HeadingRe` (one §f/heading
  definition, so the two report-scanning gates cannot disagree), and
  stdlib `cmp.Or` + `config.OrSlice` spelling the zero-value-Settings
  fallbacks as one-liners. Three idiom clusters (flush/continue boundaries,
  covered-line bookkeeping, per-file skip arms) accepted in place via
  `//art-dupl:accept` rationales — acceptance is marked in source, not prose.
- flake.nix hardened: one pinned toolchain (`go_1_27` via
  `buildGoModule.override` + devShell) with `GOTOOLCHAIN=local` and
  `CGO_ENABLED=0` in the devShell — kills go auto-mode's silent go1.27
  network download into the module cache (pkg/provider pins go 1.27,
  which go_1_26 + local rejects). devShell switched to `mkShellNoCC`.
- flake hygiene pass: `erraudit.inputs.nixpkgs.follows = "nixpkgs"`
  evaluates erraudit against this flake's nixpkgs (both sides sat on the
  same rev — zero behavior delta), removing the nixpkgs_2 lock node; the
  `GOFLAGS=-mod=mod` env flag dropped from both erraudit checks (proven
  unneeded: the stdlib-only root module never needs write mode); the two
  duplicated `errauditPkg` bindings collapsed into one top-level
  `system:` function.
- `meta.platforms = lib.platforms.linux`; lib bound once (no more
  `pkgs.lib.`); checks extended with `default` (wrapper surface) and
  `legacy-wrappers` (smoke: each of the five legacy names +
  `docs-gates` answers `--version` rc=0 from the installed PATH).
- pkg/provider lint hygiene: the `//nolint:gosec,noctx` directive moved
  onto the `exec.CommandContext` call-start line (golangci reports G204
  there — the closing-paren placement never matched, so the gosec finding
  it meant to suppress was firing), the genuinely unused `noctx` token
  dropped (CommandContext cannot trigger noctx), and the matrix parser's
  magic `2` became the `minMatrixFields` constant.
- docsannotate's `headingRe` now carries a comment distinguishing it from
  `docsfreshness.HeadingRe` (`^#{1,6}` whole-report scan vs `^#{1,2}`
  §-structure scan) so a future dedup pass cannot merge them.
- Docs-health audit pass (2026-11-04): TODO_LIST rebuilt by domain with
  every §f item from the five status reports routed (blanket ROUTE rows
  dissolved), ROADMAP landed rows removed, AGENTS.md gained the
  baseline-pinning daemon lesson (pin `git rev-parse HEAD` before
  diffing — the daemon moves HEAD mid-session).
- Docs surface caught up with the flags (they shipped CHANGELOG-first):
  the README gains a freshness-diagnostics section (`--margins`,
  `--dump-items`, `--pre-flight` with `--replace` rewrite-mode) and a
  per-verb exit-code table (battery's gate-rc2-to-FAIL nuance included);
  DOMAIN_LANGUAGE defines the six new terms (rewrite-mode, margins,
  dump-items, harvest attribution, corpus, settings-projection) and
  corrects pre-flight's replay target to the report corpus; FEATURES
  rows cover the three freshness flags, the full flake check list
  (erraudit-lint, erraudit-rev, provider), and the provider suite's
  flake-check wiring.
- FormatDuration renders sub-10ms durations as `<10ms` instead of a
  lying `0s` (a gate that ran in 3µs did not run in no time): the two
  affected parity goldens re-pinned by hand (the audit-all estimate
  line `est ~0s` → `est ~<10ms`, the only byte delta), and the parity
  duration normalizer extended to the `<10ms` literal.
- The standalone-gate discipline is documented in AGENTS Commands:
  standalone runs wrap in `timeout 300` — the battery bounds its gates
  with gate_timeout_sec, a bare standalone run has no cap of its own.
- `help <verb> extra` no longer silently eats the extra arguments: they
  are named on stderr (`ignoring extra argument(s): "…"`) while the
  asked verb's usage still prints and the exit stays clean — a typo in
  the tail must not kill the help.
- The flagless-usage tests (battery + cadence) replaced the `"\n  --"`
  substring heuristic with an explicit token scan: the battery's Usage
  must advertise exactly its accepted flag set (--json), cadence's must
  name none; docsstrike's Usage is pinned to the DefaultStatus constant
  so the documented default cannot drift from the written one.
- The audit-all benchmark rides `b.Loop()` (gopls modernization; the
  setup-before-loop timing exclusion is automatic).
- FEATURES.md caught up with the shipped surface: heartbeat,
  gate_timeout_sec, the half-budget watchdog, the --json face, the
  audit-all cost model (memoization + estimate + speed guard), the CI
  dogfood + cliff-benchmark jobs, the four new flake checks,
  dependabot, the safe-strike rails, the JSON-speaking provider, and
  the CLI help surface (the `--json` WORTH-CONSIDERING row landed).
- TODO_LIST purge (2026-11-06, three passes — 53 struck rows → this
  entry): the quality-machinery batch (the safe-strike-test.sh
  refusal-matrix harness, safe-strike --battery, the CI dogfood job,
  the golangci-drift + go-floors + shell-lint gates, actionlint +
  shellcheck in the devShell, dependabot enrollment, the gofmt CI step
  drop, the README Scripts table, the margins [bar-2, bar) arithmetic
  fact, the corpus-replace generic_df 2 coupling note), the battery
  batch (audit-all token+DF memoization, the per-gate heartbeat
  elapsed-time lines with the gate_timeout_sec rc=timeout bound, the
  audit-all short-circuit subsumption, the wedged-process autopsy, the
  audit-all cost-model fact), the bookkeeping strikes (the
  AGENTS/CHANGELOG/FEATURES catch-up rows, the provider shape-pin
  superseded by the strict JSON decoder, the nixpkgs githubId
  resolution 23587853, the CI benchmark measurement, the
  dependabot-grouping diagnosis, the corrupt-daemon-commit
  verification, the daemon-config citation, the pre-flight fact, the
  timeout-300 discipline, the erraudit count reconciliation, the
  sub-10ms render, the heartbeat watchdog, the usage pins, the runHelp
  warning, b.Loop, the --json face + provider migration, the archive
  ritual, the ROADMAP io-surface data point), the external/fleet legs
  (the crm + go-appkit ratchet rerun, the rpi3-dns toplevel eval, the
  pbx-artmann migration status — pins v0.1.0, the bump rides this
  release — the BuildFlow binary rebuild, the 9-unavailable-tools
  triage, the fleet docs-health skill cross-check, the evo-x2 reboot
  attribution, the archive-cadence ritual), and the io-surface probe
  verdicts (d1 REPRODUCED — init --force wiped a hand-written
  claims.cue append on a scratch manifest whose header promises Tooling
  never overwrites it; b7 REFUTED for the current build — the
  error-class --json failure face carries the whole verdict payload on
  stdout with findings included at rc=1, stderr keeps only the summary;
  the extractor seam answer — the stream-copy seam sees io.Pipe (the
  gatecli capture pipes reach extraction), os.Stdout/os.Stderr method
  writes are invisible to it, a real extraction blind spot) — per-row
  substance: the CHANGELOG entries above, the AGENTS file, FEATURES.md,
  README.md, ROADMAP.md, the scripts, the tests, the 01-36 report
  §a.16/§b.1, the pilot report, the named CI runs; the reopen surface
  is the owner-gated legs and the external rows.

- `docs-gates purge` verb: collects the struck TODO_LIST rows, drafts one dated CHANGELOG bullet per row (verdict tail cut at the table pipe), gates the draft through the docs-freshness pre-flight, and writes only on SAFE — dry-run by default, exit 1 on an UNSAFE gate, exit 2 on the on-disk/anchor refusals; the manual eight-step purge ritual (strike-collect → compose → pre-flight → append → delete → battery, twice in one day on 2026-11-06) becomes one command with rails.
- Pre-commit `docs-battery` leg (the bank-sync hook pattern, same git-hooks.nix config as nolint-audit): a commit staging TODO_LIST/CHANGELOG/ROADMAP/AGENTS/FEATURES runs the whole dogfood battery BEFORE the commit lands — the 4cf0e50 ungated-train lesson is now mechanical. The safe-strike-test harness grew the --battery legs (a fake docs-gates on PATH proves the stub is invoked; without it the go-run fallback fails loudly, never silently skips), and the audit-all benchmark family gained the go-appkit corpus shape (12×150, the pilot ratchet shape) beside the CV cliff.
- Sub-10ms durations render at honest microsecond precision: `<1µs` below a microsecond, exact µs to 1ms, 100µs steps to 10ms — the audit-all estimate stays legible as a cost signal where the old `<10ms` bucket was honest but useless (`est ~105µs` over the fixture corpus; parity goldens re-pinned to the deterministic value, matrix/heartbeat lines unchanged).

- TODO_LIST purge (2026-11-06): Verify the remaining 15 of 18 extracted sites against source, or record the context-trust explicitly — done at clean-build re-extraction (2026-11-06): the corpus grew to 26 sites / 34 locations by HEAD f0e9ca5; ALL verified at their exact source lines, 0 drift — no context-trust needed

### Fixed

- `skip_gates` validation: a typo'd gate name used to be a silent no-op
  (the battery matches via `slices.Contains` and never notices); it now
  exits 2 naming the unknown entry and the five valid gates. Empty
  entries refuse the same way. The battery's matrix names ride the new
  `config.Gate*` constants, so the vocabulary cannot drift. Also fixed
  `annotate_max` missing from the known-keys list, which made every repo
  pinning it get a spurious "unknown config key" warning.
- docs-cadence purge counter blind to dated DONE cells: a status cell
  had to exactly equal `✅ \`DONE\``/`DONE` to count, so the dated strike
  shape (`✅ DONE 2026-11-04`) landed by the execution sessions counted
  as 0 — 25 struck rows sat under a 20 threshold the gate could never
  trip. The counter now accepts any cell starting with a DONE marker
  (prose DONE still never occupies a whole cell); found by the evening
  docs-health pass when the ritual said purge and the gate said healthy.

## [v0.1.1] - 2026-11-04

### Added

- `annotate_max` adoption ratchet (docs-annotate gate + `--annotate-max=N`
  CLI + battery pass-through): tolerates up to N findings green-but-named,
  REGRESSION past the pin. Born from the pilot rollouts (crm: 134
  pre-doctrine strike findings; go-appkit: 255); the strict default
  preserves the pre-extraction behavior byte-for-byte (parity re-verified
  over the source corpus after the change).
- BuildFlow provider: `pkg/provider` as its own go module (go-finding
  v1.15.0 + toolsdk v1.16.0 — the root module stays stdlib-only),
  blank-import self-registration via `toolsdk.Register`; Detect exec's the
  battery from PATH and parses the verdict matrix into one finding per
  red gate; read-only by contract (Repair nil). Released as the nested
  module tag `pkg/provider/v0.1.1`.
- Pilot rollouts seeded: crm + go-appkit carry `.docs-gates.json` with
  audit_max / annotate_max / cadence bars at their measured debt; both run
  5/5 PASS.

## [v0.1.0] - 2026-11-03

### Added

- Extraction train: the five docs gates (freshness, annotate, routing,
  cadence, strike) ported from the source fleet's `pbx-tools` package,
  import paths rewritten, per-package config plumbing (`Settings`
  projections with zero-value fallbacks to the historical constants).
- `.docs-gates.json` config schema (JSON, stdlib-only): report dir/glob,
  living docs, annotate extras, rule-F toggle + extensions, the
  distinctive-token bar, the audit ratchet, cadence thresholds, TODO file,
  per-gate skips. Unknown keys warn; malformed/invalid values exit 2.
- Battery runner `docs-gates run`: five gates as one independent verdict
  matrix, `skip_gates` + `audit_max` from repo config. Live-proven 5/5
  PASS over the source fleet's real corpus.
- Multi-verb binary `cmd/docs-gates` with per-verb `--version` under the
  legacy standalone names.
- flake.nix: buildGoModule package (vendorHash-free), five legacy-name
  wrappers, Linux-only systems, devShell (go 1.26 + golangci-lint +
  nixfmt-tree), tracked treefmt.toml.
- Fleet golangci config, brought to 0 findings (static config errors,
  named default constants, parallel tests, tagliatelle snake_case rule
  for the jq-able config schema).
- GitHub repo (public, MIT), meta registration.
