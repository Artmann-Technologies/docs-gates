package docsfreshness

import (
	"strings"
	"testing"
)

// routeCorpus is a living-docs corpus over lowercased lines that names
// its docs the way loadLivingDocs does; a hand-built NewCorpus names none,
// which would leave every arrow "naming no living doc".
func routeCorpus(lines []string, docs ...string) Corpus {
	corpus := NewCorpus(lines)
	corpus.docs = docs

	return corpus
}

func TestRoutedArrowFindsTheArrowAndNothingElse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		item  string
		arrow string // the text that must start at the reported offset; "" = no arrow
	}{
		{
			name:  "writer r-marker opens a bold span",
			item:  `1. Ratify the verdict **→ routed to TODO_LIST Hygiene section, the "Ratify the verdict" row**`,
			arrow: `**→ routed to TODO_LIST Hygiene section, the "Ratify the verdict" row**`,
		},
		{
			name:  "bold span closes before the destination does",
			item:  "| ~~2~~ | **→ routed** to TODO | `x.md` |",
			arrow: "**→ routed** to TODO | `x.md` |",
		},
		{
			name:  "hand-routed plain arrow",
			item:  "| 3 | item — → routed | `x.md` |",
			arrow: "→ routed | `x.md` |",
		},
		{
			name:  "prose arrows are pipelines, not routes",
			item:  "1. push master → SystemNix lock → deploy → verify",
			arrow: "",
		},
		{
			name:  "arrow quoted in inline code is prose about the grammar",
			item:  "1. pin the `~~item~~ **→ routed to TODO_LIST #32**` form in the writer",
			arrow: "",
		},
		{
			name:  "an arrow inside a doubled code span is blanked, offsets survive",
			item:  "1. shows ``**→ routed to NOWHERE** inside`` then **→ routed to TODO_LIST**",
			arrow: "**→ routed to TODO_LIST**",
		},
		{
			name:  "no arrow at all",
			item:  "1. wire the zaphod-beeblebrox relay",
			arrow: "",
		},
		{name: "empty item", item: "", arrow: ""},
	}

	for _, tc := range tests {
		at, ok := RoutedArrow(tc.item)

		if tc.arrow == "" {
			if ok {
				t.Errorf("%s: %q must not read as routed, got an arrow at %d", tc.name, tc.item, at)
			}

			continue
		}

		if !ok {
			t.Errorf("%s: %q must read as routed", tc.name, tc.item)

			continue
		}

		if got := tc.item[at:]; got != tc.arrow {
			t.Errorf("%s: arrow = %q, want %q", tc.name, got, tc.arrow)
		}
	}
}

