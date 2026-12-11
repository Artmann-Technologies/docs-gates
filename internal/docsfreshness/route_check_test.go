package docsfreshness

import (
	"strings"
	"testing"
)

// routeReport is the §f body shared by the verdict tests: one item per
// route shape, numbered so ExtractItems keeps them apart.
func routeReport(t *testing.T, items string) string {
	t.Helper()

	return writeReport(t, "# Report\n\n## f) Next\n\n"+items)
}

// routeDocs are the living docs every verdict-test corpus names.
var routeDocs = []string{"TODO_LIST.md", "ROADMAP.md", "CHANGELOG.md"}

// routeLiving is the living docs of the verdict tests: the house row a
// verified route names, plus one filler line.
func routeLiving() Corpus {
	return routeCorpus([]string{
		"# todo list",
		"- [ ] **ratify the modularization verdict** (owner lane)",
		"- filler backlog row",
	}, routeDocs...)
}

// renamedLiving is the corpus AFTER the house row was renamed (the
// 2026-11-20 incident: one rename staled nine arrows): the old title is
// gone, the new spelling sits on the same row.
func renamedLiving() Corpus {
	return routeCorpus([]string{
		"# todo list",
		"- [ ] **ratify the modularisation verdict** (renamed row)",
	}, routeDocs...)
}

// TestVerifiedRouteNeedsNoTokenHarvest is issue #14's first half: an item
// whose own words appear NOWHERE in the living docs is harvested when its
// arrow names a living doc and quotes a row title that exists there. The
// old gate passed such items only when the arrow's words happened to be
// distinctive.
func TestVerifiedRouteNeedsNoTokenHarvest(t *testing.T) {
	t.Parallel()

	report := routeReport(
		t,
		`1. Google T1: GCP project + People API + Desktop client → ~/.config/crm/. **→ routed to TODO_LIST CV pipeline sync — activation follow-ups section, the "Ratify the modularization verdict" row**`,
	)

	findings := CheckReport(report, routeLiving(), DefaultSettings())
	if len(findings) != 0 {
		t.Fatalf("a route whose quoted title exists must pass without a token harvest, got %v", findings)
	}
}

// TestStaleRouteIsAFindingEvenWhenTheItemHarvests: an exact route is
// judged by its title ALONE. The row it names was renamed, so the arrow
// points nowhere and must be re-pointed — even though the item's own
// words still harvest (a route that fails on words it never named would
// hide the stale arrow).
func TestStaleRouteIsAFindingEvenWhenTheItemHarvests(t *testing.T) {
	t.Parallel()

	report := routeReport(
		t,
		`1. Ratify the modularization verdict **→ routed to TODO_LIST Hygiene section, the "Ratify the 2026-09-28 recorded defaults" row**`,
	)

	findings := CheckReport(report, routeLiving(), DefaultSettings())
	if len(findings) != 1 {
		t.Fatalf("a stale route must be exactly one finding, got %v", findings)
	}

	want := `routed title not found in TODO_LIST.md: "Ratify the 2026-09-28 recorded defaults" (stale arrow — re-point it at the row's current title, or strike the item done with evidence)`
	if findings[0][1] != want {
		t.Fatalf("stale reason =\n%q\nwant\n%q", findings[0][1], want)
	}
}

// TestLooseRouteIsVerifiedByItsWords is the fleet's dominant arrow and
// issue #14's headline: a routed item whose row exists must not count as
// unharvested. The writer names section and row in prose, no quotes —
// `→ TODO_LIST <section> <row> row` — and the item's own words appear
// NOWHERE in the living docs. The arrow's words point at the row, so the
// route is verified.
func TestLooseRouteIsVerifiedByItsWords(t *testing.T) {
	t.Parallel()

	report := routeReport(
		t,
		`1. Wire the zaphod-beeblebrox relay **→ routed: TODO_LIST Company family hygiene runbooks section, the ratify modularization verdict row**`,
	)

	findings := CheckReport(report, routeLiving(), DefaultSettings())
	if len(findings) != 0 {
		t.Fatalf("a loose route whose words point at the living row must pass, got %v", findings)
	}
}

