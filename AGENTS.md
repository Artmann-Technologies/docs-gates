# AGENTS.md — docs-gates

The docs-health battery gates as one standalone stdlib-only Go binary,
extracted from the pbx-artmann deployment flake 2026-11-03. Public, MIT,
module `github.com/Artmann-Technologies/docs-gates`. **This repo
dogfoods itself:** its living docs (TODO_LIST, ROADMAP, CHANGELOG) are
the corpus its gates judge — run the battery (`go run ./cmd/docs-gates
run .`) after touching them and keep the rituals (strike landed rows,
archive old reports). Full incident narratives: `docs/agent-notes.md`.

## Layout and control flow

One binary, fourteen verbs; `cmd/docs-gates` dispatches (verb tables in `verbs.go`), everything else is
a library:

| Package                                                    | Role                                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/docs-gates`                                           | verb dispatch (run, freshness, annotate, rows, routing, cadence, stub, citations, stamps, vocabulary, agents, strike, purge, archive), verb-to-legacy-name map, help surface (`--help`/`-h`/`help [verb]`, did-you-mean), `--version` (ldflags-stamped, `"dev"` bare) |
| `internal/gatecli`                                         | exit-code constants, boolean/valued `--flag` parsing (`CutIntFlag`), the config prologue (`LoadConfig`), repo-root resolution, `Outf`/`Errf` + kin (the ONE home for unchecked `fmt.Fprint*`), `Truncate`, `CaptureOutput`, `Livef`                                   |
| `internal/battery`                                         | the `run` verb: ordered gates from config, run INDEPENDENTLY with captured output, PASS/FAIL/SKIP matrix — no first-failure abort                                                                                                                                     |
| `internal/config`                                          | `.docs-gates.json` loader: decode over `Defaults()`, unknown keys WARN, malformed/invalid exit 2                                                                                                                                                                      |
| `internal/docs{freshness,annotate,routing,cadence,strike}` | the five historical gates + docs-purge: each a `Run([]string) int` whose argv matches the historical standalone binaries, each with a `Settings` projection (zero values → historical constants)                                                                      |
| `internal/docs{stub,citations,stamps,vocabulary,agents}`   | the five content/rollout gates (2026-11-21 census + #11 + agents): glossary checksums, citation resolution, stamp age bars, FEATURES legend tokens, AGENTS.md mtime bars; warn-mode `*_enforce` knobs, same `Run`/`Settings` shape                                    |
| `internal/docsarchive`                                     | the archive verb (2026-11-23): the cadence ritual's banner + git mv for zero-open-§f reports, dry-run default, `--apply` writes, double-banner FATAL, open reports SKIP                                                                                               |
| `pkg/provider`                                             | BuildFlow toolsdk provider — a SEPARATE go module that EXECS the binary from PATH, parses `run --json` into findings (strict decode), registers via `toolsdk.Register`                                                                                                |

Control flow: `main.go` → verb's `Run(rest)` → `gatecli.Parse` →
`Settings` → gate logic → verdict lines → exit code. `--version`/`--help`
are intercepted BEFORE any gate parser; help is pinned per gate by
usage_test.go.

## Critical constraints

- **stdlib-only is the root module contract** — zero requires
  (`scripts/stack-drift-check.sh` fails CI on drift); keeps the nix
  build hermetic. Third-party deps live in a separate go module with a
  STACK.md row. JSON, not YAML, for config: stdlib contract, jq-able.
- **Exit codes: 0 clean / 1 findings / 2 usage-environment** — everything
  funnels through gatecli constants; new failure classes map onto these.
- **Zero-value Settings never reach gate logic** — projections fall back to
  the historical constants (`cmp.Or`, `OrSlice`, `> 0`); config-less repos
  behave byte-for-byte like pre-extraction.
- **The five legacy names are API** (the newer gates carry no legacy
  wrapper): flake wrappers exec `docs-gates <verb>`; each answers
  `--version` under its legacy name. Never remove a wrapper without a
  migration plan.
- **The battery runs TEN gates** (2026-11-23): freshness, audit-all,
  annotate, routing, cadence, stub, citations, stamps, vocabulary,
  agents — `KnownGates` is the whole `skip_gates` vocabulary; the JSON
  face's gate rows are generic so the provider absorbs a new row.
- **Parity is enforced**: `TestParityGolden` pins byte output of
  twenty-four invocations over `testdata/parity/`. INTENTIONAL change
  re-pins via `PARITY_UPDATE=1 go test ./internal/battery/ -run
  TestParityGolden`, then hand-diff — a golden bump is a contract change.
- **Auto-commit daemon** (~2-3 min cadence, NEVER pushes — PUSH YOUR OWN
  TRAINS): format/lint at write time, heuristic `chore: auto-commit`
  entries. Never restore/checkout files you did not author; NEVER `git
  revert HEAD` blind — explicit SHA only; pin your baseline before
  before/after diffs — HEAD moves mid-session.
- **Lint: fleet golangci config at 0 findings.** `//nolint:erraudit`
  directives are LIVE, guarded by the `nolint-audit` + `erraudit-lint`
  flake checks; golangci's unknown-nolint warning is expected.
  `erraudit lint ./... --max` green since 2026-11-12: generic-error
  returns carry typed refusal carriers (unexported struct + `newXxxError`
  - `Unwrap`; the idiomatic `error` return KEPT). Never cite a directive
    COUNT from memory — run `erraudit nolint-audit .`

