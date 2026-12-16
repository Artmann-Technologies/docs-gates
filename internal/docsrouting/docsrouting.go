// Package docsrouting closes the non-§f blind spot of the docs-health
// ritual (ROADMAP "tooling answers", standing from the 2026-10-04 coverage
// decision): docs-freshness harvests ONLY §f sections, so live actionable
// rows sitting in next-tasks tables, checklists or other sections of
// UNARCHIVED reports are invisible to it — the SIP-gateway password
// rotation sat unrouted for three weeks despite five green freshness
// passes. This lint scans the non-§f body of every unarchived
// docs/status report for OPEN actionable rows (status markers or
// checkboxes, not struck, not skip-marked) and reports those whose tokens
// appear NOWHERE in the living docs (TODO_LIST/ROADMAP/CHANGELOG) under
// the same matched/distinctive bar the freshness gate uses — inverted:
// a row failing the bar is UNROUTED.
//
// Report-only by default (the triage-on-touch doctrine): run it in the
// docs-gates ritual, triage what it names (harvest into a living doc, or
// annotate the row resolved, or mark the line <!-- routing:skip -->).
// --strict exits 1 once the corpus is clean and the gate can be promoted.
package docsrouting

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Artmann-Technologies/docs-gates/internal/docsfreshness"
	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// SkipMarker exempts a line from routing triage — the fresh:skip sibling.
// Use ONLY for rows that look actionable but are deliberately historical.
const SkipMarker = "<!-- routing:skip -->"

var (
	// Candidate = an OPEN actionable row anywhere in the report body:
	// the 🔴 TODO / 🔵 BLOCKED status markers the reports and TODO_LIST
	// share, or an unticked checkbox. Struck (~~) rows are resolved.
	markerRe  = regexp.MustCompile(`🔴|🔵`)
	openRowRe = regexp.MustCompile(`\|\s*(TODO|BLOCKED)\s*\|`)
	// pointerRe is the corpus's own routing convention: a row citing an
	// explicit living-doc section pointer ("TODO_LIST §15 row", "ROADMAP §2") is routed
	// BY POINTER — the token bar cannot see pointers, and treating such
	// rows as unrouted flags every pointer-style verdict (the 2026-10-03
	// republish false positive, found on the first corpus run).
	pointerRe = regexp.MustCompile(`(?i)\b(?:todo(?:_list)?|roadmap|changelog)\s*§\s*\d+`)
)

// hintTokens caps the token evidence printed per gap.
const hintTokens = 3

// gapCap is the initial gaps capacity (a floor: most reports carry few
// open rows; the slice grows past it without harm).
const gapCap = 16

// rowPreviewRunes bounds the gap row preview printed by Run.
const rowPreviewRunes = 100

// Gap is one unrouted actionable row.
type Gap struct {
	Report string
	LineNo int
	Row    string
	Hint   string
}

// RoutingGaps scans every unarchived report under the configured report
// dir and returns the open non-§f actionable rows the living docs do not
// reflect.
func RoutingGaps(root string, s Settings) []Gap {
	living := docsfreshness.LivingDocsCorpus(root, s.livingDocs())

	gaps := make([]Gap, 0, gapCap)

	reports := unarchivedReports(root, s)
	sort.Strings(reports)

	for _, report := range reports {
		gaps = append(gaps, reportGaps(report, living, s.df())...)
	}

	return gaps
}

// unarchivedReports lists the report corpus (constant pattern — the glob
// cannot be malformed); RoutingGaps sorts its copy.
func unarchivedReports(root string, s Settings) []string {
	reports, _ := filepath.Glob(s.reportGlobPath(root)) //nolint:erraudit // constant pattern cannot be malformed

	return reports
}

func reportGaps(report string, living docsfreshness.Corpus, genericDF int) []Gap {
	data, err := os.ReadFile(report)
	if err != nil {
		return nil
	}

	var (
		gaps []Gap
		inF  bool
	)

	for i, line := range strings.Split(string(data), "\n") {
		switch {
		case docsfreshness.SectionFRe.MatchString(line):
			inF = true

			continue
		case docsfreshness.HeadingRe.MatchString(line):
			inF = false

			continue
		}

		if inF || !isOpenActionable(line) {
			continue
		}

		if !routed(line, living, genericDF) {
			gaps = append(gaps, Gap{
				Report: filepath.Base(report),
				LineNo: i + 1,
				Row:    strings.TrimSpace(line),
				Hint:   tokenHint(line, living),
			})
		}
	}

	return gaps
}

