package docsfreshness

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

var (
	// boldArrowRe is the writer's routed marker (`**→ verdict**`, the
	// docs-health skill's `r` kind): the arrow OPENS a bold span. A
	// pipeline arrow inside bold prose (`**push → deploy**`) never opens
	// with the glyph and stays prose.
	boldArrowRe = regexp.MustCompile(`\*\*→[^*]+\*\*`)
	// codeSpanRe matches inline code spans, doubled backticks first: an
	// arrow quoted inside backticks is prose ABOUT the grammar.
	codeSpanRe = regexp.MustCompile("``[^`]+``|`[^`]*`")
	// quotedRe matches a quoted span in straight or typographic double
	// quotes; group 1 is the text between them.
	quotedRe = regexp.MustCompile(`["“]([^"”]+)["”]`)
	// spaceRunRe collapses the whitespace runs foldTitle neutralises —
	// ASCII and Unicode space separators alike (a pasted NBSP is a wrap,
	// not a different row).
	spaceRunRe = regexp.MustCompile(`[\s\p{Zs}]+`)
)

const (
	// plainArrow is the hand-routed form. The word after the glyph is
	// what separates a route from the prose arrows reports use for
	// pipelines ("regen → prove → commit", "companies → contacts").
	plainArrow = "→ routed"
	// routeHintLines bounds the living lines a stale route names as the
	// likely home of a renamed row.
	routeHintLines = 2
	// docNameForms is how many tokens a living doc's name yields: the
	// file name and its stem.
	docNameForms = 2
)

// routeMajority is the share of a stale title's tokens a living line must
// carry to be named as the row's likely new home: at least half.
const routeMajority = 2

// routeGrammarTokens are an arrow's own grammar: the relation it asserts
// and the shape it names, never the destination. Like the living docs'
// names they are no evidence of a row.
//
//nolint:gochecknoglobals // the arrow grammar's fixed vocabulary, same class as the stopword table
var routeGrammarTokens = []string{
	"routed",
	"row",
	"section",
}

// Route is the claim a routed arrow makes about an item: it now lives at
// a row of a living doc.
type Route struct {
	Tail  string // the arrow's own words after the glyph, bold marks removed
	Doc   string // the living doc the arrow names (its configured file name); "" when it names none
	Title string // the row title the arrow quotes (its last quoted span); "" when it quotes none
}

// exact reports whether the arrow states its destination exactly: a
// living doc plus the row title to look for. Only an exact route can be
// held to a title; every other route is loose (routeVerdict).
func (r Route) exact() bool {
	return r.Doc != "" && r.Title != ""
}

// staleReason is the finding of an exact route whose title the living
// docs no longer carry.
func (r Route) staleReason() string {
	return fmt.Sprintf(
		"routed title not found in %s: %q (stale arrow — re-point it at the row's current title, "+
			"or strike the item done with evidence)",
		r.Doc,
		gatecli.Truncate(r.Title, reasonMax),
	)
}

// looseReason is the finding of a loose route that verified nothing (its
// words point at no living row) over an item whose own words did not
// harvest either; tokenReason is their verdict. Each remedy closes the
// item the honest way: an exact arrow, a real harvest, or the skip
// marker.
func (r Route) looseReason(tokenReason string) string {
	if r.Doc == "" {
		return fmt.Sprintf(
			"route names no living doc and its words point at no living row; %s; "+
				"harvest the item into one, or exempt it with %s -->",
			tokenReason,
			SkipMarker,
		)
	}

	return fmt.Sprintf(
		`route names no quoted row title and its words point at no living row; %s; pin the row: → routed to %s <section> section, the "<row title>" row`,
		tokenReason,
		r.Doc,
	)
}

// RoutedArrow reports where the first routed arrow of an item starts —
// the byte offset of its `**→` (the writer's r-marker) or `→ routed` (a
// hand-routed row) — and whether the item carries one at all. It is THE
// definition of "routed" for every gate that reads an arrow: the rows
// gate counts the same arrow as ROUTED, so the two gates cannot drift
// apart on what a route is.
func RoutedArrow(text string) (int, bool) {
	view := blankCodeSpans(text)

	if at := boldArrowRe.FindStringIndex(view); at != nil {
		return at[0], true
	}

	if at := strings.Index(view, plainArrow); at >= 0 {
		return at, true
	}

	return 0, false
}

