package docsfreshness

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// candidatesError is the package's static error type: readCandidates
// reports stdin failures as *candidatesError with the cause reachable
// through Unwrap.
type candidatesError struct {
	msg string
	err error
}

func (e *candidatesError) Error() string { return e.msg + ": " + e.err.Error() }

func (e *candidatesError) Unwrap() error { return e.err }

// readCandidates reads the --pre-flight candidate lines from stdin,
// dropping blank lines.
func readCandidates() ([]string, *candidatesError) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, &candidatesError{msg: "reading candidate lines from stdin", err: err}
	}

	var candidate []string

	for line := range strings.SplitSeq(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			candidate = append(candidate, line)
		}
	}

	return candidate, nil
}

// LivingDocsLines reads the named living docs under root into the
// raw-line corpus: every line lowercased. The freshness harvest and the
// routing triage share this corpus shape — both token machineries (the
// GenericDF bar) are tuned against RAW lowercase lines, so there must be
// exactly one reader.
func LivingDocsLines(root string, names []string) []string {
	var lines []string

	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue //nolint:erraudit // a not-yet-existing living doc simply contributes no lines
		}

		for line := range strings.SplitSeq(string(data), "\n") {
			lines = append(lines, strings.ToLower(line))
		}
	}

	return lines
}

// Corpus is the prepared living-docs corpus: raw lowercased lines,
// their squashed keys, and the per-token match caches. The freshness
// harvest and the routing triage share this one preparation so the two
// gates cannot disagree about what "present in the living docs" means
// (the 2026-11-04 dedup: docsrouting grew its own tokenIn/
// squashContains/livingLineCount with a subtly different squash-arm
// length condition; both now ride this type).
//
// The caches are the 2026-11-05 audit-all cliff fix (CV: 1,643 reports ×
// ~2,000 living lines made every tokenPresent/tokenDF call a full
// linear rescan, and the same tokens recur across every report): both
// Contains and Count are pure functions of (token, lines, squashed), so
// memoizing per prepared corpus cannot change a verdict — the parity
// goldens pin that byte-for-byte. The maps are deliberately
// unsynchronized: the gate path is single-goroutine by contract
// (gatecli.CaptureOutput swaps process-global stdout; no parallelism
// inside a gate).
type Corpus struct {
	lines    []string
	squashed []string
	// docs names the living-doc files the lines were read from, in
	// config order; nil for a hand-built corpus. A routed arrow resolves
	// against these names (issue #14): an arrow that names none of them
	// leaves the living docs and cannot be checked here.
	docs     []string
	present  map[string]bool  // token -> Contains verdict (memoized)
	df       map[string]int   // token -> raw-line document frequency (memoized)
	hits     map[string][]int // token -> living-line indexes matching it (memoized, SameLineQuorum's index)
}

// NewCorpus prepares raw (already lowercased) lines for token matching.
func NewCorpus(lines []string) Corpus {
	return Corpus{
		lines:    lines,
		squashed: squashLines(lines),
		present:  map[string]bool{},
		df:       map[string]int{},
		hits:     map[string][]int{},
	}
}

// LivingDocsCorpus is LivingDocsLines prepared for token matching, and
// remembers which living docs it was read from.
func LivingDocsCorpus(root string, names []string) Corpus {
	corpus := NewCorpus(LivingDocsLines(root, names))
	corpus.docs = slices.Clone(names)

	return corpus
}

// withLines prepares a sibling corpus over other lines — the pre-flight
// replay's candidate-augmented or rewrite-trimmed corpus — so a routed
// arrow resolves against the same living-doc names as in the base.
func (c Corpus) withLines(lines []string) Corpus {
	sibling := NewCorpus(lines)
	sibling.docs = c.docs

	return sibling
}

// Contains reports whether the token is present in the corpus: raw
// substring match first, then the hyphen/space-collapsed key when the KEY
// is long enough to carry it — the harvest's reference semantics. The
// verdict is memoized per corpus; the underlying tokenPresent scan is
// unchanged.
func (c *Corpus) Contains(token string) bool {
	if c.present == nil {
		c.present = map[string]bool{}
	}

	if v, ok := c.present[token]; ok {
		return v
	}

	v := tokenPresent(token, c.lines, c.squashed)
	c.present[token] = v

	return v
}

// Count is the raw-line document frequency: how many lines contain the
// token as a substring. Genericity counts stay on RAW lines: GenericDF
// was tuned against raw substring counts, and squashed counting inflates
// them (words join across boundaries). The count is memoized per corpus.
func (c *Corpus) Count(token string) int {
	if c.df == nil {
		c.df = map[string]int{}
	}

	if v, ok := c.df[token]; ok {
		return v
	}

	v := tokenDFOver(c.lines)(token)
	c.df[token] = v

	return v
}

// lineHits is the memoized inverted index backing SameLineQuorum: the
// living-line indexes whose line matches the token under the shared
// lineMatchesToken predicate (raw or squashed arm). Presence and DF stay
// separate verdicts; this index answers WHERE a token lives, which is
// what the same-line quorum needs. Memoized per corpus like present/df.
func (c *Corpus) lineHits(token string) []int {
	if c.hits == nil {
		c.hits = map[string][]int{}
	}

	if v, ok := c.hits[token]; ok {
		return v
	}

	var idx []int

	key := Squash(token)

	for i := range c.lines {
		if lineMatchesKey(token, key, c.lines[i], c.squashed[i]) {
			idx = append(idx, i)
		}
	}

	c.hits[token] = idx

	return idx
}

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

// loadLivingDocs reads the configured living docs into the comparison
// corpus: lowercased raw lines, their squashed keys, the raw-line token
// document frequency, and the per-token match caches every replay
// (freshness, audit-all, pre-flight) shares.
func loadLivingDocs(root string, settings Settings) Corpus {
	return LivingDocsCorpus(root, settings.livingDocs())
}

// tokenDFOver is the raw-line document-frequency counter: how many
// living-doc lines contain the token as a substring. Genericity counts
// stay on RAW lines: GenericDF = 8 was tuned 2026-09-22 against raw
// substring counts, and squashed counting inflates them (words join
// across boundaries) — measured as a false DRIFT on a resolved item the
// same day this landed.
func tokenDFOver(lines []string) func(string) int {
	return func(token string) int {
		n := 0

		for _, line := range lines {
			if strings.Contains(line, token) {
				n++
			}
		}

		return n
	}
}

// statusReports lists every replayable report: the configured report dir
// plus its archived subdir, oldest first — the corpus --audit-all and
// --pre-flight replay. The audit_corpus config knob scopes it: the
// default "all" keeps both globs (the historical behavior), "unarchived"
// drops the archived subdir so a repo's archived backlog stops moving
// the unharvested count with unrelated living-doc prose edits.
func statusReports(root string, settings Settings) []string {
	reports, _ := filepath.Glob(
		settings.reportGlobPath(root),
	) //nolint:erraudit // constant pattern cannot be malformed
	sort.Strings(reports)

	if settings.auditCorpus() == "unarchived" {
		return reports
	}

	archived, _ := filepath.Glob(
		settings.archivedGlobPath(root),
	) //nolint:erraudit // constant pattern cannot be malformed
	sort.Strings(archived)

	return append(reports, archived...)
}
