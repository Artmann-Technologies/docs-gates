package gatecli

import (
	"strings"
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
