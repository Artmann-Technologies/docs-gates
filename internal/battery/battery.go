// Package battery runs the ten doc gates as one ordered matrix — the
// extracted form of the shell battery's Go segment (scripts/docs-gates.sh
// steps 2-4 and 7-8 in pbx-artmann). Every gate runs INDEPENDENTLY and
// the run prints one verdict matrix at the end: one foreign red at step 3
// must never mask steps 4-8 (the 2026-10-30 failure class the shell
// matrix was built for). Exit contract matches the gate CLIs: 0 = all
// green, 1 = any gate red, 2 = usage/environment error.
//
// The gate set and their argv mirror the proven battery invocations
// byte-for-byte; skip_gates and audit_max come from the repo's
// .docs-gates.json (a repo config can drop a gate or pin the audit
// ratchet without touching this package).
package battery

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strconv"
	"time"

	"github.com/Artmann-Technologies/docs-gates/internal/config"
	"github.com/Artmann-Technologies/docs-gates/internal/docsagents"
	"github.com/Artmann-Technologies/docs-gates/internal/docsannotate"
	"github.com/Artmann-Technologies/docs-gates/internal/docscadence"
	"github.com/Artmann-Technologies/docs-gates/internal/docscitations"
	"github.com/Artmann-Technologies/docs-gates/internal/docsfreshness"
	"github.com/Artmann-Technologies/docs-gates/internal/docsrouting"
	"github.com/Artmann-Technologies/docs-gates/internal/docsstamps"
	"github.com/Artmann-Technologies/docs-gates/internal/docsstub"
	"github.com/Artmann-Technologies/docs-gates/internal/docsvocabulary"
	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// Verdicts the matrix prints per gate (the JSON face's `verdict` field
// carries the same words).
const (
	verdictPass = "PASS"
	verdictFail = "FAIL"
	verdictSkip = "SKIP"
)

// flagJSON is the battery's one CLI flag: the machine face. Everything
// else (thresholds, ratchets, skip list) lives in the repo config.
const flagJSON = "--json"

// gate is one battery entry: the matrix name, the gate's Run, and the
// exact argv the proven battery passes it (root first).
type gate struct {
	name string
	fn   func([]string) int
	args []string
}

// gates builds the ordered gate list for a root under cfg. The audit-all
// argv carries the config's audit_max only when it is a ratchet pin
// (>= 0); the strict default (-1) omits the flag, matching the gate's
// own CLI semantics.
func gates(root string, cfg config.Config) []gate {
	auditArgs := []string{root, "--audit-all"}
	if cfg.AuditMax >= 0 {
		auditArgs = append(auditArgs, "--audit-max="+strconv.Itoa(cfg.AuditMax))
	}

	// --verbose rides the battery's annotate invocation on purpose (issue
	// #13): a finding names a line and a rule, and the human reading the
	// matrix needs the WORDS that violated it right under the finding —
	// root-causing 26 arrow-only verdicts cost a full detour when the
	// battery printed 26 bare line references. The bare `annotate` verb
	// stays quiet: script consumers grep its one-line-per-finding shape.
	annotateArgs := []string{root, "--verbose"}
	if cfg.AnnotateMax >= 0 {
		annotateArgs = append(annotateArgs, "--annotate-max="+strconv.Itoa(cfg.AnnotateMax))
	}

	return []gate{
		{name: config.GateFreshness, fn: docsfreshness.Run, args: []string{root}},
		{name: config.GateAuditAll, fn: docsfreshness.Run, args: auditArgs},
		{name: config.GateAnnotate, fn: docsannotate.Run, args: annotateArgs},
		{name: config.GateRouting, fn: docsrouting.Run, args: []string{root, "--strict"}},
		{name: config.GateCadence, fn: docscadence.Run, args: []string{root}},
		{name: config.GateStub, fn: docsstub.Run, args: []string{root}},
		{name: config.GateCitations, fn: docscitations.Run, args: []string{root}},
		{name: config.GateStamps, fn: docsstamps.Run, args: []string{root}},
		{name: config.GateVocabulary, fn: docsvocabulary.Run, args: []string{root}},
		{name: config.GateAgents, fn: docsagents.Run, args: []string{root}},
	}
}

// Usage is the `docs-gates run --help` text — the verb's contract in one
// place, printed by the dispatcher before any gate parser runs.
const Usage = `docs-gates run — all ten doc gates as one ordered verdict matrix

usage: docs-gates run [repo-root] [--json]

Runs freshness, audit-all, annotate, routing, cadence, stub, citations,
stamps, vocabulary and agents INDEPENDENTLY: one red gate never masks
the gates behind it. Gates named in skip_gates (config) print SKIP and
stay exit-clean. The gates with an *_enforce key (stub, citations,
stamps, vocabulary, agents) ship warn-mode: findings print WARN and
stay exit-clean until their key flips. Every gate runs under the
gate_timeout_sec wall-clock cap (0 disables it). The annotate row
prints the offending line under each of its findings; the bare
annotate verb stays one line per finding for scripts.

  --json  machine face: stdout carries ONLY the verdict matrix as one
          JSON document; every human line (per-gate heartbeat, red
          gate output, the final PASS/FAIL) rides stderr

The remaining knobs (skip_gates, audit_max, annotate_max,
gate_timeout_sec, thresholds) live in the repo's .docs-gates.json — a
repo without one gets the fleet defaults, zero config needed.

Exit codes: 0 all green, 1 any gate FAIL, 2 usage/config error.
`