func TestParseRouteReadsTheClaim(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		item  string
		docs  []string
		head  string
		tail  string
		doc   string
		title string
	}{
		{
			name:  "house style: section, then the quoted row title",
			item:  `21. Ratify the modularization verdict **→ routed to TODO_LIST Company family hygiene runbooks section, the "Ratify the modularization verdict" row**`,
			docs:  []string{"TODO_LIST.md", "ROADMAP.md", "CHANGELOG.md"},
			head:  "21. Ratify the modularization verdict",
			tail:  `routed to TODO_LIST Company family hygiene runbooks section, the "Ratify the modularization verdict" row`,
			doc:   "TODO_LIST.md",
			title: "Ratify the modularization verdict",
		},
		{
			name:  "doc named with its file extension",
			item:  `5. Add the alias count **→ routed to TODO_LIST.md "Aliases" "Add an alias count" row**`,
			docs:  []string{"TODO_LIST.md"},
			head:  "5. Add the alias count",
			tail:  `routed to TODO_LIST.md "Aliases" "Add an alias count" row`,
			doc:   "TODO_LIST.md",
			title: "Add an alias count",
		},
		{
			name:  "typographic quotes are a row title too",
			item:  `3. Ship the wave **→ routed to ROADMAP “Deploy the wave” row**`,
			docs:  []string{"TODO_LIST.md", "ROADMAP.md"},
			head:  "3. Ship the wave",
			tail:  `routed to ROADMAP “Deploy the wave” row`,
			doc:   "ROADMAP.md",
			title: "Deploy the wave",
		},
		{
			name:  "a renamed living doc matches by stem, case-insensitively",
			item:  `2. Soak the lens **→ routed to Todos “Soak the lens nightly” row**`,
			docs:  []string{"TODOS.md"},
			head:  "2. Soak the lens",
			tail:  `routed to Todos “Soak the lens nightly” row`,
			doc:   "TODOS.md",
			title: "Soak the lens nightly",
		},
		{
			name:  "arrow without a quoted title",
			item:  `4. Google T1 setup **→ routed: TODO_LIST Google T1/T23 owner-gated live-smoke rows**`,
			docs:  []string{"TODO_LIST.md"},
			head:  "4. Google T1 setup",
			tail:  "routed: TODO_LIST Google T1/T23 owner-gated live-smoke rows",
			doc:   "TODO_LIST.md",
			title: "",
		},
		{
			name:  "route into a sibling repo leaves the living docs",
			item:  `6. InboxClean timer skew **→ routed: InboxClean repo debt (their sessions)**`,
			docs:  []string{"TODO_LIST.md", "ROADMAP.md", "CHANGELOG.md"},
			head:  "6. InboxClean timer skew",
			tail:  "routed: InboxClean repo debt (their sessions)",
			doc:   "",
			title: "",
		},
		{
			name:  "a doc stem must be a whole word",
			item:  `7. Roadmapping session **→ routed to ROADMAPX planning**`,
			docs:  []string{"ROADMAP.md"},
			head:  "7. Roadmapping session",
			tail:  "routed to ROADMAPX planning",
			doc:   "",
			title: "",
		},
		{
			name:  "plain arrow: bold marks and glyph stripped from the tail",
			item:  "| 9 | Deploy master → routed to TODO_LIST Deploy row | `x` |",
			docs:  []string{"TODO_LIST.md"},
			head:  "| 9 | Deploy master",
			tail:  "routed to TODO_LIST Deploy row | `x` |",
			doc:   "TODO_LIST.md",
			title: "",
		},
	}

	for _, tc := range tests {
		head, route, ok := splitRoute(tc.item, tc.docs)

		if !ok {
			t.Errorf("%s: item must split at its arrow", tc.name)

			continue
		}

		if head != tc.head {
			t.Errorf("%s: head = %q, want %q", tc.name, head, tc.head)
		}

		if route.Tail != tc.tail {
			t.Errorf("%s: tail = %q, want %q", tc.name, route.Tail, tc.tail)
		}

		if route.Doc != tc.doc {
			t.Errorf("%s: doc = %q, want %q", tc.name, route.Doc, tc.doc)
		}

		if route.Title != tc.title {
			t.Errorf("%s: title = %q, want %q", tc.name, route.Title, tc.title)
		}

		if exact := route.exact(); exact != (tc.doc != "" && tc.title != "") {
			t.Errorf("%s: exact = %v, want %v", tc.name, exact, tc.doc != "" && tc.title != "")
		}
	}
}

func TestSplitRouteKeepsAnUnroutedItemWhole(t *testing.T) {
	t.Parallel()

	item := "1. push master → deploy → verify"

	head, route, ok := splitRoute(item, []string{"TODO_LIST.md"})
	if ok || head != item || route != (Route{}) {
		t.Fatalf("a prose-arrow item is its own head, got head=%q route=%+v routed=%v", head, route, ok)
	}
}

func TestFoldTitleNeutralisesEditorFingerprints(t *testing.T) {
	t.Parallel()

	folded := foldTitle("Deploy  the “Wave”\u00a0now ")
	if folded != `deploy the "wave" now` {
		t.Fatalf("fold = %q, want %q", folded, `deploy the "wave" now`)
	}
}

func TestRouteLineMatchesRawThenFolded(t *testing.T) {
	t.Parallel()

	living := routeCorpus([]string{
		"# todo",
		"- [ ] **ratify the modularization verdict** (owner lane)",
		"-   deploy  the “wave”  now",
	}, "TODO_LIST.md")

	if line, ok := living.RouteLine("Ratify the modularization verdict"); !ok ||
		line != "- [ ] **ratify the modularization verdict** (owner lane)" {
		t.Fatalf("a raw title hit must return its line, got %q ok=%v", line, ok)
	}

	if line, ok := living.RouteLine("deploy the \"wave\" now"); !ok || !strings.Contains(line, "deploy") {
		t.Fatalf("smart quotes and doubled spaces must not stale a route, got %q ok=%v", line, ok)
	}

	if _, ok := living.RouteLine("Ratify the modularisation verdict"); ok {
		t.Fatal("a reworded title is gone: the raw and the folded arm must both miss")
	}

	if _, ok := living.RouteLine("   "); ok {
		t.Fatal("an empty title matches nothing — never every line")
	}
}

