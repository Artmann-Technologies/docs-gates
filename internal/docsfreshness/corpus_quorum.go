package docsfreshness

import (
	"slices"
)

// matchedToken is one distinct item token that matches the corpus,
// with its hit list and distinctive verdict precomputed.
type matchedToken struct {
	text string
	hits []int
	dist bool
}

// uniqMatchedTokens collapses repeat spellings (their DF and hit list
// are the same) and drops tokens that match no living line.
func (c *Corpus) uniqMatchedTokens(toks []string, genericDF int) []matchedToken {
	uniq := make([]matchedToken, 0, len(toks))

	for _, tok := range toks {
		dup := false

		for i := range uniq {
			if uniq[i].text == tok {
				dup = true

				break
			}
		}

		if dup {
			continue
		}

		hits := c.lineHits(tok)
		if len(hits) == 0 {
			continue
		}

		uniq = append(uniq, matchedToken{
			text: tok,
			hits: hits,
			dist: c.Count(tok) < genericDF,
		})
	}

	return uniq
}

// distinctiveLines is the ascending, deduplicated union of the
// distinctive tokens' hit lists: every line that could possibly satisfy
// the same-line bar (which demands a distinctive co-match) — and an
// empty result means the item fails without walking anything.
func distinctiveLines(uniq []matchedToken) []int {
	var cand []int

	for u := range uniq {
		if uniq[u].dist {
			cand = append(cand, uniq[u].hits...)
		}
	}

	if len(cand) == 0 {
		return nil
	}

	slices.Sort(cand)

	return slices.Compact(cand)
}

// SameLineQuorum is the fail-closed harvest bar (2026-11-24): a matched
// item is represented only when ONE shared living line carries at least
// need of its tokens, one of those same-line matches distinctive
// (DF < genericDF). Corpus-wide token overlap is coincidence, not a
// harvest — two common words landing on two different rows never routed
// anything (the 11-24 audit: a 50-item report scored FRESH on incidental
// tokens). ok=false means no single line carries the quorum with a
// distinctive token; the returned match names the tokens of the first
// (lowest-index) line that does, so callers can attribute.
func (c *Corpus) SameLineQuorum(toks []string, need int, genericDF int) ([]string, string, bool) {
	uniq := c.uniqMatchedTokens(toks, genericDF)
	if len(uniq) == 0 {
		return nil, "", false
	}

	// Seed candidates from the DISTINCTIVE tokens' hit lists only (see
	// distinctiveLines): the bar demands one same-line distinctive match,
	// so a passing line is always in some distinctive token's list, and
	// an item with no distinctive token at all fails without walking
	// anything. Each other token answers membership by binary search —
	// no per-item pair materialization, no sort (the CV-shaped replay
	// calls this once per item and the pair sort dominated its profile).
	cand := distinctiveLines(uniq)

	found := make([]int, 0, len(uniq))

	for _, li := range cand {
		found = found[:0]

		for ui := range uniq {
			if _, hit := slices.BinarySearch(uniq[ui].hits, li); hit {
				found = append(found, ui)
			}
		}

		if len(found) < need {
			continue
		}

		if !anyDistinctive(uniq, found) {
			continue
		}

		matched := make([]string, 0, len(found))

		for _, ui := range found {
			matched = append(matched, uniq[ui].text)
		}

		return matched, c.lines[li], true
	}

	return nil, "", false
}

// anyDistinctive reports whether any of the candidate-token indexes
// carries the distinctive verdict.
func anyDistinctive(uniq []matchedToken, found []int) bool {
	for _, ui := range found {
		if uniq[ui].dist {
			return true
		}
	}

	return false
}