// Run is the CLI entry for `docs-gates run` (repo-root positional plus
// the --json machine face; every other knob lives in the repo config).
func Run(args []string) int {
	flags, root, err := gatecli.Parse(args, flagJSON)
	if err != nil {
		return gatecli.FatalUsage("run", err)
	}

	cfg, err := gatecli.LoadConfig(root)
	if err != nil {
		gatecli.Errf("FATAL: %v\n", err)

		return gatecli.ExitUsage
	}

	// result rows flow through the package-level runGates/renderMatrix
	// pair so the timeout discrimination test can plant a wedged gate
	// without going through the real gate list.
	results := runGates(gates(root, cfg), cfg.SkipGates, time.Duration(cfg.GateTimeoutSec)*time.Second, flags[flagJSON])

	if flags[flagJSON] {
		return renderJSON(results, root)
	}

	if renderMatrix(results) {
		gatecli.Errln("docs-gates: FAIL — the matrix above names the red gates")
		// The strike ritual's row-safety tool is one directory away in the
		// docs-gates repo but undiscoverable from a red battery (15-52
		// report §f.43): row-number strikes corrupted a ledger once, and
		// the safe path never advertised itself at the moment of need.
		gatecli.Errln(
			"docs-gates: striking rows to green a gate? scripts/safe-strike.sh in the docs-gates repo is the safe path (unique text anchors, cell-bounded rewrites)",
		)

		return gatecli.ExitFindings
	}

	gatecli.Outln("docs-gates: PASS — all doc gates green")

	return gatecli.ExitClean
}

// result is one gate's outcome for the verdict matrix; a timedOut row
// renders as FAIL (rc=timeout) — an expired wedge counts as a finding,
// never a hang of the whole battery. The captured streams ride the row
// so the --json face can embed them verbatim.
type result struct {
	name     string
	code     int
	skip     bool
	timedOut bool
	panicked bool
	duration time.Duration
	stdout   string
	stderr   string
}

// runGates executes the gate list INDEPENDENTLY under one per-gate
// wall-clock cap: a gate that exceeds it is abandoned (the gate cannot
// be killed — see gatecli.CaptureOutputWithTimeout) and its row fails
// while the battery moves on, so one wedged gate can never mask the
// gates behind it (the 2026-10-30 failure class, now also bounded in
// time). A timeout <= 0 never fires — the config opt-out.
//
// jsonMode is the machine face: stdout stays reserved for the final JSON
// document, so every progress line (heartbeat, red-gate output, matrix)
// detours to stderr and the captured streams ride the result rows.
func runGates(list []gate, skipGates []string, timeout time.Duration, jsonMode bool) []result {
	results := make([]result, 0, len(list))

	for _, g := range list {
		if slices.Contains(skipGates, g.name) {
			results = append(results, result{name: g.name, code: gatecli.ExitClean, skip: true})

			continue
		}

		progress, warnLive := gatecli.Outf, gatecli.Livef
		if jsonMode {
			// The watchdog goroutine fires MID-CAPTURE; its writes must go
			// through the real-stream snapshots (LiveErrf), never the
			// swapped globals — reading those from the goroutine races the
			// swap and would park the warning inside the gate's own buffer.
			progress, warnLive = gatecli.Errf, gatecli.LiveErrf
		}

		progress("docs-gates: gate %s ...\n", g.name)

		stopWatchdog := startHalfBudgetWatchdog(g.name, timeout, warnLive)

		start := time.Now()

		panicked := false

		out, timedOut := gatecli.CaptureOutputWithTimeout(func() int {
			// The panic guard: one gate's panic must never crash the
			// battery process (a goroutine panic otherwise kills it with
			// no matrix at all). The recovered panic becomes a FAIL row
			// naming the gate, and the gates behind it still run.
			defer func() {
				if r := recover(); r != nil {
					gatecli.Errf("docs-gates: gate %s PANICKED: %v\n", g.name, r)

					panicked = true
				}
			}()

			return g.fn(g.args)
		}, timeout)

		if panicked {
			out.Code = gatecli.ExitFindings
		}

		elapsed := time.Since(start)

		stopWatchdog()

		row := result{
			name:     g.name,
			code:     out.Code,
			duration: elapsed,
			stdout:   out.Stdout,
			stderr:   out.Stderr,
			panicked: panicked,
		}

		switch {
		case panicked:
			gatecli.Errf("%s", out.Stdout)
			gatecli.Errf("%s", out.Stderr)
			progress("docs-gates: gate %s done in %s (panic)\n", g.name, gatecli.FormatDuration(elapsed))
		case timedOut:
			row.code, row.timedOut = gatecli.ExitFindings, true

			gatecli.Errf("docs-gates: gate %s TIMED OUT after %s (cap %s) — row fails, battery continues\n",
				g.name, gatecli.FormatDuration(elapsed), gatecli.FormatDuration(timeout))
			progress("docs-gates: gate %s abandoned after %s (timeout)\n",
				g.name, gatecli.FormatDuration(elapsed))
		case out.Code == gatecli.ExitClean:
			if !jsonMode {
				gatecli.Outf("%s", out.Stdout)
			}

			progress("docs-gates: gate %s done in %s\n", g.name, gatecli.FormatDuration(elapsed))
		default:
			gatecli.Errf("docs-gates: gate %s FAILED (rc=%d):\n", g.name, out.Code)
			gatecli.Errf("%s", out.Stdout)
			gatecli.Errf("%s", out.Stderr)
			progress("docs-gates: gate %s done in %s\n", g.name, gatecli.FormatDuration(elapsed))
		}

		results = append(results, row)
	}

	return results
}