## Verdict arithmetic (battery)

- Exits 1 iff ≥1 gate row FAILs; SKIP rows exit-clean; every gate always
  runs (one foreign red never masks later gates). A gate exiting 2
  INSIDE the battery is a FAIL row `(rc=2)`; findings live in the gate's
  own output. `--json`: one snake_case document on stdout, humans on
  stderr, byte-pinned by the battery-json golden — a knob means re-pin
  golden AND provider. Half the `gate_timeout_sec` budget triggers the
  watchdog line (stderr-only, informational).

## Non-obvious facts (paid for)

- **A routed arrow is a checked closure, never an exemption** (#14):
  `docsfreshness.RoutedArrow` is THE definition (bold `**→ …**` or
  `→ routed`; a prose pipeline arrow is no route); the rows gate reads
  it too. EXACT (names a living doc AND quotes a row title): the
  title decides ALONE, across every living doc (a purged or parked row
  keeps its arrows valid). LOOSE (every other arrow): passes while the
  arrow's own words point at one living row under the harvest bar,
  else the item's head meets the token bar. The two vocabularies are
  never mixed into one quorum (crm's replay: strict flagged 41 true
  routes, loose 7 arrows naming no findable row). Strike/skip win.
- **The battery always passes `--verbose` to annotate** (#13): every
  finding prints its offending line (`battery-findings` golden); the
  bare verb stays one line per finding (scripts grep `A/evidence:`).
- **Config decode errors are `*jsontext.SyntacticError`** (json/v2
  since 2026-11-29): `ByteOffset` is the offending byte's index. The
  line:column decoration matches the v2 type only; the v1 match is dead
  code that keeps `TestLoadParseRefusalNamesLineColumn` red.
- **`routed` counts as a rule-A marker** (#3): docsrouting treats a
  struck routed row as closed; markers_test pins both contracts.
- **Near-miss §f headings WARN on gate STDOUT** (#9): the canon-rejected
  `## §f` shape fires `WarnSectionFNearMiss` in freshness/audit-all/routing
  — stdout, because the battery swallows a PASS row's stderr.
- **The purge collector refuses struck rows whose status cell reads
  OPEN** (#10): `IsOpenCell`/`IsDoneCell` are the shared predicates;
  refusal = exit 2, nothing written.
- **docs-strike locates Task/Status/Evidence BY HEADER NAME** (#6):
  fleet TODO_LISTs are 4-6 column with Status first, last or absent;
  cell count must equal the table's header count.
- **The tokenizer splits tokens on `/`** (#5): a split spelling of a
  slash-joined token BINDS; path-like tokens match as segments (no
  golden moved — the parity corpus carries none).
- **`annotate_corpus`** mirrors `audit_corpus` ("all" default /
  "unarchived" drops the archived subdir) — validateCorpus guards both.
- **A dependabot bump to pkg/provider does NOT carry the flake's
  vendorHash** (PR #7 lesson): the merge train must also bump
  flake.nix's `docs-gates-provider-suite` vendorHash.
- **Pre-flight before ANY living-docs edit batch** (`docs-freshness
  --pre-flight`, stdin candidates, SAFE only, battery BEFORE the commit
  — paid twice; universe is exactly the trio; the refusal is a lowercased
  substring test, so rewrapped removed lines still collide).
- **Root `./...` never sees `pkg/provider`** — test/lint it from its own
  directory. Floors: both go 1.27; the flake pins ONE toolchain (go_1_27
  - GOTOOLCHAIN=local, one `goPkgAttr` binding — never fork).
- **gatecli.CaptureOutput is a process-global stdout swap** — its tests
  must never be t.Parallel. **Freshness = newest report only (strict);
  audit-all = whole corpus under the audit_max pin.** Ratchets are pins,
  not floors (tolerated findings print RATCHET).
- **docsstrike's target file comes from config** (`todo_file`); vars
  named `s` fail varnamelen when scope grows. **Report vocabulary is
  shared, never re-copied**: docsfreshness exports
  `LivingDocsLines`/`SectionFRe`/`HeadingRe`/`Tokens`/`Squash`/`GenericDF`.
  **ExtractItems treats any line-start `\d+[.)]` as an item boundary** —
  keep report continuation wraps away from a leading number+paren.
- **Known split brains** (2026-11-15): the marker grammar (writer renders
  `markerFor`, judge matches `markerRe`, bound by markers_test.go) and
  the docs-health binary (deleted; callers `go run`). See ADR 0001 + the
  split plan under docs/planning/.
- **The five `//art-dupl:accept` directives are the dedup baseline**
  (`-t 1`: 0 groups). The settings-projection pair is ACCEPTED —
  domain-specific Settings; a generic helper would couple gates.
- **Deliberate non-fixes**: the standing list lives in docs/agent-notes.md — never re-litigate.
- **Fleet library audit** (2026-11-23, `docs/review/libs/index.html`): no
  LarsArtmann library adopted, correctly (16 N/A, 7 barred by the root
  contract); **re-audit when** cmdguard ships a zero-dependency core.
- **`nix fmt` needs the tracked treefmt.toml.** **Darwin is deliberately absent** from flake systems (revisit on a real consumer).
- **erraudit rides the flake as a PRIVATE git+ssh master-tracking input**
  (its OWN hermetic package; rev pinned in flake.lock). Probes may
  SILENTLY SKIP where the binary is absent (CI) — prove locally;
  flake-source probes must STAGE plants (`git add -N`). The
  erraudit-rev tripwire pins every master-tracking input's rev — rules
  ARE behavior, so check on the new rev, THEN bump one input at a time.
- **Buildflow's repair phase rewrites lockfiles**: incident + recovery in docs/agent-notes.md; stale binary = doctor, rebuild.
- **NEVER override erraudit's Go-dependency inputs at the root of
  `flake.nix`** (paid 2026-11-21 to 2026-12-12). erraudit's `go-standard`
  module writes every `deps` entry into its prepared source as a
  `_local_deps/` replace line, so those inputs are part of its go-modules
  FOD bytes, not only of its eval. Two root-level
  `inputs.erraudit.inputs.<dep>.url` overrides held two deps at revs that
  differ from erraudit's own lock, and the FOD hashed `sha256-+kucVhyG…`
  against the pinned `sha256-xOh5adav…` everywhere. Repair: drop the
  override, run `nix flake update erraudit` (a bare `nix flake lock` keeps
  the old nodes and changes nothing), then compare the subtree with
  erraudit's own `flake.lock`. A green build on a host that already holds
  the expected store path proves nothing. `nixpkgs.follows` is harmless
  only while both pins carry the same `go_1_27` derivation.
- **A `nix-build` step that dies at its deadline hides every red check
  behind it.** Before trusting the step's verdict, build the checks by
  hand: `nix build --no-link --keep-going -L .#checks.x86_64-linux.<name>`
  (2026-12-11: the 10m deadline hid `erraudit-rev`, `pre-commit-check`
  and `golangci-drift`). After any `buildflow … --fix`, read
  `git diff flake.lock`: the repair phase runs a bare `nix flake update`,
  which can move nixpkgs and open `golangci-drift`.
- **`buildGoModule`'s default checkPhase tests the `subPackages` only**
  (found 2026-12-12): with `subPackages = [ "cmd/docs-gates" ]` the package
  build ran one package's tests and called itself the test gate. The
  package now pins its own `checkPhase` (`go test ./...`); drop that
  override and the seventeen `internal/` suites silently leave the nix
  build. Read the check log, not the rc: one `ok` line is not a suite.
- **`buildflow format` does NOT cover golangci fmt** (golines/gci) —
  finish with `nix develop -c golangci-lint fmt ./...` and re-run the
  drill. **Pre-commit stashes unstaged edits** — stage every ritual edit
  before committing. **The daemon RACES staging** (paid 11-23 ×5): it
  commits your just-written files mid-edit, so "nothing to commit"
  usually means the daemon already landed it — check `git log`, then push.
- **Annotated tags return the TAG OBJECT sha** from `git rev-parse
  <tag>`/`ls-remote` — compare commits via `<tag>^{commit}` before
  declaring a moved tag (the 11-23 false alarm).
- **`go get` on a nested module caches negative resolution** — a first
  attempt before proxy indexing poisons retries; retest with a fresh
  GOMODCACHE (paid proving pkg/provider@v0.5.0).
- **Fixed upstream, do not re-litigate**: the nix-fmt/treefmt roundtrip
  wedge (2026-11-14); BuildFlow#87 (result cache, no bypass; dprint bundle
  rides `nix build .#dprint-plugins` + BUILDFLOW_DPRINT_PLUGINS); the
  `inputs.<name>.url` false-FAIL (do not reformat flake.nix to dodge it).
- **Pre-commit legs** (`preCommitCheckFor`): nolint-audit everywhere,
  docs-battery + erraudit-rev-tripwire on flake.lock staging; the
  docs-battery leg is devShell-ONLY (the sandbox's synthetic repo makes
  verdict-hash evidence red by construction). Auto-install needs
  `core.hooksPath` unset; `.pre-commit-config.yaml` is a generated
  store symlink — never commit.
- **go1.26+ rejects mixing literals with a slice spread in one variadic
  call**: build the argv with `append`. **LSP ghost diagnostics are a
  CACHE artifact**: prove with real gates, then clear
  `~/.cache/golangci-lint-analysis` and restart.
- **Striking ledger rows by ROW NUMBER is a corruption machine**: use
  `scripts/safe-strike.sh` (unique ≥4-letter anchors, dry-run default,
  one strike per commit boundary, `--gate`/`--battery` per batch).
- **dprint-managed tables × pre-flight: judge the FORMATTED bytes against
  the PRE-edit tree** — the formatter re-aligns cells AFTER the verdict
  (paid 2026-11-14).
- **The --margins near-bar window is `[bar-2, bar)`**, counts LIVING-DOC
  LINES ONLY; the corpus-replace fixture's `generic_df: 2` is
  load-bearing twice; headings are NOT excluded. The wedge class was
  the capture-pipe deadlock (fixed by concurrent drainers;
  `gate_timeout_sec` bounds it; a new wedge = suspect a NEW park).
  Buildflow's managed `.gitignore` block swallows ANY `reports/` dir —
  after adding testdata: `git check-ignore -v` (`--no-index` for
  TRACKED files).
- **Size a foreign corpus BEFORE launching the battery** (`ls docs/status
  | wc -l`; memoized replays: one scan per DISTINCT token, hours → 49s).
  Gate verdicts are point-in-time under foreign daemons — timestamp the
  run; one run is not steady state.

- **CHANGELOG prose is a living-doc edit — pre-flight it too** (paid
  2026-11-24): raw-substring matching makes "drafting" feed `draft` and
  "routing" feed `route`; two DF-7 tokens genericized and flipped two
  passing items mid-leg. Margins-first, then dodge the substring or
  mark the verifiably-done items — the tripwire precedent, now thrice.

- **`rows` vs archived §f tables**: accepted — freshness owns that jurisdiction (notes in docs/agent-notes.md).

- **Testing**: stdlib `testing` only; gates are exercised through their
  real `Run` functions with `gatecli.CaptureOutput`, never mocked
  output. Two parity layers: byte goldens + the defaults-are-historical
  invariant. Corpus fixtures use a `{{DATE}}` token so report ages stay
  stable.

## Commands

```console
buildflow --build-mode dev                        # the quality loop (BuildFlow owns it)
nix build .#docs-gates -o /tmp/dg-result          # package; checkPhase runs go test ./...
nix develop -c go test ./...                      # root suite (provider excluded — see gotcha)
(cd pkg/provider && nix develop -c go test ./... && nix develop -c golangci-lint run ./...)  # provider's own suite + lint
nix develop -c golangci-lint run ./...            # fleet config, 0 findings expected
nix develop -c golangci-lint fmt ./...            # golines/gofumpt/gci (buildflow format does NOT cover this)
nix develop -c erraudit lint ./... --type-aware   # rc=0 expected (nolint directives live)
nix develop -c erraudit nolint-audit .            # directive staleness (also a flake check)
nix develop -c pre-commit run docs-battery --all-files  # commit-time dogfood leg (needs core.hooksPath unset)
go run ./cmd/docs-gates purge <repo-root>          # board purge (dry-run default; --apply writes)
bash scripts/check-erraudit-rev.sh                # rev tripwire (also a flake check + pre-commit leg)
nix fmt                                           # nixfmt-tree over *.nix (via treefmt.toml)
nix flake check --all-systems --no-build          # both-arch eval (all checks + the skills guards)
timeout 300 go run ./cmd/docs-gates run <repo-root>  # battery over any repo (run over THIS repo after doc edits)
go run ./cmd/docs-gates run <repo-root> --json    # the machine face: one JSON document on stdout, humans on stderr
PARITY_UPDATE=1 go test ./internal/battery/ -run TestParityGolden   # re-pin goldens after an INTENTIONAL output change
```

CI (`.github/workflows/ci.yml`, push/PR): root `go` job (build/vet/
stack-drift/tests + the audit-all cliff benchmark arm), a `provider`
job, and the `dogfood` job (battery over THIS repo every push). The
flake never runs on CI. `golangci-drift` keeps ci.yml's action version
and the nixpkgs golangci pin in one train; dependabot (grouped, weekly)
keeps action SHA pins fresh.
