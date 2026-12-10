package battery

import (
	"context"
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Artmann-Technologies/docs-gates/internal/config"
	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// writeRoot stages the minimal corpus every gate tolerates: the three
// living docs (no actionable rows, no inline code) and no status reports
// (freshness degrades to clean, cadence reads an empty TODO list).
func writeRoot(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	for _, name := range []string{"TODO_LIST.md", "ROADMAP.md", "CHANGELOG.md"} {
		body := "# " + strings.TrimSuffix(name, ".md") + "\n"
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

// CaptureOutput is a process-global stdout swap: the battery tests must
// never run in parallel with anything that prints.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunAllGreen(t *testing.T) {
	root := writeRoot(t)

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{root})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("minimal corpus must be green, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	for _, gateName := range []string{"freshness", "audit-all", "annotate", "routing", "cadence"} {
		if !strings.Contains(out.Stdout, verdictPass+"  "+gateName) {
			t.Fatalf("matrix misses PASS %s: %s", gateName, out.Stdout)
		}
	}

	if !strings.Contains(out.Stdout, "docs-gates: PASS") {
		t.Fatalf("green run must end PASS: %s", out.Stdout)
	}
}

// One red gate must fail the battery AND leave the later gates run —
// the matrix shows every verdict, never a first-failure abort.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunRedGateFailsBatteryKeepsMatrix(t *testing.T) {
	root := writeRoot(t)

	var struck strings.Builder
	for range 21 { // one over the shipped cadence threshold
		struck.WriteString("| ~~task~~ done (evidence) | ✅ `DONE` | P1 | 5m | ev |\n")
	}

	body := "# TODO\n\n" + struck.String()
	if err := os.WriteFile(filepath.Join(root, "TODO_LIST.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{root})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("over-threshold cadence must fail the battery, got rc %d", out.Code)
	}

	if !strings.Contains(out.Stdout, verdictFail+"  cadence") {
		t.Fatalf("matrix must name cadence FAIL: %s", out.Stdout)
	}

	// cadence is the LAST gate; the four earlier gates must still be PASS.
	for _, gateName := range []string{"freshness", "audit-all", "annotate", "routing"} {
		if !strings.Contains(out.Stdout, verdictPass+"  "+gateName) {
			t.Fatalf("matrix must keep %s PASS past the red gate: %s", gateName, out.Stdout)
		}
	}
}

// skip_gates drops a gate from the matrix and its verdict from the exit
// code: the same over-threshold cadence corpus stays green when the repo
// config skips the gate.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunSkipGates(t *testing.T) {
	root := writeRoot(t)

	var struck strings.Builder
	for range 21 {
		struck.WriteString("| ~~task~~ done (evidence) | ✅ `DONE` | P1 | 5m | ev |\n")
	}

	body := "# TODO\n\n" + struck.String()
	if err := os.WriteFile(filepath.Join(root, "TODO_LIST.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := `{"skip_gates": ["cadence"]}`
	if err := os.WriteFile(filepath.Join(root, config.FileName), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{root})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("skipped red gate must not fail the battery, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	if !strings.Contains(out.Stdout, verdictSkip+"  cadence") {
		t.Fatalf("matrix must show cadence SKIP: %s", out.Stdout)
	}
}

// The audit ratchet rides the config pin: one unharvested historical item
// is DRIFT under the strict default and a tolerated RATCHET under
// audit_max=1. The fixture needs a NEWER clean report too — the freshness
// gate checks only the newest report (strictly, no ratchet), so the
// unharvested item must sit in an older file for the ratchet to be the
// deciding arm, and both dates stay recent so the cadence age arm stays
// out of the way.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunAuditMaxFromConfig(t *testing.T) {
	today := time.Now().Format("2006-01-02")

	buildRoot := func(t *testing.T, cfg string) string {
		t.Helper()

		root := writeRoot(t)

		if err := os.WriteFile(filepath.Join(root, config.FileName), []byte(cfg), 0o644); err != nil {
			t.Fatal(err)
		}

		dir := filepath.Join(root, "docs", "status")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		old := "# report\n\n## f) open items\n\n1. the zephyr-quartz widget needs a home\n"
		if err := os.WriteFile(filepath.Join(dir, today+"_00-00_old.md"), []byte(old), 0o644); err != nil {
			t.Fatal(err)
		}

		newest := "# report\n\ndrained.\n"
		if err := os.WriteFile(filepath.Join(dir, today+"_23-00_new.md"), []byte(newest), 0o644); err != nil {
			t.Fatal(err)
		}

		return root
	}

	strict := buildRoot(t, "{}")

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{strict})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("strict audit with an unharvested item must fail, got rc %d; stdout: %s", out.Code, out.Stdout)
	}

	ratcheted := buildRoot(t, `{"audit_max": 1}`)

	out = gatecli.CaptureOutput(func() int {
		return Run([]string{ratcheted})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("audit_max=1 must tolerate one item, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	if !strings.Contains(out.Stdout, "RATCHET") {
		t.Fatalf("tolerated audit-all must print RATCHET: %s", out.Stdout)
	}
}

// The audit-all leg must attribute its UNHARVESTED findings the same way
// the newest-report leg does: each matched token with its DF and the
// living-docs lines carrying it, so a red replay names WHERE the anchors
// live instead of bare tokens. A red gate's output rides the battery's
// stderr (rc=1 forward), so the assertions read Stderr.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunAuditAllAttributions(t *testing.T) {
	today := time.Now().Format("2006-01-02")

	root := writeRoot(t)

	body := "# TODO\n\nthe widget budget note lives here\n"
	if err := os.WriteFile(filepath.Join(root, "TODO_LIST.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(root, "docs", "status")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	old := "# report\n\n## f) open items\n\n1. the zephyr-quartz widget needs a home\n"
	if err := os.WriteFile(filepath.Join(dir, today+"_00-00_old.md"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	newest := "# report\n\ndrained.\n"
	if err := os.WriteFile(filepath.Join(dir, today+"_23-00_new.md"), []byte(newest), 0o644); err != nil {
		t.Fatal(err)
	}

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{root})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("strict audit with an unharvested item must fail, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	for _, want := range []string{
		"UNHARVESTED [" + today + "_00-00_old.md]",
		"matched: widget (DF 1)",
		"line: the widget budget note lives here",
	} {
		if !strings.Contains(out.Stderr, want) {
			t.Fatalf("audit-all attributions missing %q; stderr: %s", want, out.Stderr)
		}
	}
}

// annotateSnippet is the struck item of issue #13's repro: a strike whose
// verdict carries no marker word, so annotate reports A/evidence for it.
// Only the reader who sees this LINE can repair the finding.
const annotateSnippet = "    1. ~~First item awaiting disposition.~~ → TODO_LIST row 99\n"

// annotateFindingTail is the finding line's end joined to the snippet
// that must directly follow it: asserting the two as ONE string proves
// the battery prints the struck line UNDER its finding.
const annotateFindingTail = "struck item with no verdict marker\n" + annotateSnippet

// annotateFindingRoot stages writeRoot plus one report whose §f carries
// annotateSnippet's struck item under cfg.
func annotateFindingRoot(t *testing.T, cfg string) string {
	t.Helper()

	root := writeRoot(t)

	if err := os.WriteFile(filepath.Join(root, config.FileName), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(root, "docs", "status")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	report := "# Report\n\n## f) Next\n" + annotateSnippet
	if err := os.WriteFile(
		filepath.Join(dir, time.Now().Format("2006-01-02")+"_00-00_fixture.md"),
		[]byte(report), 0o644,
	); err != nil {
		t.Fatal(err)
	}

	return root
}

//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunAnnotateFindingCarriesItsLine(t *testing.T) {
	strict := annotateFindingRoot(t, `{}`)

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{strict})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("a strict annotate finding must fail the battery, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	if !strings.Contains(out.Stderr, "A/evidence: docs/status/") || !strings.Contains(out.Stderr, annotateFindingTail) {
		t.Fatalf("a red annotate row must print the struck line UNDER its finding on stderr; stderr: %s", out.Stderr)
	}

	pinned := annotateFindingRoot(t, `{"annotate_max": 1}`)

	out = gatecli.CaptureOutput(func() int {
		return Run([]string{pinned})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("annotate_max=1 must keep the battery green, got rc %d; stderr: %s", out.Code, out.Stderr)
	}

	if !strings.Contains(out.Stdout, "A/evidence: docs/status/") || !strings.Contains(out.Stdout, annotateFindingTail) {
		t.Fatalf(
			"a ratcheted annotate row must print the struck line UNDER its finding on stdout; stdout: %s",
			out.Stdout,
		)
	}

	out = gatecli.CaptureOutput(func() int {
		return Run([]string{pinned, flagJSON})
	})

	var report batteryReport

	if err := json.Unmarshal([]byte(out.Stdout), &report); err != nil {
		t.Fatalf("stdout must be one JSON document: %v; stdout: %s", err, out.Stdout)
	}

	var annotate gateReport

	for _, row := range report.Gates {
		if row.Name == config.GateAnnotate {
			annotate = row
		}
	}

	if annotate.Verdict != verdictPass || !strings.Contains(annotate.Stdout, annotateFindingTail) {
		t.Fatalf("the JSON face must embed the struck line under its finding in the annotate row: %+v", annotate)
	}
}

//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunUsageErrors(t *testing.T) {
	if code := Run([]string{filepath.Join(t.TempDir(), "missing")}); code != gatecli.ExitUsage {
		t.Fatalf("missing root must be usage exit 2, got %d", code)
	}

	root := writeRoot(t)

	if code := Run([]string{root, "--bogus"}); code != gatecli.ExitUsage {
		t.Fatalf("unknown flag must be usage exit 2, got %d", code)
	}
}

// TestRunGateTimeoutBoundsTheBattery plants the true wedge class — a
// gate that blocks forever at 0% CPU (select {}, no writes) — ahead of
// a healthy gate and asserts the battery-class contract: runGates
// RETURNS (bounded wall time, no hang), the wedged row renders FAIL
// rc=timeout in the matrix, and the gate BEHIND the wedge still ran.
// The wedged goroutine stays abandoned for the rest of the test
// process; os.Exit discards it in production.
//
//nolint:paralleltest // process-global capture, serialized on purpose
func TestRunGateTimeoutBoundsTheBattery(t *testing.T) {
	wedged := gate{name: "wedge", fn: func([]string) int { select {} }, args: nil}
	ranAfterWedge := false

	after := gate{
		name: "after-wedge",
		fn: func([]string) int {
			ranAfterWedge = true

			return gatecli.ExitClean
		},
		args: nil,
	}

	start := time.Now()

	out := gatecli.CaptureOutput(func() int {
		rows := runGates([]gate{wedged, after}, nil, 50*time.Millisecond, false)

		if renderMatrix(rows) {
			return gatecli.ExitFindings
		}

		return gatecli.ExitClean
	})

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("runGates must return shortly past the cap, took %v", elapsed)
	}

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("a timed-out gate must fail the battery (exit 1), got rc %d", out.Code)
	}

	if !strings.Contains(out.Stdout, "FAIL  wedge (in ") || !strings.Contains(out.Stdout, "rc=timeout)") {
		t.Fatalf("matrix must carry FAIL wedge rc=timeout, got: %s", out.Stdout)
	}

	if !strings.Contains(out.Stderr, "gate wedge TIMED OUT") {
		t.Fatalf("the timeout must be named on stderr, got: %s", out.Stderr)
	}

	if !ranAfterWedge {
		t.Fatal("the gate behind the wedge must still run — no first-failure hang")
	}

	if !strings.Contains(out.Stdout, "PASS  after-wedge") {
		t.Fatalf("matrix must carry the post-wedge PASS row, got: %s", out.Stdout)
	}
}

