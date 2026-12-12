package docsfreshness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// routeRoot stages a repo whose newest report carries items, whose todo
// file carries rows, and whose ROADMAP and CHANGELOG exist empty — the
// shape loadLivingDocs reads.
func routeRoot(t *testing.T, items string, rows ...string) string {
	t.Helper()

	root := t.TempDir()

	status := filepath.Join(root, "docs", "status")
	if err := os.MkdirAll(status, 0o755); err != nil {
		t.Fatal(err)
	}

	report := "# Report\n\n## f) Next\n\n" + items
	if err := os.WriteFile(
		filepath.Join(status, "2026-09-02_00-00_ROUTES.md"), []byte(report), 0o644,
	); err != nil {
		t.Fatal(err)
	}

	todo := "# TODO_LIST\n\n" + strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, "TODO_LIST.md"), []byte(todo), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"ROADMAP.md", "CHANGELOG.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("# "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

// issueRouteItem is issue #14's one-item corpus: every word of the item
// is absent from the living docs, and the arrow quotes a row title.
const issueRouteItem = `1. Google T1: GCP project + People API + Desktop client → ~/.config/crm/. ` +
	`**→ routed to TODO_LIST CV pipeline sync — activation follow-ups section, the "Google Contacts one-way sync (v1) — live tail" row**` + "\n"

// issueRouteRow is the TODO_LIST row that arrow names.
const issueRouteRow = `- [ ] **Google Contacts one-way sync (v1) — live tail**`

// TestRunRouteIsACheck is issue #14 end to end on the default gate: the
// item passes while the quoted row exists, and the moment the row is gone
// the SAME item is a finding that names the doc, the title and the
// remedy — with the arrow and the check's verdict printed under it.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestRunRouteIsACheck(t *testing.T) {
	verified := routeRoot(t, issueRouteItem, issueRouteRow)

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{verified})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("a route whose row exists must be FRESH, got rc %d; stdout:\n%s\nstderr:\n%s",
			out.Code, out.Stdout, out.Stderr)
	}

	if !strings.Contains(out.Stdout, "0 unharvested open §f item(s)") {
		t.Fatalf("the verified route must not count as unharvested, stdout:\n%s", out.Stdout)
	}

	stale := routeRoot(t, issueRouteItem, "- [ ] an unrelated backlog row")

	out = gatecli.CaptureOutput(func() int {
		return Run([]string{stale})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("a route whose row is gone must be DRIFT, got rc %d; stdout:\n%s", out.Code, out.Stdout)
	}

	for _, want := range []string{
		"UNHARVESTED: 1. Google T1: GCP project + People API + Desktop client → ~/.config/crm/. **→ routed",
		`routed title not found in TODO_LIST.md: "Google Contacts one-way sync (v1) — live tail" (stale arrow — re-point it at the row's current title, or strike the item done with evidence)`,
		`  route: → routed to TODO_LIST CV pipeline sync — activation follow-ups section, the "Google Contacts one-way sync (v1) — live tail" row`,
		`    title "Google Contacts one-way sync (v1) — live tail" found nowhere in the living docs (the arrow names TODO_LIST.md)`,
		"    no living line shares most of the title's words — the row was never harvested or was reworded",
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Fatalf("the stale-route finding must carry %q, stdout:\n%s", want, out.Stdout)
		}
	}

	if !strings.Contains(out.Stderr, "re-point a routed arrow") {
		t.Fatalf("the DRIFT summary must name the routed closure, stderr:\n%s", out.Stderr)
	}
}

// TestRunUnverifiedLooseRouteFindingTeachesTheShape: the finding for a
// loose arrow whose words point at no living row carries the item's own
// token verdict and the arrow shape that would pin the row.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestRunUnverifiedLooseRouteFindingTeachesTheShape(t *testing.T) {
	root := routeRoot(t,
		"1. Wire the zaphod-beeblebrox relay **→ routed to TODO_LIST CV pipeline sync section row**\n",
		"- [ ] **Google Contacts one-way sync (v1) — live tail**",
	)

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{root})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("an unharvested item behind an unverified arrow must be DRIFT, got rc %d; stdout:\n%s",
			out.Code, out.Stdout)
	}

	for _, want := range []string{
		"route names no quoted row title and its words point at no living row; missing tokens: wire zaphod-beeblebrox relay; " +
			`pin the row: → routed to TODO_LIST.md <section> section, the "<row title>" row`,
		"  route: → routed to TODO_LIST CV pipeline sync section row",
		"    arrow words point at no living row",
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Fatalf("the finding must carry %q, stdout:\n%s", want, out.Stdout)
		}
	}
}

