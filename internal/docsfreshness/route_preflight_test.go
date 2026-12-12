package docsfreshness

import (
	"strings"
	"testing"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// TestPreFlightBindsARouteByItsQuotedTitle: the bind leg of a pre-flight
// is how a routing session learns its new TODO row really closes a report
// item. A candidate line carrying the quoted title binds the stale route
// and is named as the line that did it.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestPreFlightBindsARouteByItsQuotedTitle(t *testing.T) {
	root := routeRoot(
		t,
		"1. Ratify the recorded defaults **→ routed to TODO_LIST Hygiene section, the \"Ratify the 2026-09-28 recorded defaults\" row**\n",
		"- [ ] an unrelated backlog row",
	)

	candidate := "- [ ] **ratify the 2026-09-28 recorded defaults** (owner lane)"

	out := gatecli.CaptureOutput(func() int {
		return PreFlight(root, []string{candidate}, nil, false, false, DefaultSettings())
	})

	if out.Code != gatecli.ExitClean {
		t.Fatalf("a line carrying the quoted title must be SAFE, got rc %d (output:\n%s)", out.Code, out.Stdout)
	}

	for _, want := range []string{
		"binds: [2026-09-02_00-00_ROUTES.md]",
		"via candidate: " + candidate,
	} {
		if !strings.Contains(out.Stdout, want) {
			t.Fatalf("the bind leg must report %q, got:\n%s", want, out.Stdout)
		}
	}
}

// TestPreFlightRenamingARowStalesItsArrows is the 2026-11-20 incident as
// a write-time guard: one TODO row rename left nine arrows pointing
// nowhere. Rewrite-mode now sees the flip BEFORE it lands — the same
// candidate is SAFE as a plain addition (a new line cannot remove a
// title) and WOULD-DRIFT as the replacement of the line that carries one.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestPreFlightRenamingARowStalesItsArrows(t *testing.T) {
	const (
		oldRow   = "- [ ] **ratify the modularization verdict** (owner lane)"
		newTitle = `1. Ratify the modularization verdict **→ routed to TODO_LIST Hygiene section, the "Ratify the modularization verdict" row**` + "\n"
	)

	root := routeRoot(t, newTitle, oldRow)

	candidate := "- [ ] **ratify the modularisation verdict** (renamed row)"

	addition := gatecli.CaptureOutput(func() int {
		return PreFlight(root, []string{candidate}, nil, false, false, DefaultSettings())
	})

	if addition.Code != gatecli.ExitClean {
		t.Fatalf("an added line cannot stale a route, got rc %d (output:\n%s)", addition.Code, addition.Stdout)
	}

	rewrite := gatecli.CaptureOutput(func() int {
		return PreFlight(root, []string{candidate}, []string{oldRow}, false, false, DefaultSettings())
	})

	if rewrite.Code != gatecli.ExitFindings {
		t.Fatalf(
			"replacing the row a route names must be UNSAFE, got rc %d (output:\n%s)",
			rewrite.Code,
			rewrite.Stdout,
		)
	}

	for _, want := range []string{
		"WOULD-DRIFT [2026-09-02_00-00_ROUTES.md]",
		`routed title not found in TODO_LIST.md: "Ratify the modularization verdict"`,
	} {
		if !strings.Contains(rewrite.Stdout, want) {
			t.Fatalf("the rewrite-mode replay must report %q, got:\n%s", want, rewrite.Stdout)
		}
	}
}

// TestPreFlightBindsALooseRouteByItsWords: the bind leg of a pre-flight
// for the fleet's prose arrow. A candidate line that the arrow's words
// name turns a DRIFT item into a harvested one and is reported as the
// line that did it; replacing the row a loose arrow points at with one
// its words no longer name is refused BEFORE it lands.
//
//nolint:paralleltest // stdout swap is unsafe under t.Parallel()
func TestPreFlightBindsALooseRouteByItsWords(t *testing.T) {
	const item = "1. Wire the zaphod-beeblebrox relay **→ routed: TODO_LIST Nightly section, the Google Contacts live-tail row**\n"

	drift := routeRoot(t, item, "- [ ] an unrelated backlog row")

	bind := gatecli.CaptureOutput(func() int {
		return PreFlight(drift, []string{issueRouteRow}, nil, false, false, DefaultSettings())
	})

	if bind.Code != gatecli.ExitClean {
		t.Fatalf("a line the arrow's words name must be SAFE, got rc %d (output:\n%s)", bind.Code, bind.Stdout)
	}

	for _, want := range []string{
		"binds: [2026-09-02_00-00_ROUTES.md]",
		"via candidate: " + strings.ToLower(issueRouteRow),
	} {
		if !strings.Contains(bind.Stdout, want) {
			t.Fatalf("the bind leg must report %q, got:\n%s", want, bind.Stdout)
		}
	}

	pointed := routeRoot(t, item, issueRouteRow)

	rewrite := gatecli.CaptureOutput(func() int {
		return PreFlight(
			pointed,
			[]string{"- [ ] the contact sync, rewritten"},
			[]string{issueRouteRow},
			false,
			false,
			DefaultSettings(),
		)
	})

	if rewrite.Code != gatecli.ExitFindings {
		t.Fatalf(
			"replacing the row a loose arrow points at must be UNSAFE, got rc %d (output:\n%s)",
			rewrite.Code,
			rewrite.Stdout,
		)
	}

	if !strings.Contains(rewrite.Stdout,
		"route names no quoted row title and its words point at no living row") {
		t.Fatalf("the rewrite-mode replay must name the unverified route, got:\n%s", rewrite.Stdout)
	}
}
