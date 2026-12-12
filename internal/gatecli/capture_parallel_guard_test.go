package gatecli

import (
	"testing"
)

const (
	// captureFixtureModule is the module path of the synthetic module.
	captureFixtureModule = "m"

	// captureFixturePackage is the synthetic package that owns the capture helpers.
	captureFixturePackage = "cap"

	// captureFixtureSubject is the synthetic package under test.
	captureFixtureSubject = "und"

	// captureFixtureTestFile is the test file of the package under test.
	captureFixtureTestFile = "und_test.go"

	// captureHelperCount is how many capture helpers the gatecli package
	// declares today.
	captureHelperCount = 2

	// captureFixtureHeader opens the package under test with its imports.
	captureFixtureHeader = `package und

import (
	"testing"

	"m/cap"
)

`

	// captureFixtureHelpers stands in for the gatecli capture helpers.
	captureFixtureHelpers = `package cap

// CaptureOutput stands in for the process-global capture.
func CaptureOutput(fn func() int) int {
	return fn()
}

// CaptureOutputWithTimeout stands in for the timeout variant.
func CaptureOutputWithTimeout(fn func() int) int {
	return CaptureOutput(fn)
}

// Unrelated never captures.
func Unrelated() {}
`
)

// TestNoParallelTestReachesCaptureOutput is the static half of the
// CaptureOutput contract. The helper swaps process-global streams, so a
// test that calls t.Parallel() on any path to it races every other capture
// in the suite, and the race detector sees that only while two captures
// happen to overlap: internal/docspurge shipped four such tests for two
// weeks before CI caught one. This guard reads the call graph instead, so
// a parallel test is a finding whether or not it ever overlapped.
//
// The graph is name-based, without type checking: it follows unqualified
// calls, calls through an import and methods of the caller's own package.
// A call through a func-typed value or a method of another package is not
// followed.
func TestNoParallelTestReachesCaptureOutput(t *testing.T) {
	t.Parallel()

	graph := scanCaptureModule(captureModuleRoot)

	for _, problem := range graph.problems {
		t.Errorf("capture guard could not read the module: %s", problem)
	}

	if graph.fileCount < captureMinFiles {
		t.Errorf("capture guard parsed %d Go files under %s, want at least %d: it read the wrong directory",
			graph.fileCount, captureModuleRoot, captureMinFiles)
	}

	summary := graph.summarize()

	switch {
	case summary.captureHelpers != captureHelperCount:
		t.Errorf("capture guard found %d capture helpers, want %d: one was renamed or moved and the guard is blind",
			summary.captureHelpers, captureHelperCount)
	case summary.parallelTests == 0:
		t.Errorf("capture guard recognised no parallel test: t.Parallel() detection is blind")
	case summary.capturingTests == 0:
		t.Errorf("capture guard recognised no test reaching a capture helper: the call graph is unlinked")
	}

	violations := graph.parallelCaptureViolations()

	for _, violation := range violations {
		t.Errorf("%s; drop t.Parallel() there and mark the test with a //nolint:paralleltest directive, "+
			"as the CaptureOutput doc comment demands", captureViolationLine(violation))
	}
}
