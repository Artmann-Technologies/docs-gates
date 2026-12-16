package docsfreshness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// checklistSection is issue #16's corpus shape: a §f written as a markdown
// checklist. Before the fix ExtractItems opened an item only on a numbered
// line or a numbered table row, so this section extracted zero items and
// every open row passed as harvested.
const checklistSection = "## f) Next\n\n" +
	"- [ ] cobalt-latch drift recheck\n" +
	"- [x] zephyr-quartz widget home\n" +
	"* [X] marmot-ledger replay audit\n"

// TestExtractChecklistItems pins the checklist grammar: every checkbox row
// opens an item (the marker stays in the item text so the tick is
// inspectable), and ExtractOpenItems keeps only the unticked rows.
func TestExtractChecklistItems(t *testing.T) {
	t.Parallel()

	all := ExtractItems(checklistSection)
	if len(all) != 3 {
		t.Fatalf("a checklist §f must extract one item per row, got %d: %q", len(all), all)
	}

	wantPrefixes := []string{"- [ ] cobalt-latch", "- [x] zephyr-quartz", "* [X] marmot-ledger"}
	for i, want := range wantPrefixes {
		if !strings.HasPrefix(all[i], want) {
			t.Errorf("item %d = %q, want prefix %q", i, all[i], want)
		}
	}

	open := ExtractOpenItems(checklistSection)
	if len(open) != 1 || !strings.HasPrefix(open[0], "- [ ] cobalt-latch") {
		t.Fatalf("only the unticked row may stay open, got %q", open)
	}
}

// TestNumberedSectionFUnchanged pins the other half of #16: the new
// checklist grammar must not disturb the historical numbered extraction.
func TestNumberedSectionFUnchanged(t *testing.T) {
	t.Parallel()

	section := "## f) Next\n\n1. cobalt-latch drift recheck\n2. zephyr-quartz widget home\n"

	all := ExtractItems(section)
	if len(all) != 2 || !strings.HasPrefix(all[0], "1. cobalt-latch") ||
		!strings.HasPrefix(all[1], "2. zephyr-quartz") {
		t.Fatalf("numbered §f extraction changed: %q", all)
	}

	if open := ExtractOpenItems(section); len(open) != 2 {
		t.Fatalf("both numbered items stay open, got %q", open)
	}
}

// TestOpenChecklistRowIsADriftFinding: the bug itself — an unticked
// checklist row whose words are missing from the living docs must be a
// freshness finding, and a ticked row must owe no harvest.
func TestOpenChecklistRowIsADriftFinding(t *testing.T) {
	t.Parallel()

	living := NewCorpus([]string{"- unrelated xyzzy ledger line"})

	open := writeProbeReport(t,
		"# Report\n\n## f) Next\n\n- [ ] wire the zaphod-beeblebrox relay\n")
	if findings := CheckReport(open, living, DefaultSettings()); len(findings) != 1 {
		t.Fatalf("an unharvested unticked checklist row must be one finding, got %d: %+v", len(findings), findings)
	}

	ticked := writeProbeReport(t,
		"# Report\n\n## f) Next\n\n- [x] wire the zaphod-beeblebrox relay\n")
	if findings := CheckReport(ticked, living, DefaultSettings()); len(findings) != 0 {
		t.Fatalf("a ticked checklist row is resolved and owes no harvest, got %+v", findings)
	}
}

// TestFreshnessGoesRedOnChecklistSectionF runs the real gate: a newest
// report whose next tasks are all open checkboxes used to read FRESH; it
// must now exit findings, and go clean once the rows are ticked.
func TestFreshnessGoesRedOnChecklistSectionF(t *testing.T) {
	t.Parallel()

	root := preFlightRoot(t)

	write := func(body string) {
		t.Helper()

		path := filepath.Join(root, "docs", "status", "2026-09-02_00-00_CHECKLIST.md")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("# Report\n\n## f) Next\n\n- [ ] wire the zaphod-beeblebrox relay\n")

	if rc := Run([]string{root}); rc != gatecli.ExitFindings {
		t.Fatalf("an open checklist §f must fail freshness, got %d", rc)
	}

	write("# Report\n\n## f) Next\n\n- [x] wire the zaphod-beeblebrox relay\n")

	if rc := Run([]string{root}); rc != gatecli.ExitClean {
		t.Fatalf("a fully ticked checklist §f must stay clean, got %d", rc)
	}
}

// TestDumpItemsNamesUnreadSectionF pins the silent-zero fix: when a §f
// produced no item while carrying content, --dump-items must say how many
// lines it could not read — and stay quiet when the rows were read.
//
//nolint:paralleltest // process-global capture swap, serialized on purpose
func TestDumpItemsNamesUnreadSectionF(t *testing.T) {
	unread := writeProbeReport(t,
		"# Report\n\n## f) Next\n\n- wire the framblatz calibration\n- refresh the zorblat inventory\n")

	captured := gatecli.CaptureOutput(func() int {
		return DumpItems(unread, DefaultSettings())
	})

	if captured.Code != gatecli.ExitClean {
		t.Fatalf("dump-items is informational, got exit %d", captured.Code)
	}

	if !strings.Contains(captured.Stdout, "held 2 non-empty line(s) but produced no item") {
		t.Fatalf("a silent zero must be named with its line count, stdout:\n%s", captured.Stdout)
	}

	read := writeProbeReport(t, checklistSection)

	captured = gatecli.CaptureOutput(func() int {
		return DumpItems(read, DefaultSettings())
	})

	if strings.Contains(captured.Stdout, "produced no item") {
		t.Fatalf("a checklist §f is read; no unread-form line may print, stdout:\n%s", captured.Stdout)
	}

	if !strings.Contains(captured.Stdout, "1 open item(s) extracted") {
		t.Fatalf("the unticked row must be listed as open, stdout:\n%s", captured.Stdout)
	}
}

// TestChecklistRowsAreNotBulletGaps: the near-miss WARN used to name every
// bullet as invisible, checkboxes included. A checkbox row is now read, so
// only a plain bullet stays a gap.
func TestChecklistRowsAreNotBulletGaps(t *testing.T) {
	t.Parallel()

	checklist := writeProbeReport(t, checklistSection)
	if gaps := FindSectionFGaps(checklist); len(gaps) != 0 {
		t.Fatalf("checkbox rows are read; no gap may be reported, got %+v", gaps)
	}

	plain := writeProbeReport(t,
		"# Report\n\n## f) Next\n\n- wire the framblatz calibration\n- [ ] ticked ok\n")
	if gaps := FindSectionFGaps(plain); len(gaps) != 1 || !strings.Contains(gaps[0].Text, "framblatz") {
		t.Fatalf("a plain bullet stays one gap, got %+v", gaps)
	}
}