func isOpenActionable(line string) bool {
	if strings.Contains(line, "~~") || strings.Contains(line, SkipMarker) {
		return false
	}

	// The checklist grammar is docsfreshness.CheckboxRe: one definition so
	// freshness and routing can never disagree about a task row (#16).
	return markerRe.MatchString(line) ||
		docsfreshness.IsOpenCheckbox(line) ||
		openRowRe.MatchString(line)
}

// routed applies the freshness bar inverted: the row must share at least
// the quorum of tokens with ONE living line, one of the same-line matches
// distinctive (on fewer than genericDF living lines) — the same
// fail-closed semantics under which a harvested §f item counts as
// represented (the 2026-11-24 same-line alignment; corpus-wide overlap
// is coincidence, and a coincidence never routed anything).
func routed(row string, living docsfreshness.Corpus, genericDF int) bool {
	if pointerRe.MatchString(row) {
		return true // routed by explicit living-doc pointer (pointerRe)
	}

	toks := docsfreshness.Tokens(row)
	if len(toks) == 0 {
		return true
	}

	need := 2
	if len(toks) < need {
		need = 1
	}

	_, _, ok := living.SameLineQuorum(toks, need, genericDF)

	return ok
}

// tokenHint names the row's most useful search tokens (rare-in-living
// first) so triage is a copy-paste, not a re-read.
func tokenHint(row string, living docsfreshness.Corpus) string {
	toks := docsfreshness.Tokens(row)

	type counted struct {
		tok string
		n   int
	}

	counts := make([]counted, 0, len(toks))

	for _, tok := range toks {
		counts = append(counts, counted{tok, living.Count(tok)})
	}

	sort.SliceStable(counts, func(i, j int) bool { return counts[i].n < counts[j].n })

	parts := make([]string, 0, hintTokens)

	for _, c := range counts {
		if len(parts) == hintTokens {
			break
		}

		parts = append(parts, fmt.Sprintf("%s(%d lines)", c.tok, c.n))
	}

	return strings.Join(parts, " ")
}

// Usage is the `docs-routing --help` text — the verb's contract in one
// place, printed by the dispatcher before the parser runs. usage_test.go
// pins it against the parser's flag vocabulary.
const Usage = `docs-routing — open actionable rows outside §f must be routed to a living doc

usage: docs-routing [repo-root] [--strict]

  --strict  exit 1 on any unrouted row (default: report-only)

Scans the non-§f body of every unarchived docs/status report for OPEN
actionable rows (status markers, unticked checkboxes, TODO/BLOCKED table
cells) whose tokens appear nowhere in the living docs. Exempt one line
with <!-- routing:skip -->.

Exit codes: 0 clean/report-only, 1 drift (--strict), 2 usage error.
`

// allowedFlags is the boolean flag vocabulary Run accepts. Usage
// documents every entry; usage_test.go pins the pair together.
//
//nolint:gochecknoglobals // the fixed flag vocabulary, same class as the contract tables
var allowedFlags = []string{"--strict"}

// Run is the CLI: report-only by default, --strict fails on any gap.
// The report corpus and the living-docs list come from the repo's
// .docs-gates.json when present.
func Run(args []string) int {
	flags, root, err := gatecli.Parse(args, allowedFlags...)
	if err != nil {
		return gatecli.FatalUsage("routing", err)
	}

	cfg, err := gatecli.LoadConfig(root)
	if err != nil {
		gatecli.Errf("FATAL: %v\n", err)

		return gatecli.ExitUsage
	}

	settings := SettingsFromConfig(cfg)

	for _, report := range unarchivedReports(root, settings) {
		docsfreshness.WarnSectionFNearMiss(report)
		docsfreshness.WarnSectionFGaps(report)
	}

	gaps := RoutingGaps(root, settings)

	for _, gap := range gaps {
		gatecli.Outf("UNROUTED [%s:%d] %s\n", gap.Report, gap.LineNo, gatecli.Truncate(gap.Row, rowPreviewRunes))
		gatecli.Outf("          tokens: %s\n", gap.Hint)
	}

	verb := "report-only"
	if flags["--strict"] {
		verb = "STRICT"
	}

	gatecli.Outf("docs-routing (%s): %d unarchived report(s) scanned, %d unrouted open row(s)\n",
		verb, countUnarchived(root, settings), len(gaps))

	if flags["--strict"] && len(gaps) > 0 {
		gatecli.Errln("docs-routing --strict: DRIFT — open actionable rows outside §f sections " +
			"are not represented in TODO_LIST/ROADMAP/CHANGELOG. Harvest them, annotate them " +
			"resolved, or mark the line with <!-- routing:skip -->.")

		return gatecli.ExitFindings
	}

	return gatecli.ExitClean
}

func countUnarchived(root string, s Settings) int {
	return len(unarchivedReports(root, s))
}
