package docsfreshness

import (
	"fmt"
	"os"

	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

// DumpItems prints the §f extraction decisions for one report
// (--dump-items <report>): whether a §f section was found, which lines
// ExtractOpenItems accepts as open items, the tokens each item carries, and
// which items the strike marker exempts — the extraction decision is
// fully explainable, including the "why is this ~~row~~ not harvested"
// side. Informational only, exit 0 (a missing report path is usage).
func DumpItems(report string) int {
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

	var struck []string

	next := 0
	for _, item := range all {
		if next < len(open) && open[next] == item {
			next++

			continue
		}

		struck = append(struck, item)
	}

	gatecli.Outf("docs-freshness --dump-items: %s — %d open item(s) extracted\n", report, len(open))

	for i, item := range open {
		gatecli.Outf("  item %d: %s\n", i+1, gatecli.Truncate(item, itemMax))
		gatecli.Outf("    tokens: %s\n", fmt.Sprint(Tokens(item)))
	}

	for i, item := range struck {
		gatecli.Outf("  struck %d (exempt: the ~~ strike marker carries the resolution): %s\n",
			i+1, gatecli.Truncate(item, itemMax))
	}

	return gatecli.ExitClean
}