// TestStaleLooseRouteIsAFinding: the same loose arrow over living docs
// that no longer carry the row (renamed, or never harvested) verifies
// nothing. With the item's own words absent too it is a finding whose
// reason names both gaps and the arrow shape that pins the row.
func TestStaleLooseRouteIsAFinding(t *testing.T) {
	t.Parallel()

	report := routeReport(
		t,
		`1. Wire the zaphod-beeblebrox relay **→ routed: TODO_LIST Company family hygiene runbooks section, the ratify modularization verdict row**`,
	)

	living := routeCorpus([]string{"# todo list", "- filler backlog row"}, routeDocs...)

	findings := CheckReport(report, living, DefaultSettings())
	if len(findings) != 1 {
		t.Fatalf("a loose route over unharvested words must be one finding, got %v", findings)
	}

	want := "route names no quoted row title and its words point at no living row; " +
		"missing tokens: wire zaphod-beeblebrox relay; " +
		`pin the row: → routed to TODO_LIST.md <section> section, the "<row title>" row`
	if findings[0][1] != want {
		t.Fatalf("reason =\n%q\nwant\n%q", findings[0][1], want)
	}
}

// TestArrowAndItemWordsNeverShareAQuorum is issue #14's coincidence pass:
// one token of the item and one token of the arrow sitting on the same
// living line carried the item to FRESH — neither vocabulary reached the
// quorum alone. Each side is judged alone now (the arrow as a route, the
// item as an open item), so two half-matches are a finding.
func TestArrowAndItemWordsNeverShareAQuorum(t *testing.T) {
	t.Parallel()

	report := routeReport(
		t,
		`1. Wire the zaphod-beeblebrox relay **→ routed: TODO_LIST Vendor decisions section**`,
	)

	living := routeCorpus([]string{"# todo list", "- relay decisions pending"}, routeDocs...)

	findings := CheckReport(report, living, DefaultSettings())
	if len(findings) != 1 {
		t.Fatalf("a mixed head+arrow quorum must be one finding, got %v", findings)
	}

	reason := findings[0][1]

	if !strings.HasPrefix(
		reason,
		"route names no quoted row title and its words point at no living row; missing tokens: wire zaphod-beeblebrox",
	) {
		t.Fatalf("the reason must lead with the route problem and the item's own token verdict, got %q", reason)
	}

	if !strings.HasSuffix(
		reason,
		`pin the row: → routed to TODO_LIST.md <section> section, the "<row title>" row`,
	) {
		t.Fatalf("the reason must teach the arrow shape that pins the row, got %q", reason)
	}
}

// TestUnverifiedLooseRoutePassesWhenTheItemHarvests: a loose arrow whose
// words point at no living row claims nothing the gate can hold the item
// to, so the ordinary token bar decides — and an item whose own words
// harvest is harvested, arrow or not.
func TestUnverifiedLooseRoutePassesWhenTheItemHarvests(t *testing.T) {
	t.Parallel()

	report := routeReport(t, `1. Ratify the modularization verdict **→ routed: TODO_LIST owner-decisions row**`)

	findings := CheckReport(report, routeLiving(), DefaultSettings())
	if len(findings) != 0 {
		t.Fatalf("an unverified loose route whose item words harvest must pass, got %v", findings)
	}
}

// TestRouteOutsideTheLivingDocsIsJudgedOnTheItem: an arrow naming a doc
// that is no living doc here (a sibling repo, a planning file) is loose.
// It is verified when its words point at a living row — the way an
// "external" TODO row tracks sibling-repo work — and otherwise leaves
// the item's own words to decide; when those do not harvest either, the
// finding names the way out.
func TestRouteOutsideTheLivingDocsIsJudgedOnTheItem(t *testing.T) {
	t.Parallel()

	harvests := routeReport(
		t,
		`1. Ratify the modularization verdict **→ routed: SystemNix "Vogon poetry reading" row**`,
	)
	if findings := CheckReport(harvests, routeLiving(), DefaultSettings()); len(findings) != 0 {
		t.Fatalf("an unverified outside route must fall through to the token bar, got %v", findings)
	}

	tracked := routeReport(
		t,
		`1. Wire the zaphod-beeblebrox relay **→ routed: SystemNix "Ratify the modularization verdict" row**`,
	)
	if findings := CheckReport(tracked, routeLiving(), DefaultSettings()); len(findings) != 0 {
		t.Fatalf("an outside route whose words point at a living row is verified, got %v", findings)
	}

	unharvested := routeReport(
		t,
		`1. Wire the zaphod-beeblebrox relay **→ routed: SystemNix "Vogon poetry reading" row**`,
	)

	findings := CheckReport(unharvested, routeLiving(), DefaultSettings())
	if len(findings) != 1 {
		t.Fatalf("unharvested words behind an outside route must be one finding, got %v", findings)
	}

	want := "route names no living doc and its words point at no living row; missing tokens: wire zaphod-beeblebrox relay; " +
		"harvest the item into one, or exempt it with <!-- fresh:skip -->"
	if findings[0][1] != want {
		t.Fatalf("reason = %q, want %q", findings[0][1], want)
	}
}

