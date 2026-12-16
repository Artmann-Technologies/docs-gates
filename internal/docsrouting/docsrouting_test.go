package docsrouting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Artmann-Technologies/docs-gates/internal/docsfreshness"
	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// fixtureTree builds a minimal repo tree: one unarchived report + one
// archived report (must be ignored) + the living docs.
func fixtureTree(t *testing.T, report, living string) string {
	t.Helper()

	root := t.TempDir()

	if err := os.MkdirAll(filepath.Join(root, "docs", "status", "archived"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(root, "docs", "status", "2026-10-06_x.md"),
		[]byte(report),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	archived := "## a) done section\n| 1 | ~~resolved historical row~~ | 🔴 `TODO` |\n"

	if err := os.WriteFile(
		filepath.Join(root, "docs", "status", "archived", "2026-01-01_old.md"),
		[]byte(archived),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "TODO_LIST.md"), []byte(living), 0o644); err != nil {
		t.Fatal(err)
	}

	return root
}

// TestRoutingGaps pins the blind-spot class the lint exists for: an open
// actionable row OUTSIDE §f whose tokens appear nowhere in the living docs
// must be reported, while routed, struck, §f-internal, skip-marked and
// archived rows must not.
func TestRoutingGaps(t *testing.T) {
	t.Parallel()

	report := `# report

## a) next tasks

| 1 | rotate the zeptophone credential quarterly | 🔴 ` + "`TODO`" + ` |
| 2 | already tracked flerb maintenance work | 🔴 ` + "`TODO`" + ` |
| 3 | ~~struck resolved row about zeptophone~~ | 🔴 ` + "`TODO`" + ` |
| 4 | skip-marked zeptophone row | 🔴 ` + "`TODO`" + ` <!-- routing:skip --> |

## f) next steps

| 9 | zeptophone §f item is the harvester's domain | 🔴 ` + "`TODO`" + ` |

## b) open ends

- [ ] unticked zeptophone checklist item
`
	living := "## 9) whatever\n- flerb maintenance work is tracked here\n"

	root := fixtureTree(t, report, living)

	gaps := RoutingGaps(root, Settings{})

	wantRows := map[string]bool{
		"rotate the zeptophone credential": false,
		"unticked zeptophone":              false,
	}

	for _, gap := range gaps {
		for prefix := range wantRows {
			if strings.Contains(gap.Row, prefix) {
				wantRows[prefix] = true
			}
		}

		if strings.Contains(gap.Row, "already tracked") {
			t.Errorf("routed row must not be a gap: %s", gap.Row)
		}
	}

	for prefix, seen := range wantRows {
		if !seen {
			t.Errorf("expected row %q to be reported UNROUTED; gaps were %+v", prefix, gaps)
		}
	}

	if len(gaps) != len(wantRows) {
		t.Errorf("expected exactly %d gaps (struck/skip/§f/archived excluded), got %d: %+v",
			len(wantRows), len(gaps), gaps)
	}
}

// TestTickedCheckboxIsNotOpen pins the shared checklist grammar from the
// routing side (#16): a ticked row is resolved, an unticked one is not.
func TestTickedCheckboxIsNotOpen(t *testing.T) {
	t.Parallel()

	report := "## b) open ends\n\n- [x] zeptophone ticked row\n- [ ] zeptophone open row\n"
	root := fixtureTree(t, report, "## 1) section\n- nothing related\n")

	gaps := RoutingGaps(root, Settings{})
	if len(gaps) != 1 || !strings.Contains(gaps[0].Row, "open row") {
		t.Fatalf("only the unticked row may be a gap, got %+v", gaps)
	}
}

// TestRoutedBar: a row sharing only GENERIC tokens with the living docs is
// still unrouted (accidental overlap is not a route — the freshness
// doctrine inverted). "backup" sits on >= GenericDF living lines, so the
// quorum matches but no token is distinctive. (NB "work"/"todo" are
// docsfreshness STOPWORDS — they never tokenize.)
func TestRoutedBar(t *testing.T) {
	t.Parallel()

	report := "## a) next tasks\n\n| 1 | the backup cleanup | 🔴 `TODO` |\n"

	var living strings.Builder
	living.WriteString("## 1) section\n")

	for range docsfreshness.GenericDF {
		living.WriteString("- filler line about the backup item\n")
	}

	root := fixtureTree(t, report, living.String())

	if gaps := RoutingGaps(root, Settings{}); len(gaps) != 1 {
		t.Errorf("generic-only overlap must stay UNROUTED, got %d gaps: %+v", len(gaps), gaps)
	}
}

// TestCleanCorpusExitsClean: every open row routed means zero gaps — the
// state after triage that would let the gate promote to --strict.
func TestCleanCorpusExitsClean(t *testing.T) {
	t.Parallel()

	report := "## a) next tasks\n\n| 1 | flerb maintenance work row | 🔴 `TODO` |\n"
	living := "## 1) section\n- tracked: flerb maintenance work\n"

	root := fixtureTree(t, report, living)

	if gaps := RoutingGaps(root, Settings{}); len(gaps) != 0 {
		t.Errorf("routed corpus must produce zero gaps, got %+v", gaps)
	}
}

// TestPointerRowIsRouted: the corpus's pointer convention ("TODO §15 row
// now BLOCKED") is routing — the 2026-10-03 republish false positive that
// surfaced on the first real corpus run.
func TestPointerRowIsRouted(t *testing.T) {
	t.Parallel()

	report := "## a) findings\n\n1. **verdict recorded: STALE.** TODO §15 row now 🔵 BLOCKED on the owner republish leg.\n"
	living := "## 1) section\n- anything\n"

	root := fixtureTree(t, report, living)

	if gaps := RoutingGaps(root, Settings{}); len(gaps) != 0 {
		t.Errorf("pointer-citing rows are routed by convention, got %+v", gaps)
	}
}

// TestRunWarnsOnNearMissSectionF: a report whose §f heading misses the
// canon shape is scanned, not triaged, by this gate — the near-miss WARN
// (shared detector, docsfreshness.WarnSectionFNearMiss) must name it on
// the gate's stdout so the blind spot stays loud on a green run (#9).
//
//nolint:paralleltest // process-global capture swap, serialized on purpose
func TestRunWarnsOnNearMissSectionF(t *testing.T) {
	report := "## §f — Follow-ups\n\n1. A forward item behind a near-miss heading\n"
	root := fixtureTree(t, report, "- nothing relevant\n")

	captured := gatecli.CaptureOutput(func() int {
		return Run([]string{root, "--strict"})
	})

	if !strings.Contains(captured.Stdout, "WARN 2026-10-06_x.md:1") {
		t.Errorf("stdout must carry the near-miss WARN with report and line:\n%s", captured.Stdout)
	}

	if captured.Code != gatecli.ExitClean {
		t.Errorf("the warn never flips the verdict, code = %d", captured.Code)
	}
}
