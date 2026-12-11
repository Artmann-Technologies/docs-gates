package docsfreshness

import (
	"fmt"
	"strings"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

const (
	// SkipMarker is a PREFIX, not the full tag: both the bare
	// `<!-- fresh:skip -->` and the documented suffixed form
	// `<!-- fresh:skip: reason -->` must exempt an item. The 2026-10-25
	// audit drift burned on exactly this: reports carried suffixed
	// markers (e.g. "already routed in TODO_LIST") while the byte-exact
	// substring match silently ignored them, resurfacing routed items
	// as unharvested.
	SkipMarker = "<!-- fresh:skip"
	// GenericDF is the genericity threshold: a token appearing on >= this many
	// separate lines of TODO_LIST+ROADMAP is "generic" — matched by accident,
	// not by harvest. Tuned 2026-09-22 by replaying all 29 historical §f
	// sections — 8 catches every known-unharvested weak pass while the newest
	// report stays FRESH.
	GenericDF = 8

	// An item passes when at least this many of its tokens match the living
	// docs; items with fewer tokens pass on their single token.
	matchQuorum = 2

	// Display truncations (drift reasons, item text).
	reasonMax = 100
	itemMax   = 120
)

// CheckReport returns the open §f items of one report that the living docs
// do not reflect, as (item, reason) pairs. The settings carry the
// distinctive-token bar.
func CheckReport(report string, living Corpus, settings Settings) [][2]string {
	section := ExtractSectionF(report)
	if section == "" {
		return nil
	}

	var findings [][2]string

	for _, item := range ExtractItems(section) {
		if isExemptItem(item) {
			continue
		}

		if reason := itemVerdict(item, living, settings.df()); reason != "" {
			findings = append(findings, [2]string{item, reason})
		}
	}

	return findings
}

// itemVerdict returns the drift reason for one open item, "" when the living
// docs reflect it. An item carrying a routed arrow is judged by its route
// (routeVerdict); every other item by the token bar (tokenVerdict).
func itemVerdict(item string, living Corpus, genericDF int) string {
	if head, route, routed := splitRoute(item, living.docs); routed {
		return routeVerdict(head, route, living, genericDF)
	}

	return tokenVerdict(item, living, genericDF)
}

// routeVerdict is issue #14's third closure, and the only one with a
// check behind it: the arrow is a claim, and the item passes only while
// the claim holds.
//
// An EXACT route (a living doc plus a quoted row title) is judged by that
// title alone: it passes while a living-doc line carries the title and is
// a finding the day the row is renamed or gone, whatever the item's own
// words do — an arrow pointing nowhere must not read as harvested.
//
// A LOOSE route (no quoted title, or no living doc named: the fleet's
// writers name section and row in prose) is verified while its own words
// point at ONE living line under the harvest bar: the destination is
// findable, though not pinned to a row. The item's words are never mixed
// into that quorum, and the arrow's are never mixed into the item's — the
// mix was the coincidence pass, whole §f sections reaching FRESH on arrow
// vocabulary.
//
// A loose route that verified nothing leaves the item an ordinary open
// item: its own words must harvest, or the finding names their verdict
// and the arrow shape that would pin the row.
func routeVerdict(head string, route Route, living Corpus, genericDF int) string {
	if route.exact() {
		if _, found := living.RouteLine(route.Title); found {
			return ""
		}

		return route.staleReason()
	}

	if _, pointed := living.arrowPointsAt(route, genericDF); pointed {
		return ""
	}

	if reason := tokenVerdict(head, living, genericDF); reason != "" {
		return route.looseReason(reason)
	}

	return ""
}

// judgedText is the vocabulary the token bar can judge for an open item:
// the item itself; behind a loose route the item's own words plus the
// arrow's destination words (each side can carry the verdict alone, so
// both are claimed); nothing at all when an exact route's quoted title
// decides alone.
func judgedText(item string, livingDocs []string) string {
	head, route, routed := splitRoute(item, livingDocs)
	if !routed {
		return item
	}

	if route.exact() {
		return ""
	}

	return strings.TrimSpace(head + " " + strings.Join(arrowEvidenceTokens(route, livingDocs), " "))
}

// tokenVerdict is the drift reason for one text under the token bar, ""
// when the living docs reflect it: enough tokens matched on ONE shared
// living line, at least one of them distinctive. The same-line rule is
// the 2026-11-24 fail-closed fix: an item whose tokens match two
// DIFFERENT living lines passed for three months as coincidence (the
// 11-24 audit's 50-item FRESH report).
func tokenVerdict(text string, living Corpus, genericDF int) string {
	toks := Tokens(text)
	if len(toks) == 0 {
		return ""
	}

	need := matchQuorum
	if len(toks) < matchQuorum {
		need = 1
	}

	var found []string

	for _, t := range toks {
		if living.Contains(t) {
			found = append(found, t)
		}
	}

	if len(found) < need {
		return "missing tokens: " + gatecli.Truncate(strings.Join(missingTokens(toks, found), " "), reasonMax)
	}

	if !hasDistinctive(found, living.Count, genericDF) {
		return fmt.Sprintf(
			"only generic tokens matched: %s (each appears on >= %d lines — accidental overlap, "+
				"not a harvest)",
			gatecli.Truncate(strings.Join(found, " "), reasonMax),
			genericDF,
		)
	}

	if _, _, ok := living.SameLineQuorum(toks, need, genericDF); !ok {
		return fmt.Sprintf(
			"tokens never share one living line: %s (each matches somewhere, never together — "+
				"coincidence, not a harvest)",
			gatecli.Truncate(strings.Join(found, " "), reasonMax),
		)
	}

	return ""
}

// attributionExamples is how many example living lines a matched token
// shows in the harvest attributions (two suffice to see the pattern).
const attributionExamples = 2

// culpritLimit caps the per-item attribution list (a 7-candidate batch can
// match several generic tokens on several lines — the first entries name
// the reword targets, the rest is noise).
const culpritLimit = 6

// harvestAttributions names, for a FAILING item, where its anchors live
// instead of naming bare tokens — the preflight's culprit attribution
// (preflight-culprit) extended to the harvest findings themselves. A
// routed item shows its route check (and, behind a loose route, the
// token table of the item's own words); any other item shows each
// matched token with its living-docs DF and up to two example lines.
func harvestAttributions(
	item string,
	living Corpus,
	genericDF int,
) []string {
	head, route, routed := splitRoute(item, living.docs)
	if !routed {
		return tokenAttributions(item, living, genericDF)
	}

	out := routeLines(route, living, genericDF, "  ")
	if route.exact() {
		return out
	}

	return append(out, tokenAttributions(head, living, genericDF)...)
}

// tokenAttributions lists, for a FAILING text, each matched token with
// its living-docs DF and up to two example lines. Bounded by
// culpritLimit.
func tokenAttributions(
	item string,
	living Corpus,
	genericDF int,
) []string {
	var out []string

	seen := map[string]bool{}

	for _, t := range Tokens(item) {
		if seen[t] || !living.Contains(t) {
			continue
		}

		seen[t] = true

		d := living.Count(t)

		label := fmt.Sprintf("  matched: %s (DF %d", t, d)
		if d >= genericDF {
			label += ", generic"
		}

		label += ")"

		out = append(out, label)

		shown := 0

		for _, line := range living.lines {
			if !strings.Contains(line, t) {
				continue
			}

			out = append(out, "    line: "+gatecli.Truncate(line, reasonMax))

			shown++

			if shown == attributionExamples {
				break
			}
		}

		if len(out) >= culpritLimit {
			break
		}
	}

	return out
}

// culpritAttributions names the candidate lines that carry a match of one
// of the item's now-generic tokens — TODO preflight-culprit (the
// 2026-10-13 filename chase burned two guess rounds because the
// boundary-token report names TOKENS, never the LINE carrying them, and
// a hyphen/space spelling matches without moving the raw DF count at
// all). Squash-only matches are marked: they are the silent class.
func culpritAttributions(
	item string,
	candLower, candSquashed []string,
	modDF func(string) int,
	genericDF int,
) []string {
	var out []string

	seen := map[string]bool{}

	for _, t := range Tokens(item) {
		if modDF(t) < genericDF {
			continue
		}

		key := Squash(t)

		for i := range candLower {
			raw := strings.Contains(candLower[i], t)
			sq := len(key) >= MinTokenLen && strings.Contains(candSquashed[i], key)

			if !raw && !sq {
				continue
			}

			label := fmt.Sprintf("candidate #%d token %q", i+1, t)

			if sq && !raw {
				label += " (hyphen/space spelling — invisible to the raw DF count)"
			}

			if !seen[label] {
				seen[label] = true
				out = append(out, label)
			}
		}
	}

	if len(out) > culpritLimit {
		out = append(out[:culpritLimit], fmt.Sprintf("… %d more", len(out)-culpritLimit))
	}

	return out
}