// batteryReport is the --json machine face: one document describing the
// whole matrix, shaped for the consumers that exec this binary (the
// BuildFlow provider parses it instead of scanning human matrix rows).
// Snake_case json tags are pinned by the tagliatelle lint rule.
type batteryReport struct {
	Root  string       `json:"root"`
	Pass  bool         `json:"pass"`
	Gates []gateReport `json:"gates"`
}

// gateReport is one matrix row's machine face. Verdict carries the same
// words the human matrix prints; Stdout/Stderr embed the gate's captured
// streams verbatim so a red gate's findings travel with the document.
type gateReport struct {
	Name       string `json:"name"`
	Verdict    string `json:"verdict"`
	ExitCode   int    `json:"exit_code"`
	Skipped    bool   `json:"skipped"`
	TimedOut   bool   `json:"timed_out"`
	Panicked   bool   `json:"panicked"`
	DurationMS int64  `json:"duration_ms"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
}

// renderJSON prints the machine face: stdout carries ONLY the JSON
// document (the human matrix and the final PASS/FAIL line ride stderr),
// and the exit contract is unchanged. The verdict arithmetic is the
// human matrix's, read from the same rows.
func renderJSON(results []result, root string) int {
	report := batteryReport{Root: root, Gates: make([]gateReport, 0, len(results))}

	failed := false

	for _, row := range results {
		verdict := verdictFail

		switch {
		case row.skip:
			verdict = verdictSkip
		case !row.timedOut && row.code == gatecli.ExitClean:
			verdict = verdictPass
		default:
			failed = true
		}

		report.Gates = append(report.Gates, gateReport{
			Name:       row.name,
			Verdict:    verdict,
			ExitCode:   row.code,
			Skipped:    row.skip,
			TimedOut:   row.timedOut,
			Panicked:   row.panicked,
			DurationMS: row.duration.Milliseconds(),
			Stdout:     row.stdout,
			Stderr:     row.stderr,
		})
	}

	report.Pass = !failed

	doc, err := json.Marshal(report, jsontext.WithIndentPrefix(""), jsontext.WithIndent("  "))
	if err != nil {
		gatecli.Errf("FATAL: rendering the JSON matrix: %v\n", err)

		return gatecli.ExitUsage
	}

	gatecli.Outln(string(doc))

	if failed {
		gatecli.Errln("docs-gates: FAIL — the JSON matrix names the red gates")

		return gatecli.ExitFindings
	}

	gatecli.Errln("docs-gates: PASS — all doc gates green")

	return gatecli.ExitClean
}

// renderMatrix prints the verdict rows and reports whether any gate
// failed (skip rows never count).
func renderMatrix(results []result) bool {
	gatecli.Outln("docs-gates: verdict matrix")

	failed := false

	for _, r := range results {
		switch {
		case r.skip:
			gatecli.Outf("  %s  %s (skip_gates)\n", verdictSkip, r.name)
		case r.panicked:
			gatecli.Outf("  %s  %s (in %s, panic)\n", verdictFail, r.name, gatecli.FormatDuration(r.duration))

			failed = true
		case r.timedOut:
			gatecli.Outf("  %s  %s (in %s, rc=timeout)\n", verdictFail, r.name, gatecli.FormatDuration(r.duration))

			failed = true
		case r.code == gatecli.ExitClean:
			gatecli.Outf("  %s  %s (in %s)\n", verdictPass, r.name, gatecli.FormatDuration(r.duration))
		default:
			gatecli.Outf("  %s  %s (in %s, rc=%d)\n", verdictFail, r.name, gatecli.FormatDuration(r.duration), r.code)

			failed = true
		}
	}

	return failed
}