// TestResolvedRoutedItemsStayExempt: the strike and the skip marker close
// an item before any route is read — a struck routed row (annotate's
// rule-A closure) and a skip-marked route (the go-appkit convention) must
// never reach the title check.
func TestResolvedRoutedItemsStayExempt(t *testing.T) {
	t.Parallel()

	report := routeReport(t,
		"1. ~~Ratify the modularization verdict~~ **→ routed to TODO_LIST #32**\n"+
			"2. Ratify the modularization verdict → routed elsewhere <!-- fresh:skip: already routed in TODO_LIST -->\n")

	if findings := CheckReport(report, routeLiving(), DefaultSettings()); len(findings) != 0 {
		t.Fatalf("struck and skip-marked routed items are exempt, got %v", findings)
	}
}

// TestProseArrowItemKeepsItsWholeText: an item whose arrows are pipelines
// is not a route; every word of it stays in the token verdict.
func TestProseArrowItemKeepsItsWholeText(t *testing.T) {
	t.Parallel()

	item := "1. push master → SystemNix lock → deploy → verify the ratify pass"
	report := routeReport(t, item+"\n")

	living := routeCorpus([]string{"- push master → systemnix lock → deploy → verify the ratify pass"},
		routeDocs...)

	if findings := CheckReport(report, living, DefaultSettings()); len(findings) != 0 {
		t.Fatalf("a harvested prose-arrow item must pass on all of its words, got %v", findings)
	}

	if got := judgedText(item, living.docs); got != item {
		t.Fatalf("a prose-arrow item is judged whole, got %q", got)
	}
}

// TestRouteAttributionsShowTheCheckNotTheTokens: under a routed item the
// reader gets the arrow and what the check made of it — a stale exact
// route names the row it most likely moved to, a loose one says whether
// its words point at a living row and which — instead of token DFs that
// decide nothing for the route.
func TestRouteAttributionsShowTheCheckNotTheTokens(t *testing.T) {
	t.Parallel()

	stale := harvestAttributions(
		`1. Ratify the modularization verdict **→ routed to TODO_LIST Hygiene section, the "Ratify the modularization verdict" row**`,
		renamedLiving(),
		DefaultSettings().df(),
	)

	joined := strings.Join(stale, "\n")

	for _, want := range []string{
		`  route: → routed to TODO_LIST Hygiene section, the "Ratify the modularization verdict" row`,
		`title "Ratify the modularization verdict" found nowhere in the living docs (the arrow names TODO_LIST.md)`,
		"nearest living line: - [ ] **ratify the modularisation verdict** (renamed row)",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("a stale route's attributions must contain %q, got:\n%s", want, joined)
		}
	}

	if strings.Contains(joined, "matched:") {
		t.Fatalf("token attributions decide nothing for an exact route, got:\n%s", joined)
	}

	lost := harvestAttributions(
		`1. Ratify the modularization verdict **→ routed to TODO_LIST Hygiene section, the "Zephyr-quartz widget home" row**`,
		routeLiving(),
		DefaultSettings().df(),
	)

	if joined = strings.Join(lost, "\n"); !strings.Contains(joined,
		"no living line shares most of the title's words — the row was never harvested or was reworded") {
		t.Fatalf("a title no line shares must say so, got:\n%s", joined)
	}

	pointed := harvestAttributions(
		`1. Wire the zaphod-beeblebrox relay **→ routed to TODO_LIST Company family hygiene runbooks section, the ratify modularization verdict row**`,
		routeLiving(),
		DefaultSettings().df(),
	)

	joined = strings.Join(pointed, "\n")

	for _, want := range []string{
		"loose route, names no quoted row title — verified while its own words point at one living row",
		"arrow words point at a living row — quote its title to pin it: - [ ] **ratify the modularization verdict** (owner lane)",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("a pointed loose route's attributions must contain %q, got:\n%s", want, joined)
		}
	}

	unpointed := harvestAttributions(
		`1. Wire the zaphod-beeblebrox relay **→ routed: SystemNix "Vogon poetry reading" row**`,
		routeLiving(),
		DefaultSettings().df(),
	)

	if joined = strings.Join(unpointed, "\n"); !strings.Contains(joined,
		"loose route, names no living doc (TODO_LIST.md, ROADMAP.md, CHANGELOG.md)") ||
		!strings.Contains(joined, "arrow words point at no living row") {
		t.Fatalf("an unpointed outside route must say both, got:\n%s", joined)
	}
}
