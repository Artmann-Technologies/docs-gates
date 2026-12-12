package docsfreshness

import (
	"strings"
	"testing"
)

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
