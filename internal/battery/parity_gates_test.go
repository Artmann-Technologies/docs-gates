package battery

import (
	"github.com/Artmann-Technologies/docs-gates/internal/gatecli"
)

func parityGates() []parityGate {
	return []parityGate{
		{name: "freshness", args: []string{"freshness"}},
		{name: "audit-all", args: []string{"freshness", "--audit-all", "--audit-max=0"}},
		{name: "annotate", args: []string{"annotate"}},
		{name: "annotate-ratchet", args: []string{"annotate"}, corpus: "corpus-ratchet"},
		{name: "routing", args: []string{"routing", "--strict"}},
		{name: "cadence", args: []string{"cadence"}},
		{name: "cadence-warn", args: []string{"cadence"}, corpus: "corpus-warn"},
		{name: "margins", args: []string{"freshness", "--margins"}},
		{
			// The exclusion pin lives here, not over the main corpus: bar 2
			// (corpus config) puts the one-line living doc's every token in
			// the near-bar window, so the four item-claimed tokens
			// (lighthouse lens calibration watchrow) would headline the
			// report without claimedItemTokens — the golden names only the
			// unclaimed pair (cycle, ships).
			//
			// generic_df: 2 in this fixture's .docs-gates.json is
			// load-bearing for BOTH arms it serves: the rewrite-mode
			// --replace delta below (a one-line living corpus makes the
			// anchor-flip maximally visible) AND this margins arm. Touching
			// it re-pins preflight-replace AND margins-replace together.
			name:   "margins-replace",
			args:   []string{"freshness", "--margins"},
			corpus: "corpus-replace",
		},
		{
			name:          "dump-items",
			args:          []string{"freshness", "--dump-items"},
			argsAfterRoot: []string{"<corpus>/reports/{{DATE}}_10-00_ship-it.md"},
		},
		{
			name:          "dump-items-refusal",
			args:          []string{"freshness", "--dump-items"},
			argsAfterRoot: []string{"<corpus>/TODOS.md"},
			wantCode:      gatecli.ExitUsage,
		},
		{
			// The land-parity ledger face: the corpus stamp records a line
			// that IS on disk, and the OK message prints the stamp's fixed
			// recorded timestamp verbatim (byte-stable by fixture). These
			// arms run BEFORE the pre-flight arms: a SAFE pre-flight
			// overwrites the stamp (the newest SAFE batch owns it), so
			// reading the fixture stamp after them would drift.
			name:     "land-parity",
			args:     []string{"freshness", "--land-parity"},
			wantCode: gatecli.ExitClean,
		},
		{
			// The DRIFT face: a recorded line that never landed names
			// itself — the retyped-bullet class, pinned byte-exact.
			name:     "land-parity-drift",
			args:     []string{"freshness", "--land-parity"},
			corpus:   "corpus-drift",
			wantCode: gatecli.ExitFindings,
		},
		{name: "preflight-safe", args: []string{"freshness", "--pre-flight"}, stdin: preflightSafeCandidate},
		{
			name:     "preflight-replace",
			args:     []string{"freshness", "--pre-flight", "--replace=" + preflightReplaceOld},
			stdin:    preflightReplaceCandidate,
			corpus:   "corpus-replace",
			wantCode: gatecli.ExitFindings,
		},
		{name: "battery", args: []string{"run"}, wantCode: gatecli.ExitClean},
		{name: "battery-json", args: []string{"run", "--json"}, wantCode: gatecli.ExitClean},
		{
			// The battery over a corpus whose annotate row prints findings:
			// the matrix is green only because annotate_max tolerates the two
			// A/evidence findings, so this arm pins what a human reads on the
			// fleet's normal surface — each finding followed by the struck
			// line that violated the rule (the battery passes --verbose;
			// issue #13: a bare `annotate` invocation named the line number
			// and the rule, never the words).
			name:   "battery-findings",
			args:   []string{"run"},
			corpus: "corpus-ratchet",
		},
		{
			// The route check as a replay (issue #14): a verified route
			// adds no finding; a stale title, an uncheckable arrow and a
			// route outside the living docs each print their own reason,
			// the arrow, and what the check made of it.
			name:     "audit-all-routed",
			args:     []string{"freshness", "--audit-all", "--audit-max=0"},
			corpus:   "corpus-routed",
			wantCode: gatecli.ExitFindings,
		},
		{
			// The diagnostic face of the same items: route lines replace
			// the token table wherever an arrow decides.
			name:          "explain-routed",
			args:          []string{"freshness", "--explain-item"},
			corpus:        "corpus-routed",
			argsAfterRoot: []string{"routed"},
		},
		{
			// The extraction face: each open routed item prints its
			// arrow, what the check makes of it, and the tokens actually
			// judged (never the arrow's).
			name:          "dump-items-routed",
			args:          []string{"freshness", "--dump-items"},
			corpus:        "corpus-routed",
			argsAfterRoot: []string{"<corpus>/reports/{{DATE}}_10-00_routed.md"},
		},
		{
			// The bind leg for routes: a candidate line carrying a stale
			// route's quoted title closes the item and is named for it.
			name:     "preflight-route-bind",
			args:     []string{"freshness", "--pre-flight"},
			stdin:    routeBindCandidate,
			corpus:   "corpus-routed",
			wantCode: gatecli.ExitClean,
		},
		{
			// The 2026-11-20 rename incident as a write-time guard:
			// replacing the row an arrow quotes flips the route, so the
			// rewrite is UNSAFE before it lands.
			name:     "preflight-route-replace",
			args:     []string{"freshness", "--pre-flight", "--replace=" + routeReplacedRow},
			stdin:    routeRenameCandidate,
			corpus:   "corpus-routed",
			wantCode: gatecli.ExitFindings,
		},
	}
}
