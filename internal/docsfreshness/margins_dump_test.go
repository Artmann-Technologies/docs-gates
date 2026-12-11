package docsfreshness

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// TestTokenMarginsExcludesClaimedItemTokens: the preFlightRoot corpus
// rides alpha-probe at DF 7 (bar 8) — but alpha-probe is the newest
// report's §f item anchor, so the exclusion (19:01 §f.39) removes it
// from the budget report: that vocabulary is claimed, freshness watches
// the item strictly. Exit stays clean.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestTokenMarginsExcludesClaimedItemTokens(t *testing.T) {
	root := preFlightRoot(t)

	captured := gatecli.CaptureOutput(func() int {
		return TokenMargins(root, DefaultSettings())
	})

	if captured.Code != gatecli.ExitClean {
		t.Fatalf("the margins report is informational and must stay clean, got %d", captured.Code)
	}

	if strings.Contains(captured.Stdout, "alpha-probe") {
		t.Fatalf("an item-claimed token must not make the budget report, stdout:\n%s", captured.Stdout)
	}
}

// TestTokenMarginsNamesUnclaimedNearBarTokens: a near-bar token the
// newest report does NOT claim keeps its budget warning — the report's
// purpose is unclaimed vocabulary one or two lines away from genericizing.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestTokenMarginsNamesUnclaimedNearBarTokens(t *testing.T) {
	root := t.TempDir()

	status := filepath.Join(root, "docs", "status")
	if err := os.MkdirAll(status, 0o755); err != nil {
		t.Fatal(err)
	}

	report := "# Report\n\n## f) Next\n\n1. the zephyr-quartz widget needs a home\n"
	if err := os.WriteFile(filepath.Join(status, "2026-09-01_00-00_BASE.md"), []byte(report), 0o644); err != nil {
		t.Fatal(err)
	}

	lines := make([]string, 0, 7)

	for i := range 7 {
		lines = append(lines, fmt.Sprintf("- quartzfill evidence number %d", i))
	}

	if err := os.WriteFile(
		filepath.Join(root, "TODO_LIST.md"),
		[]byte("# TODO\n\n"+strings.Join(lines, "\n")+"\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	captured := gatecli.CaptureOutput(func() int {
		return TokenMargins(root, DefaultSettings())
	})

	if captured.Code != gatecli.ExitClean {
		t.Fatalf("the margins report is informational and must stay clean, got %d", captured.Code)
	}

	if !strings.Contains(captured.Stdout, "quartzfill") ||
		!strings.Contains(captured.Stdout, "1 more line(s) genericize it") {
		t.Fatalf("margins must name the unclaimed DF-7 token, stdout:\n%s", captured.Stdout)
	}
}

// TestDumpItemsExtractsAndTokens: the report's §f items print with their
// tokens; an unreadable report and a report without §f are usage
// refusals naming the cause.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestDumpItemsExtractsAndTokens(t *testing.T) {
	dir := t.TempDir()

	report := filepath.Join(dir, "2026-11-01_00-00_X.md")
	body := "# X\n\n## f) open items\n\n1. the qxvorlag spindle reconciliation needs a pass\n"

	if err := os.WriteFile(report, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := gatecli.CaptureOutput(func() int {
		return DumpItems(report, DefaultSettings())
	})

	if captured.Code != gatecli.ExitClean {
		t.Fatalf("dump-items over a §f report must stay clean, got %d", captured.Code)
	}

	for _, want := range []string{"1 open item(s)", "qxvorlag spindle reconciliation", "tokens: [qxvorlag"} {
		if !strings.Contains(captured.Stdout, want) {
			t.Fatalf("dump-items output must contain %q, stdout:\n%s", want, captured.Stdout)
		}
	}

	if rc := DumpItems(filepath.Join(dir, "nope.md"), DefaultSettings()); rc != gatecli.ExitUsage {
		t.Fatalf("an unreadable report must exit usage, got %d", rc)
	}

	empty := filepath.Join(dir, "2026-11-02_00-00_empty.md")
	if err := os.WriteFile(empty, []byte("# no section here\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	captured = gatecli.CaptureOutput(func() int {
		return DumpItems(empty, DefaultSettings())
	})

	if captured.Code != gatecli.ExitUsage {
		t.Fatalf("a report without §f must exit usage, got %d", captured.Code)
	}

	if !strings.Contains(captured.Stderr, "no §f section") {
		t.Fatalf("the no-section refusal must say so, stderr:\n%s", captured.Stderr)
	}
}

