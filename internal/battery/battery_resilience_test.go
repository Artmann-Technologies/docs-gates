package battery

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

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
