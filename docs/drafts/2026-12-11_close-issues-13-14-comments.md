# Closing comments for #13 and #14 (2026-12-11)

Terse comment register, one point each. Posted with `gh issue close`.

## #13

```text
Fixed in 529f0fa: the battery now passes --verbose to annotate, so every finding prints its offending line (pinned by the battery-findings golden). Bare `docs-gates annotate` is unchanged, still one line per finding.
```

## #14

```text
Fixed in 9ddec83. `docsfreshness.RoutedArrow` is the one arrow definition, the rows gate reads it too. An exact arrow (living doc + quoted row title) passes only while a living-doc line carries the title. Every other arrow is loose and passes only while its own words point at one living row under the harvest bar, else the item's own words are judged. Arrow and item vocabularies never share a quorum, so the coincidence pass is gone. crm replay against db10ea8: 2381 -> 2386 findings, 2 coincidence passes now flagged, 7 arrows that name no findable row flagged with the exact shape to pin.
```