// TestDumpItemsShowsTheRouteOfAnArrow: a routed item prints the arrow's
// claim and what the harvest check makes of it — exact (its quoted title
// decides) or loose (its own destination words, else the item's own). The
// tokens line follows that verdict: nothing behind an exact route, the
// item's words plus the arrow's destination words behind a loose one —
// never the arrow's grammar or a living doc's name.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestDumpItemsShowsTheRouteOfAnArrow(t *testing.T) {
	dir := t.TempDir()

	routed := filepath.Join(dir, "2026-11-03_00-00_ROUTED.md")
	body := "# R\n\n## f) open items\n\n" +
		"1. the lens soak **→ routed to TODO_LIST Nightly section, the \"Soak the lens\" row**\n" +
		"2. the lens rinse **→ routed: TODO_LIST lens rinse follow-ups row**\n" +
		"3. the lens polish **→ routed: SystemNix timers (owner-flow)**\n"

	if err := os.WriteFile(routed, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := gatecli.CaptureOutput(func() int {
		return DumpItems(routed, DefaultSettings())
	})

	if captured.Code != gatecli.ExitClean {
		t.Fatalf("dump-items over a routed corpus must stay clean, got %d", captured.Code)
	}

	for _, want := range []string{
		"3 open item(s)",
		`route: → routed to TODO_LIST Nightly section, the "Soak the lens" row`,
		"exact: passes while the quoted title is in the living docs",
		"tokens: [] (the quoted route title decides)",
		"route: → routed: TODO_LIST lens rinse follow-ups row",
		"loose: names no quoted row title — passes while the arrow's words point at one living row",
		"tokens: [lens rinse lens rinse follow-ups]",
		"route: → routed: SystemNix timers (owner-flow)",
		"loose: names no living doc — passes while the arrow's words point at one living row",
		"tokens: [lens polish systemnix timers owner-flow]",
	} {
		if !strings.Contains(captured.Stdout, want) {
			t.Fatalf("dump-items output must contain %q, stdout:\n%s", want, captured.Stdout)
		}
	}
}

// TestExtractOpenItemsSkipsStruckTableRows: a struck table row stays
// in the extraction (its ~~ marker rides the item text) but is
// resolved, so a fully struck §f table yields zero open items; one
// unstruck row yields exactly that row.
func TestExtractOpenItemsSkipsStruckTableRows(t *testing.T) {
	t.Parallel()

	header := "## f) Next tasks\n\n| # | Task | Status |\n| --- | --- | --- |\n"
	struck := "| ~~1~~ | qxvorlag spindle reconciliation | done |\n"
	struck2 := "| ~~2~~ | zephyr-quartz widget home | done |\n"
	live := "| 3 | cobalt-latch drift recheck | open |\n"

	if got := ExtractItems(header + struck + struck2); len(got) != 2 {
		t.Fatalf(
			"the fixture must keep its struck rows in the extraction (the bug's premise), got %d: %q",
			len(got),
			got,
		)
	}

	if got := ExtractOpenItems(header + struck + struck2); len(got) != 0 {
		t.Fatalf("a fully struck table section must yield zero open items, got %q", got)
	}

	got := ExtractOpenItems(header + struck + live + struck2)
	if len(got) != 1 || !strings.HasPrefix(got[0], "| 3 |") {
		t.Fatalf("one unstruck row must be the only open item, got %q", got)
	}
}

// TestHarvestAttributionNamesMatchedLines: a failing item's attributions
// carry matched tokens with DF and example living lines — the preflight
// culprit idea extended to the harvest findings. The alpha-probe corpus
// rides webphone at DF 9 (generic at the bar) and alpha-probe at DF 7
// (still distinctive): both must appear, only the first tagged generic.
//
//nolint:paralleltest // shares the helper corpus with the margins test style
func TestHarvestAttributionNamesMatchedLines(t *testing.T) {
	root := preFlightRoot(t)

	lines := loadLivingLines(t, root)

	out := harvestAttributions(
		"1. webphone alpha-probe calibration recheck",
		NewCorpus(lines),
		DefaultSettings().df(),
	)

	joined := strings.Join(out, "\n")

	if !strings.Contains(joined, "matched: webphone (DF 9, generic)") {
		t.Fatalf("the attribution must name the generic match with its DF, got:\n%s", joined)
	}

	if !strings.Contains(joined, "matched: alpha-probe (DF 7)") {
		t.Fatalf("the distinctive match must be named without the generic tag, got:\n%s", joined)
	}

	if !strings.Contains(joined, "line: ") {
		t.Fatalf("the attribution must show an example living line, got:\n%s", joined)
	}
}

// loadLivingLines is the raw half of the corpus for direct-helper tests.
func loadLivingLines(t *testing.T, root string) []string {
	t.Helper()

	return LivingDocsLines(root, DefaultSettings().livingDocs())
}
