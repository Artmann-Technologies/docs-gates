package gatecli

import (
	"strings"
	"testing"
)

// TestCaptureGuardDiscriminatesParallelCapturePaths pins the guard on a
// synthetic module: every shape that must be flagged and every neighbouring
// shape that must stay clean. Each want entry is a call chain.
func TestCaptureGuardDiscriminatesParallelCapturePaths(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		body  string
		extra []captureSource
		want  []string
	}{
		{
			name: "parallel test calling the helper directly",
			body: `func TestDirect(t *testing.T) {
	t.Parallel()

	cap.CaptureOutput(func() int { return 0 })
}
`,
			want: []string{"TestDirect -> cap.CaptureOutput"},
		},
		{
			name: "parallel test calling the timeout helper",
			body: `func TestTimeout(t *testing.T) {
	t.Parallel()

	_ = cap.CaptureOutputWithTimeout(func() int { return 0 })
}
`,
			want: []string{"TestTimeout -> cap.CaptureOutputWithTimeout"},
		},
		{
			name: "sequential capture beside a parallel pure test",
			body: `func TestSequentialCapture(t *testing.T) {
	cap.CaptureOutput(func() int { return 0 })
}

func TestParallelPure(t *testing.T) {
	t.Parallel()
}
`,
		},
		{
			name: "parallel test through a same-package helper",
			body: `func TestViaHelper(t *testing.T) {
	t.Parallel()

	run(t)
}

func run(t *testing.T) {
	t.Helper()

	cap.CaptureOutput(func() int { return 0 })
}
`,
			want: []string{"TestViaHelper -> run -> cap.CaptureOutput"},
		},
		{
			name: "sequential test through the same helper stays clean",
			body: `func TestSequentialHelper(t *testing.T) {
	run(t)
}

func run(t *testing.T) {
	t.Helper()

	cap.CaptureOutput(func() int { return 0 })
}
`,
		},
		{
			name: "parallel test through another package's function",
			body: `package und

import (
	"testing"

	"m/mid"
)

func TestViaPackage(t *testing.T) {
	t.Parallel()

	mid.Do()
}
`,
			extra: []captureSource{{
				pkg:  "mid",
				file: "mid.go",
				src: `package mid

import "m/cap"

// Do captures for its caller.
func Do() {
	cap.CaptureOutput(func() int { return 0 })
}
`,
			}},
			want: []string{"TestViaPackage -> mid.Do -> cap.CaptureOutput"},
		},
		{
			name: "parallel subtest inside a sequential test",
			body: `func TestParent(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		t.Parallel()

		cap.CaptureOutput(func() int { return 0 })
	})
}
`,
			want: []string{"TestParent -> cap.CaptureOutput"},
		},
		{
			name: "parallel test through a package-level variable function",
			body: `var capture = func() int {
	return cap.CaptureOutput(func() int { return 0 })
}

func TestViaVariable(t *testing.T) {
	t.Parallel()

	_ = capture()
}
`,
			want: []string{"TestViaVariable -> capture -> cap.CaptureOutput"},
		},
		{
			name: "parallel test through a method two hops away",
			body: `type harness struct{}

func (h *harness) run() {
	h.grab()
}

func (h *harness) grab() {
	cap.CaptureOutput(func() int { return 0 })
}

func TestViaMethod(t *testing.T) {
	t.Parallel()

	h := &harness{}
	h.run()
}
`,
			want: []string{"TestViaMethod -> run -> grab -> cap.CaptureOutput"},
		},
		{
			name: "parallel test calling a clean function of the helper's package",
			body: `func TestCleanImportCall(t *testing.T) {
	t.Parallel()

	cap.Unrelated()
}
`,
		},
		{
			name: "a parallel test's t.Run is not read as a package-level Run",
			body: `func Run() int {
	return cap.CaptureOutput(func() int { return 0 })
}

func TestParallelSubtests(t *testing.T) {
	t.Parallel()

	t.Run("sub", func(t *testing.T) {
		t.Parallel()
	})
}
`,
		},
		{
			name: "parallel test calling that package-level Run",
			body: `func Run() int {
	return cap.CaptureOutput(func() int { return 0 })
}

func TestCallsRun(t *testing.T) {
	t.Parallel()

	_ = Run()
}
`,
			want: []string{"TestCallsRun -> Run -> cap.CaptureOutput"},
		},
		{
			name: "a non-testing Parallel method does not make a test parallel",
			body: `type pool struct{}

func (p *pool) Parallel() {}

func TestPool(t *testing.T) {
	p := &pool{}
	p.Parallel()

	cap.CaptureOutput(func() int { return 0 })
}
`,
		},
		{
			name: "an aliased import still resolves",
			body: `package und

import (
	grabber "m/cap"
	"testing"
)

func TestViaAlias(t *testing.T) {
	t.Parallel()

	grabber.CaptureOutput(func() int { return 0 })
}
`,
			want: []string{"TestViaAlias -> cap.CaptureOutput"},
		},
		{
			name: "an import without alias follows the package clause",
			body: `package und

import (
	"testing"

	"m/renamed"
)

func TestViaClause(t *testing.T) {
	t.Parallel()

	renamed.Grab()
}
`,
			extra: []captureSource{{
				pkg:  "renamed",
				file: "renamed.go",
				src: `package renamed

import "m/cap"

// Grab captures for its caller.
func Grab() {
	cap.CaptureOutput(func() int { return 0 })
}
`,
			}},
			want: []string{"TestViaClause -> renamed.Grab -> cap.CaptureOutput"},
		},
		{
			name: "an external test package is linked to the package it tests",
			body: `package und_test

import (
	"testing"

	"m/und"
)

func TestExternal(t *testing.T) {
	t.Parallel()

	und.Run()
}
`,
			extra: []captureSource{{
				pkg:  "und",
				file: "und.go",
				src: `package und

import "m/cap"

// Run captures for its caller.
func Run() {
	cap.CaptureOutput(func() int { return 0 })
}
`,
			}},
			want: []string{"TestExternal -> und.Run -> cap.CaptureOutput"},
		},
		{
			name: "a benchmark calling b.Parallel is flagged too",
			body: `func BenchmarkCaptures(b *testing.B) {
	b.Parallel()

	cap.CaptureOutput(func() int { return 0 })
}
`,
			want: []string{"BenchmarkCaptures calls t.Parallel()"},
		},
		{
			name: "two parallel tests are both reported",
			body: `func TestFirst(t *testing.T) {
	t.Parallel()

	cap.CaptureOutput(func() int { return 0 })
}

func TestSecond(t *testing.T) {
	t.Parallel()

	cap.CaptureOutput(func() int { return 0 })
}
`,
			want: []string{"TestFirst -> cap.CaptureOutput", "TestSecond -> cap.CaptureOutput"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			graph := captureFixture(t, append(tc.extra, captureFixtureTest(tc.body))...)
			got := graph.parallelCaptureViolations()

			if len(got) != len(tc.want) {
				t.Fatalf("got %d violation(s), want %d:\n%s", len(got), len(tc.want), captureViolationLines(got))
			}

			for index, want := range tc.want {
				if line := captureViolationLine(got[index]); !strings.Contains(line, want) {
					t.Errorf("violation = %q, want it to contain %q", line, want)
				}
			}
		})
	}
}

// captureFixture links the synthetic module of one table case: the helper
// package plus the files the case brings.
func captureFixture(t *testing.T, files ...captureSource) *captureGraph {
	t.Helper()

	helper := captureSource{pkg: captureFixturePackage, file: "cap.go", src: captureFixtureHelpers}
	graph := parseCaptureSources(append([]captureSource{helper}, files...))

	if len(graph.problems) > 0 {
		t.Fatalf("the synthetic module does not parse: %s", strings.Join(graph.problems, "; "))
	}

	return graph
}

// captureFixtureTest is the test file of the package under test. A body
// without a package clause is opened with the standard import block.
func captureFixtureTest(body string) captureSource {
	if !strings.HasPrefix(body, "package ") {
		body = captureFixtureHeader + body
	}

	return captureSource{pkg: captureFixtureSubject, file: captureFixtureTestFile, src: body}
}

// captureViolationLines renders every violation of a list, one per line.
func captureViolationLines(violations []captureViolation) string {
	lines := make([]string, 0, len(violations))

	for _, violation := range violations {
		lines = append(lines, captureViolationLine(violation))
	}

	return strings.Join(lines, "\n")
}