// TestRunLooseRouteIsVerifiedByItsWords is the fleet's dominant arrow on
// the default gate: the writer named section and row in prose (no
// quotes), the item's own words harvest nowhere, and the row exists —
// FRESH. Replace the row by one the arrow's words no longer name and
// the SAME item is DRIFT naming both gaps. The old gate judged the first
// shape by arrow vocabulary alone.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestRunLooseRouteIsVerifiedByItsWords(t *testing.T) {
	const item = "1. Wire the zaphod-beeblebrox relay **→ routed: TODO_LIST Nightly section, the Google Contacts live-tail row**\n"

	verified := routeRoot(t, item, issueRouteRow)

	out := gatecli.CaptureOutput(func() int {
		return Run([]string{verified})
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("a loose route whose words name the living row must be FRESH, got rc %d; stdout:\n%s",
			out.Code, out.Stdout)
	}

	if !strings.Contains(out.Stdout, "0 unharvested open §f item(s)") {
		t.Fatalf("the verified loose route must not count as unharvested, stdout:\n%s", out.Stdout)
	}

	stale := routeRoot(t, item, "- [ ] an unrelated backlog row")

	out = gatecli.CaptureOutput(func() int {
		return Run([]string{stale})
	})

	if out.Code != gatecli.ExitFindings {
		t.Fatalf("a loose route naming no living row must be DRIFT, got rc %d; stdout:\n%s", out.Code, out.Stdout)
	}

	for _, want := range []string{
		"route names no quoted row title and its words point at no living row; missing tokens: wire zaphod-beeblebrox relay",
		"arrow words point at no living row",
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Fatalf("the finding must carry %q, stdout:\n%s", want, out.Stdout)
		}
	}
}

// TestExplainItemShowsTheRouteCheck: the diagnostic answers "why does
// this routed item pass or fail" with the route check itself — an exact
// route names the line its title lives on (or the row it probably moved
// to), a loose one says whether its words point at a living row and
// which, and an unverified one adds the token table of the item's OWN
// words (the arrow's words are absent from it).
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestExplainItemShowsTheRouteCheck(t *testing.T) {
	root := routeRoot(
		t,
		"1. Ratify the modularization verdict **→ routed to TODO_LIST Hygiene section, the \"Ratify the modularization verdict\" row**\n"+
			"2. Ratify the old defaults batch **→ routed to TODO_LIST Hygiene section, the \"Ratify the 2026-09-28 recorded defaults\" row**\n"+
			"3. Wire the zaphod-beeblebrox relay **→ routed to TODO_LIST Hygiene runbooks section row**\n"+
			"4. Wire the cobalt-latch prism **→ routed to TODO_LIST Nightly section, the ratify modularization verdict row**\n",
		"- [ ] **ratify the modularization verdict** (owner lane)",
		"- [ ] **ratify the recorded defaults batch** (renamed row)",
	)

	living := loadLivingDocs(root, DefaultSettings())

	out := gatecli.CaptureOutput(func() int {
		return ExplainItem(root, "routed to", living, DefaultSettings())
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("explain-item always exits clean, got rc %d", out.Code)
	}

	got := out.Stdout

	for _, want := range []string{
		"verdict: harvested",
		`    route: → routed to TODO_LIST Hygiene section, the "Ratify the modularization verdict" row`,
		`    title "Ratify the modularization verdict" found in the living docs: - [ ] **ratify the modularization verdict** (owner lane)`,
		"verdict: UNHARVESTED (routed title not found in TODO_LIST.md: \"Ratify the 2026-09-28 recorded defaults\"",
		"      nearest living line: - [ ] **ratify the recorded defaults batch** (renamed row)",
		"      loose route, names no quoted row title — verified while its own words point at one living row",
		"      arrow words point at no living row — the destination is missing, reworded, or named too generically",
		"    token table (3 tokens):",
		"      arrow words point at a living row — quote its title to pin it: - [ ] **ratify the modularization verdict** (owner lane)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("explain-item must print %q, got:\n%s", want, got)
		}
	}

	if strings.Contains(got, "      runbooks") {
		t.Fatalf("the arrow's words must not enter the token table, got:\n%s", got)
	}
}

// TestTokenMarginsClaimWhatTheVerdictHangsOn: the margins report is the
// budget of UNCLAIMED vocabulary. An exact route's quoted title is a
// substring check that no document frequency moves, so the item claims
// nothing and its title words stay in the report; a loose route's
// verdict hangs on the arrow's destination words or on the item's own,
// so both are claimed and leave it.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestTokenMarginsClaimWhatTheVerdictHangsOn(t *testing.T) {
	const (
		nearBarLines = 6 // the [bar-2, bar) window at the default bar of 8
		totalRows    = 1 + 2*nearBarLines
	)

	rows := make([]string, 0, totalRows)
	rows = append(rows, "- soak the lens watchrow nightly")

	for i := range nearBarLines {
		rows = append(rows, "- watchrow note number "+string(rune('a'+i)))
	}

	for i := range nearBarLines {
		rows = append(rows, "- widget zephyr filler number "+string(rune('a'+i)))
	}

	root := routeRoot(
		t,
		"1. the beacon prism alignment needs a pass **→ routed to TODO_LIST Nightly section, the \"Soak the lens watchrow\" row**\n"+
			"2. the cobalt-latch drift widget recheck **→ routed: TODO_LIST zephyr follow-ups row**\n",
		rows...,
	)

	out := gatecli.CaptureOutput(func() int {
		return TokenMargins(root, DefaultSettings())
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("the margins report is informational and must stay clean, got rc %d", out.Code)
	}

	if !strings.Contains(out.Stdout, "watchrow") {
		t.Fatalf("an exact route claims nothing: its title words must make the budget report, stdout:\n%s", out.Stdout)
	}

	for _, claimed := range []string{"widget", "zephyr"} {
		if strings.Contains(out.Stdout, claimed) {
			t.Fatalf("a loose route claims the item's and the arrow's words (%s must be absent), stdout:\n%s",
				claimed, out.Stdout)
		}
	}
}
