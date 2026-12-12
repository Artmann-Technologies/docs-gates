package battery

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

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
