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
  `→ routed`); the rows gate reads it too. EXACT (a living doc named plus
  a quoted row title): the title decides ALONE, across every living doc.
  LOOSE (every other arrow): its own words point at one living row, else
  the item's head meets the token bar; the two vocabularies never share
  a quorum. Strike/skip win. Vocabulary: docs/DOMAIN_LANGUAGE.md.
- **The battery always passes `--verbose` to annotate** (#13): every
  finding prints its offending line (`battery-findings` golden); the
  bare verb stays one line per finding (scripts grep `A/evidence:`).
- **docs-strike locates Task/Status/Evidence BY HEADER NAME** (#6):
  fleet TODO_LISTs are 4-6 column with Status first, last or absent;
  cell count must equal the table's header count.
- **A dependabot bump to pkg/provider does NOT carry the flake's
  vendorHash** (PR #7 lesson): the merge train must also bump
  flake.nix's `docs-gates-provider-suite` vendorHash.
- **Pre-flight before ANY living-docs edit batch** (`docs-freshness
  --pre-flight`, stdin candidates, SAFE only, battery BEFORE the commit
  — paid twice; universe is exactly the trio; the refusal is a lowercased
  substring test). Judge the FORMATTED bytes against the PRE-edit tree:
  dprint re-pads cells after the verdict (paid 2026-11-14).
- **Root `./...` never sees `pkg/provider`** — test/lint it from its own
  directory. Floors: both go 1.27; the flake pins ONE toolchain (go_1_27
  - GOTOOLCHAIN=local, one `goPkgAttr` binding — never fork).
- **gatecli.CaptureOutput is a process-global stdout swap** — a test
  reaching it from `t.Parallel()` fails `go test` (static guard in
  `internal/gatecli`). **Freshness = newest report only (strict);
  audit-all = whole corpus under the audit_max pin.** Ratchets are pins,
  not floors (tolerated findings print RATCHET).
- **Report vocabulary is shared, never re-copied**: docsfreshness exports
  `LivingDocsLines`/`SectionFRe`/`HeadingRe`/`Tokens`/`Squash`/`GenericDF`/
  `CheckboxRe`/`IsOpenCheckbox`; **ExtractItems opens an item on a leading
  `\d+[.)]`, a numbered table row, or a checklist row** — keep report wraps
  off a leading number+paren. A ticked row is resolved like a strike (#16).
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
  `flake.nix`**: they are baked into its go-modules FOD bytes (paid
  2026-11-21 to 2026-12-12). Repair: docs/agent-notes.md.
- **A `nix-build` step that dies at its deadline hides every red check
  behind it.** Build the checks by hand:
  `nix build --no-link --keep-going -L .#checks.x86_64-linux.<name>`; after
  any `buildflow … --fix`, read `git diff flake.lock` (a bare
  `nix flake update` runs there and can open `golangci-drift`).
- **`buildGoModule`'s default checkPhase tests the `subPackages` only**:
  the package pins its own `checkPhase` (`go test ./...`); drop it and the
  seventeen `internal/` suites silently leave the nix build.
- **`buildflow format` does NOT cover golangci fmt** (golines/gci) —
  finish with `nix develop -c golangci-lint fmt ./...`. **Pre-commit stashes
  unstaged edits** — stage every ritual edit. **The daemon RACES staging**
  (paid 11-23 ×5): "nothing to commit" usually means the daemon landed it;
  check `git log`, then push.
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
  docs-battery leg is devShell-ONLY. Auto-install needs `core.hooksPath`
  unset; `.pre-commit-config.yaml` is a generated store symlink, never commit.
- **go1.26+ rejects mixing literals with a slice spread in one variadic
  call**: build the argv with `append`. **LSP ghost diagnostics are a
  CACHE artifact**: prove with real gates, then clear
  `~/.cache/golangci-lint-analysis` and restart.
- **Striking ledger rows by ROW NUMBER is a corruption machine**: use
  `scripts/safe-strike.sh` (unique ≥4-letter anchors, dry-run default,
  one strike per commit boundary, `--gate`/`--battery` per batch). A
  scripted sweep over a report ledger needs the read-back too: compare
  each struck tail with its intended verdict (2026-12-13, agent-notes).
- **The --margins near-bar window is `[bar-2, bar)`**, counts LIVING-DOC
  LINES ONLY; the corpus-replace fixture's `generic_df: 2` is
  load-bearing twice; headings are NOT excluded. Buildflow's managed
  `.gitignore` block swallows ANY `reports/` dir — after adding testdata:
  `git check-ignore -v` (`--no-index` for TRACKED files).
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
