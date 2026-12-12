package docsfreshness

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// RouteLine resolves a quoted route title against the living docs: the
// first living line carrying it, as a raw substring first and then under
// foldTitle. The search covers every living doc, not only the one the
// arrow names — a row purged into CHANGELOG or parked in ROADMAP still
// reflects its item, the reason CHANGELOG counts for the token bar too
// (the 2026-09-23 just-done flip). ok=false means the title is nowhere
// in the living docs.
func (c *Corpus) RouteLine(title string) (string, bool) {
	needle := strings.ToLower(strings.TrimSpace(title))
	if needle == "" {
		return "", false
	}

	for _, line := range c.lines {
		if strings.Contains(line, needle) {
			return line, true
		}
	}

	// The folded pass runs only when the raw one missed, so it costs a
	// stale title one sweep and every healthy route nothing.
	folded := foldTitle(title)

	for _, line := range c.lines {
		if strings.Contains(foldTitle(line), folded) {
			return line, true
		}
	}

	return "", false
}

// nearestRouteLines names up to routeHintLines living lines that carry
// most of a stale title's tokens — where a renamed row most likely lives
// (nine arrows went stale on one row rename, 2026-11-20). A title no line
// shares is a row that was never harvested, not a rename: nil.
func (c *Corpus) nearestRouteLines(title string) []string {
	toks := slices.Compact(slices.Sorted(slices.Values(Tokens(title))))
	if len(toks) == 0 {
		return nil
	}

	type shared struct {
		score int
		line  string
	}

	need := max(1, (len(toks)+1)/routeMajority)

	var hits []shared

	for i, line := range c.lines {
		score := 0

		for _, tok := range toks {
			if lineMatchesKey(tok, Squash(tok), line, c.squashed[i]) {
				score++
			}
		}

		if score >= need {
			hits = append(hits, shared{score: score, line: line})
		}
	}

	slices.SortStableFunc(hits, func(a, b shared) int { return cmp.Compare(b.score, a.score) })

	if len(hits) > routeHintLines {
		hits = hits[:routeHintLines]
	}

	var out []string

	for _, hit := range hits {
		out = append(out, hit.line)
	}

	return out
}

// arrowPointsAt answers whether an arrow's own words point at ONE living
// line under the harvest bar (same-line quorum, one distinctive match):
// the row the arrow means, found by its words. For a loose route this IS
// the check (routeVerdict): the destination must be findable in the
// living docs. The living docs' own names are not evidence — they name a
// file, not a row — and neither is the arrow's grammar.
func (c *Corpus) arrowPointsAt(route Route, genericDF int) (string, bool) {
	kept := arrowEvidenceTokens(route, c.docs)

	need := matchQuorum
	if len(kept) < matchQuorum {
		need = 1
	}

	_, line, ok := c.SameLineQuorum(kept, need, genericDF)

	return line, ok
}

// arrowEvidenceTokens is an arrow's destination vocabulary: its tokens
// minus the living docs' names and the arrow's own grammar — the words a
// loose route is held to.
func arrowEvidenceTokens(route Route, livingDocs []string) []string {
	toks := Tokens(route.Tail)
	kept := make([]string, 0, len(toks))

	docNames := livingDocNameTokens(livingDocs)

	for _, tok := range toks {
		if !slices.Contains(docNames, tok) && !slices.Contains(routeGrammarTokens, tok) {
			kept = append(kept, tok)
		}
	}

	return kept
}

// livingDocNameTokens lists the tokens each living doc's file name and
// stem produce, lowercased: the names an arrow must not be credited for.
func livingDocNameTokens(names []string) []string {
	out := make([]string, 0, docNameForms*len(names))

	for _, name := range names {
		base := strings.ToLower(filepath.Base(name))
		out = append(out, base, strings.TrimSuffix(base, strings.ToLower(filepath.Ext(name))))
	}

	return out
}

// routeLines renders a route for a finding's attributions (indent "  ")
// or an explain table (indent "    "): the arrow itself, then what the
// check made of it.
func routeLines(route Route, living Corpus, genericDF int, indent string) []string {
	detail := routeDetail(route, living, genericDF)

	out := make([]string, 0, 1+len(detail))
	out = append(out, indent+"route: → "+route.Tail)

	for _, line := range detail {
		out = append(out, indent+"  "+line)
	}

	return out
}

// routeDetail is what the route check found, one clause per line.
func routeDetail(route Route, living Corpus, genericDF int) []string {
	if !route.exact() {
		lead := "loose route, names no quoted row title — verified while its own words " +
			"point at one living row, else the item's own words are judged"
		if route.Doc == "" {
			lead = fmt.Sprintf("loose route, names no living doc (%s) — verified while its own words "+
				"point at one living row, else the item's own words are judged", strings.Join(living.docs, ", "))
		}

		if line, ok := living.arrowPointsAt(route, genericDF); ok {
			return []string{lead, "arrow words point at a living row — quote its title to pin it: " +
				gatecli.Truncate(line, reasonMax)}
		}

		return []string{lead, "arrow words point at no living row — " +
			"the destination is missing, reworded, or named too generically"}
	}

	line, found := living.RouteLine(route.Title)
	if found {
		return []string{fmt.Sprintf("title %q found in the living docs: %s",
			route.Title, gatecli.Truncate(line, reasonMax))}
	}

	detail := []string{fmt.Sprintf("title %q found nowhere in the living docs (the arrow names %s)",
		gatecli.Truncate(route.Title, reasonMax), route.Doc)}

	nearest := living.nearestRouteLines(route.Title)
	if len(nearest) == 0 {
		return append(
			detail,
			"no living line shares most of the title's words — the row was never harvested or was reworded",
		)
	}

	for _, line := range nearest {
		detail = append(detail, "nearest living line: "+gatecli.Truncate(line, reasonMax))
	}

	return detail
}
