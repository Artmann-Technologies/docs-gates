package docsfreshness

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var (
	// SectionFRe matches a status report's §f heading (case-insensitive).
	// Routing shares this definition so both gates agree on where §f
	// begins — freshness harvests ONLY §f, routing skips ONLY §f; two
	// spellings of the boundary would let a report be harvested AND
	// triaged at once.
	SectionFRe = regexp.MustCompile(`(?i)^#{2,}\s*f\)`)
	// HeadingRe matches the 1-2-hash heading that closes a §f section
	// (see SectionFRe for why the definition is shared with routing).
	HeadingRe = regexp.MustCompile(`^#{1,2}\s`)
	proseRe   = regexp.MustCompile(`^\s*(\d+)[.)]\s+(.*)$`)
	rowRe     = regexp.MustCompile(`^\|\s*(~~\d+~~|\d+)\s*\|`)
	sepRowRe  = regexp.MustCompile(`^\|[-: ]+\|?\s*$`)
	// CheckboxRe matches a markdown task row and captures its tick state
	// (group 1: " " unticked, "x"/"X" ticked). Routing shares this
	// definition so the two gates cannot drift apart on what a checklist
	// row is (#16: three CRM reports held 129 open rows this way while
	// freshness extracted zero items and passed them as harvested).
	CheckboxRe = regexp.MustCompile(`^\s*[-*]\s+\[( |x|X)\]\s+(.*)$`)
	// tickedItemRe is the extracted-item prefix of a resolved checklist
	// row: ExtractItems keeps the marker in the item text.
	tickedItemRe = regexp.MustCompile(`^\s*[-*]\s+\[[xX]\]`)
)

// IsOpenCheckbox reports whether line is an UNTICKED markdown task row —
// the routing gate's "open actionable" test, defined here so one pattern
// decides it for both gates.
func IsOpenCheckbox(line string) bool {
	m := CheckboxRe.FindStringSubmatch(line)

	return m != nil && m[1] == " "
}

func NewestReport(root string, settings Settings) string {
	entries, err := filepath.Glob(settings.reportGlobPath(root))
	if err != nil || len(entries) == 0 {
		return ""
	}

	sort.Strings(entries)

	for _, entry := range slices.Backward(entries) {
		if info, err := os.Stat(entry); err == nil && info.Mode().IsRegular() {
			return entry
		}
	}

	return ""
}

func ExtractSectionF(report string) string {
	data, err := os.ReadFile(report)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	start := -1

	for i, line := range lines {
		if SectionFRe.MatchString(line) {
			start = i + 1

			break
		}
	}

	if start < 0 {
		return ""
	}

	var section []string

	for _, line := range lines[start:] {
		if HeadingRe.MatchString(line) {
			break
		}

		section = append(section, line)
	}

	return strings.Join(section, "\n")
}

func ExtractItems(section string) []string {
	var (
		items   []string
		current []string
	)

	flush := func() {
		if len(current) > 0 {
			text := strings.TrimSpace(strings.Join(current, " "))
			if text != "" {
				items = append(items, text)
			}

			current = nil
		}
	}

	for line := range strings.SplitSeq(section, "\n") {
		switch {
		case CheckboxRe.MatchString(line):
			flush()
			// Keep the marker: a ticked row ([x]) must ride the item
			// text so it is skipped as resolved (isExemptItem).
			current = append(current, strings.TrimSpace(line))
		case proseRe.MatchString(line):
			flush()

			current = append(current, strings.TrimSpace(line))
		case rowRe.MatchString(line):
			flush()
			// Keep the whole row: a struck number cell (~~5~~) must leave
			// its ~~ marker in the item text so it is skipped as resolved.
			current = append(current, strings.TrimSpace(line))
		case sepRowRe.MatchString(line) || strings.HasPrefix(line, "| #"):
			continue
		case strings.TrimSpace(line) != "":
			if len(current) > 0 {
				current = append(current, strings.TrimSpace(line))
			}
		default:
			flush()
		}
	}

	flush()

	return items
}

// isExemptItem reports whether an extracted §f item owes no harvest check
// at all: resolved by strike or by a ticked checklist row, or skip-marked.
// A routed arrow is NOT in this predicate — it is a claim the harvest
// check holds to its quoted row title (routeVerdict), not an exemption.
func isExemptItem(item string) bool {
	return strings.Contains(item, "~~") ||
		strings.Contains(item, SkipMarker) ||
		tickedItemRe.MatchString(item)
}

// ExtractOpenItems returns the §f items still owing a harvest: every
// ExtractItems item minus the resolved ones (struck rows and ticked
// checklist rows). A fresh:skip item stays in this list on purpose: the
// marker exempts the harvest check, not the archive bar. It is THE
// open-item rule the freshness gate's checks and --dump-items print
// share, and the bar the archive verb holds a report to (zero open
// items).
func ExtractOpenItems(section string) []string {
	var open []string

	for _, item := range ExtractItems(section) {
		if strings.Contains(item, "~~") || tickedItemRe.MatchString(item) {
			continue
		}

		open = append(open, item)
	}

	return open
}