func TestNearestRouteLinesNamesTheLikelyRenamedRow(t *testing.T) {
	t.Parallel()

	living := routeCorpus([]string{
		"# todo",
		"- [ ] **ratify the modularisation verdict** (owner lane)",
		"- [x] ~~ratify the modularization verdict~~ done",
		"- unrelated backlog row about lenses",
	}, "TODO_LIST.md")

	nearest := living.nearestRouteLines("Ratify the modularization verdict")
	if len(nearest) != 2 {
		t.Fatalf("both rows carrying the title's words must be named, got %q", nearest)
	}

	if !strings.Contains(nearest[0], "done") {
		t.Fatalf("the row sharing ALL title words ranks first, got %q", nearest)
	}

	if got := living.nearestRouteLines("zephyr quartz widget home"); got != nil {
		t.Fatalf("a title no line shares names nothing, got %q", got)
	}
}

func TestArrowPointsAtNamesTheRowTheOperatorMeant(t *testing.T) {
	t.Parallel()

	living := routeCorpus([]string{
		"# todo",
		"- google t1/t23 owner-gated live smoke",
	}, "TODO_LIST.md")

	_, route, _ := splitRoute(
		"4. Google T1 setup **→ routed: TODO_LIST Google T1/T23 owner-gated live-smoke rows**",
		living.docs,
	)

	if line, ok := living.arrowPointsAt(route, GenericDF); !ok || !strings.Contains(line, "owner-gated") {
		t.Fatalf("the arrow's words must point at the row they name, got %q ok=%v", line, ok)
	}

	_, nowhere, _ := splitRoute("4. Lens soak **→ routed: TODO_LIST zephyr-quartz widget home row**", living.docs)
	if _, ok := living.arrowPointsAt(nowhere, GenericDF); ok {
		t.Fatal("arrow words naming no row must point nowhere")
	}
}

// TestArrowGrammarIsNoEvidence: an arrow's grammar words name the
// relation and the shape, never the destination. A living line carrying
// only "routed", "row" and "section" verifies no route — otherwise every
// arrow would resolve to any TODO line that says "row".
func TestArrowGrammarIsNoEvidence(t *testing.T) {
	t.Parallel()

	living := routeCorpus([]string{
		"# todo",
		"- routed row for the section sweep",
	}, "TODO_LIST.md")

	_, grammar, _ := splitRoute("4. Lens soak **→ routed: TODO_LIST row section**", living.docs)
	if _, ok := living.arrowPointsAt(grammar, GenericDF); ok {
		t.Fatal("an arrow made of grammar words alone must point nowhere")
	}

	_, one, _ := splitRoute("4. Lens soak **→ routed: TODO_LIST sweep row**", living.docs)
	if line, ok := living.arrowPointsAt(one, GenericDF); !ok || !strings.Contains(line, "sweep") {
		t.Fatalf("one content word naming one living line resolves, got %q ok=%v", line, ok)
	}
}

func TestRouteReasonsNameDocTitleAndRemedy(t *testing.T) {
	t.Parallel()

	stale := Route{
		Tail:  `routed to TODO_LIST Hygiene section, the "Ratify the verdict" row`,
		Doc:   "TODO_LIST.md",
		Title: "Ratify the verdict",
	}
	if reason := stale.staleReason(); !strings.HasPrefix(reason,
		`routed title not found in TODO_LIST.md: "Ratify the verdict" (stale arrow`) {
		t.Fatalf("stale reason = %q", reason)
	}

	unquoted := Route{Tail: "routed: TODO_LIST Google rows", Doc: "TODO_LIST.md"}
	if reason := unquoted.looseReason("missing tokens: gcp people"); reason !=
		`route names no quoted row title and its words point at no living row; missing tokens: gcp people; pin the row: → routed to TODO_LIST.md <section> section, the "<row title>" row` {
		t.Fatalf("unquoted reason = %q", reason)
	}

	outside := Route{Tail: "routed: InboxClean repo debt"}
	if reason := outside.looseReason("missing tokens: timer skew"); reason !=
		"route names no living doc and its words point at no living row; missing tokens: timer skew; "+
			"harvest the item into one, or exempt it with <!-- fresh:skip -->" {
		t.Fatalf("no-living-doc reason = %q", reason)
	}
}

func TestRouteShapeSaysWhatTheCheckMakesOfAnArrow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		route Route
		want  string
	}{
		{Route{Doc: "TODO_LIST.md", Title: "T"}, "exact: passes while the quoted title is in the living docs"},
		{
			Route{Doc: "TODO_LIST.md"},
			"loose: names no quoted row title — passes while the arrow's words point at one living row",
		},
		{Route{}, "loose: names no living doc — passes while the arrow's words point at one living row"},
	}

	for _, tc := range tests {
		if got := routeShape(tc.route); !strings.HasPrefix(got, tc.want) {
			t.Errorf("routeShape(%+v) = %q, want it to start with %q", tc.route, got, tc.want)
		}
	}
}