// TestRunJSONFace pins the machine face: stdout carries ONLY the JSON
// document (decodable, one row per gate), every human line rides
// stderr, and the exit contract is unchanged.
//

// panicProbeEnv turns this test binary into the panic-probe subprocess:
// it plants a gate that panics ahead of a healthy gate and exits with
// the battery's own verdict arithmetic.
const panicProbeEnv = "DOCS_BATTERY_PANIC_PROBE"

// TestRunPanickingGateBecomesFailRow runs the probe in a SUBPROCESS: a
// gate that panics must become a FAIL row naming the panic, with the
// battery continuing to the gates behind it and exiting 1 — the
// pre-fix behavior crashes the whole battery process (goroutine panic,
// exit status 2, no matrix at all).
//
//nolint:paralleltest // subprocess orchestration, serialized on purpose
func TestRunPanickingGateBecomesFailRow(t *testing.T) {
	if os.Getenv(panicProbeEnv) == "1" {
		panicky := gate{name: "panic-gate", fn: func([]string) int { panic("boom: the planted panic") }, args: nil}

		after := gate{name: "after-panic", fn: func([]string) int { return gatecli.ExitClean }, args: nil}

		rows := runGates([]gate{panicky, after}, nil, 0, false)

		if renderMatrix(rows) {
			os.Exit(1)
		}

		os.Exit(0)
	}

	cmd := exec.CommandContext(
		context.Background(),
		os.Args[0],
		"-test.run=TestRunPanickingGateBecomesFailRow$",
	)

	cmd.Env = append(os.Environ(), panicProbeEnv+"=1")

	out, _ := cmd.CombinedOutput()

	// A pre-fix crash dies with the Go panic exit code (2); the guarded
	// battery exits 1 by its own verdict arithmetic.
	if code := cmd.ProcessState.ExitCode(); code == 2 {
		t.Fatalf("a panicked gate must not crash the battery:\n%s", out)
	}

	if cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("the panic row must fail the battery (exit 1), got %d\n%s", cmd.ProcessState.ExitCode(), out)
	}

	if !strings.Contains(string(out), "FAIL  panic-gate") || !strings.Contains(string(out), "panic") {
		t.Fatalf("the matrix must carry the FAIL panic row:\n%s", out)
	}

	if !strings.Contains(string(out), "PASS  after-panic") {
		t.Fatalf("the gate behind the panic must still run:\n%s", out)
	}
}
