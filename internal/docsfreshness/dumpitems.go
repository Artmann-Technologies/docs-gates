package docsfreshness

import (
	"fmt"
	"os"
	"strings"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// DumpItems prints the §f extraction decisions for one report
// (--dump-items <report>): whether a §f section was found, which lines
// ExtractOpenItems accepts as open items, the tokens each item is judged
// on, the route a routed arrow claims, and which items the strike marker
// exempts — the extraction decision is fully explainable, including the
// "why is this ~~row~~ not harvested" side. Informational only, exit 0
// (a missing report path is usage).
func DumpItems(report string, settings Settings) int {
	if _, err := os.ReadFile(report); err != nil {
		gatecli.Errf("FATAL: reading %s: %v\n", report, err)

		return gatecli.ExitUsage
	}

	section := ExtractSectionF(report)
	if section == "" {
		gatecli.Errf(
			"FATAL: no §f section found in %s (the freshness gate reads the newest report's §f only)\n",
			report,
		)

		return gatecli.ExitUsage
	}

	// The open list IS the shared rule (ExtractOpenItems); the struck
	// list is what that rule removed, recovered by walking the full
	// extraction against it so the marker test lives in one place.
	all := ExtractItems(section)
	open := ExtractOpenItems(section)

	var struck, ticked []string

	next := 0
	for _, item := range all {
		if next < len(open) && open[next] == item {
			next++

			continue
		}

		if tickedItemRe.MatchString(item) {
			ticked = append(ticked, item)

			continue
		}

		struck = append(struck, item)
	}

	gatecli.Outf("docs-freshness --dump-items: %s — %d open item(s) extracted\n", report, len(open))

	warnUnreadSection(len(all), section)

	for i, item := range open {
		gatecli.Outf("  item %d: %s\n", i+1, gatecli.Truncate(item, itemMax))

		judgedWords := fmt.Sprint(Tokens(judgedText(item, settings.livingDocs())))

		if _, route, routed := splitRoute(item, settings.livingDocs()); routed {
			gatecli.Outf("    route: → %s\n", route.Tail)
			gatecli.Outf("      %s\n", routeShape(route))

			if route.exact() {
				judgedWords += " (the quoted route title decides)"
			}
		}

		gatecli.Outf("    tokens: %s\n", judgedWords)
	}

	for i, item := range struck {
		gatecli.Outf("  struck %d (exempt: the ~~ strike marker carries the resolution): %s\n",
			i+1, gatecli.Truncate(item, itemMax))
	}

	for i, item := range ticked {
		gatecli.Outf("  ticked %d (exempt: the checked checklist row carries the resolution): %s\n",
			i+1, gatecli.Truncate(item, itemMax))
	}

	return gatecli.ExitClean
}

// warnUnreadSection names a §f whose content produced no item: a silent
// zero was the #16 failure — a section whose rows were in a shape the
// extractor does not read passed as fully harvested.
func warnUnreadSection(extracted int, section string) {
	if extracted != 0 {
		return
	}

	n := contentLines(section)
	if n == 0 {
		return
	}

	gatecli.Outf(
		"  WARN: the §f section held %d non-empty line(s) but produced no item — "+
			"their form was not read (only numbered lines, table rows and checklist rows "+
			"are item-shaped); freshness cannot harvest them\n",
		n,
	)
}

// contentLines counts the §f section's non-empty, non-table-furniture
// lines: the lines a reader would take as content while the extractor
// turned none of them into an item (the silent zero this dump exists to
// surface).
func contentLines(section string) int {
	n := 0

	for line := range strings.SplitSeq(section, "\n") {
		if strings.TrimSpace(line) == "" || sepRowRe.MatchString(line) || strings.HasPrefix(line, "| #") {
			continue
		}

		n++
	}

	return n
}

// routeShape says in one line what the harvest check makes of an arrow
// before the living docs are consulted: an exact route hangs on its
// quoted title, a loose one on its own words or the item's.
func routeShape(route Route) string {
	switch {
	case route.exact():
		return "exact: passes while the quoted title is in the living docs"
	case route.Doc == "":
		return "loose: names no living doc — passes while the arrow's words point at one living row, else the item's own tokens are judged"
	default:
		return "loose: names no quoted row title — passes while the arrow's words point at one living row, else the item's own tokens are judged"
	}
}