// blankCodeSpans returns text with every inline code span blanked out,
// byte for byte: the result has the layout of the original, so an offset
// found in it is an offset into the original.
func blankCodeSpans(text string) string {
	masked := []byte(text)

	for _, span := range codeSpanRe.FindAllStringIndex(text, -1) {
		for i := span[0]; i < span[1]; i++ {
			masked[i] = ' '
		}
	}

	return string(masked)
}

// splitRoute splits an open item at its routed arrow: head is the item's
// own words before it, the Route the arrow's claim. An item without an
// arrow is its own head.
func splitRoute(item string, livingDocs []string) (string, Route, bool) {
	at, ok := RoutedArrow(item)
	if !ok {
		return item, Route{}, false
	}

	return strings.TrimSpace(item[:at]), parseRoute(item[at:], livingDocs), true
}

// parseRoute reads one arrow's claim. The arrow runs to the end of the
// item: a route is appended after the item text, and a bold span may
// close before the destination does (`**→ routed** to TODO`).
func parseRoute(arrow string, livingDocs []string) Route {
	tail := strings.TrimSpace(strings.TrimPrefix(strings.ReplaceAll(arrow, "**", ""), "→"))

	return Route{
		Tail:  tail,
		Doc:   namedLivingDoc(tail, livingDocs),
		Title: lastQuoted(tail),
	}
}

// lastQuoted is the row title an arrow quotes: its LAST quoted span. The
// house style quotes one title; the older two-quote form names the
// section first (`"Section" "Row title" row`), and the row title is the
// one a route must resolve.
func lastQuoted(text string) string {
	var title string

	for _, quoted := range quotedRe.FindAllStringSubmatch(text, -1) {
		if inner := strings.TrimSpace(quoted[1]); inner != "" {
			title = inner
		}
	}

	return title
}

// namedLivingDoc is the configured living doc an arrow names by file
// name or by stem (TODO_LIST.md, TODO_LIST, todos): "" when it names
// none — a route into a sibling repo or a planning doc leaves the living
// docs.
func namedLivingDoc(text string, livingDocs []string) string {
	lower := strings.ToLower(text)

	for _, name := range livingDocs {
		base := strings.ToLower(filepath.Base(name))
		stem := strings.TrimSuffix(base, strings.ToLower(filepath.Ext(name)))

		if containsWord(lower, base) || containsWord(lower, stem) {
			return name
		}
	}

	return ""
}

// containsWord reports whether needle sits in text as a whole word, so a
// living doc named "todos" does not match "todoss".
func containsWord(text, needle string) bool {
	if needle == "" {
		return false
	}

	isWordByte := func(b byte) bool {
		return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
	}

	for at := 0; at < len(text); {
		rel := strings.Index(text[at:], needle)
		if rel < 0 {
			return false
		}

		at += rel

		end := at + len(needle)

		if (at == 0 || !isWordByte(text[at-1])) && (end == len(text) || !isWordByte(text[end])) {
			return true
		}

		at = end
	}

	return false
}

// foldTitle is the loose key a quoted title still matches a living line
// under: case, typographic quotes and whitespace runs are an editor's
// fingerprint, not a different row.
func foldTitle(text string) string {
	text = strings.ToLower(text)

	text = strings.Map(func(r rune) rune {
		switch r {
		case '“', '”':
			return '"'
		case '‘', '’':
			return '\''
		}

		return r
	}, text)

	return strings.TrimSpace(spaceRunRe.ReplaceAllString(text, " "))
}

// lineCarriesTitle reports whether one lowercased living line carries the
// quoted title: raw substring first, then under foldTitle.
func lineCarriesTitle(line, title string) bool {
	needle := strings.ToLower(strings.TrimSpace(title))
	if needle == "" {
		return false
	}

	return strings.Contains(line, needle) || strings.Contains(foldTitle(line), foldTitle(title))
}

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
