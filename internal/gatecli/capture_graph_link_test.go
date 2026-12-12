package gatecli

import (
	"cmp"
	"slices"
	"strings"
)

// captureSummary is what a scan recognised. A guard that recognised
// nothing would pass on an empty graph, so the real-module test reads these
// counts before trusting an empty finding list.
type captureSummary struct {
	parallelTests  int // test functions that call t.Parallel()
	capturingTests int // test functions from which a capture helper is reachable
	captureHelpers int // capture helpers found in their package
}

// link resolves every recorded call to concrete functions and marks the
// capture helpers.
func (graph *captureGraph) link() {
	for _, file := range graph.files {
		graph.linkFile(file)
	}
}

// linkFile resolves the calls of one file. A call through an import reaches
// the top-level functions of that package; any other `x.F` call reaches the
// methods named F in the caller's own package.
func (graph *captureGraph) linkFile(file *captureFile) {
	identifiers := graph.importIdentifiers(file)
	catalog := graph.packages[file.pkg]

	for _, node := range file.nodes {
		node.captures = file.pkg == graph.capturePackage && isCaptureHelper(node.name)

		callees := make([]*captureFunction, 0, len(node.locals)+len(node.selectors))

		for _, name := range node.locals {
			callees = append(callees, catalog.functions[name]...)
		}

		for _, selector := range node.selectors {
			key, imported := identifiers[selector.receiver]
			if imported {
				callees = append(callees, graph.functionsIn(key, selector.method)...)

				continue
			}

			callees = append(callees, catalog.methods[selector.method]...)
		}

		node.callees = callees
	}
}

// importIdentifiers maps the identifier a file uses for each import of a
// module package to that package's key. An import without an alias goes by
// the package clause of the imported directory.
func (graph *captureGraph) importIdentifiers(file *captureFile) map[string]string {
	identifiers := make(map[string]string, len(file.imports))

	for _, imported := range file.imports {
		key, inModule := strings.CutPrefix(imported.path, graph.module+"/")
		if !inModule || slices.Contains([]string{"_", "."}, imported.alias) {
			continue
		}

		identifiers[cmp.Or(imported.alias, graph.packageName(key))] = key
	}

	return identifiers
}

// packageName returns the package clause of a module package, or an empty
// string for a directory the scan did not parse.
func (graph *captureGraph) packageName(key string) string {
	catalog, ok := graph.packages[key]
	if !ok {
		return ""
	}

	return catalog.name
}

// functionsIn returns the top-level functions called name in one package.
func (graph *captureGraph) functionsIn(key, name string) []*captureFunction {
	catalog, ok := graph.packages[key]
	if !ok {
		return nil
	}

	return catalog.functions[name]
}

// reachingCapture returns every function from which a capture helper is
// reachable, directly or through any number of calls.
func (graph *captureGraph) reachingCapture() map[*captureFunction]bool {
	callers := make(map[*captureFunction][]*captureFunction, len(graph.nodes))
	reaching := make(map[*captureFunction]bool, len(graph.nodes))
	queue := make([]*captureFunction, 0, len(graph.nodes))

	for _, node := range graph.nodes {
		for _, callee := range node.callees {
			callers[callee] = append(callers[callee], node)
		}

		if node.captures {
			reaching[node] = true
			queue = append(queue, node)
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, caller := range callers[current] {
			if reaching[caller] {
				continue
			}

			reaching[caller] = true
			queue = append(queue, caller)
		}
	}

	return reaching
}

// parallelCaptureViolations lists, in source order, the test functions
// that call t.Parallel() on a path to a capture helper.
func (graph *captureGraph) parallelCaptureViolations() []captureViolation {
	reaching := graph.reachingCapture()
	violations := make([]captureViolation, 0)

	for _, node := range graph.nodes {
		if !node.fromTest || !node.parallel || !reaching[node] {
			continue
		}

		violations = append(violations, captureViolation{
			location: node.location,
			test:     node.name,
			path:     graph.capturePath(node, reaching),
		})
	}

	return violations
}

// summarize counts what the scan recognised.
func (graph *captureGraph) summarize() captureSummary {
	reaching := graph.reachingCapture()

	summary := captureSummary{}

	for _, node := range graph.nodes {
		if node.captures {
			summary.captureHelpers++
		}

		if node.fromTest && node.parallel {
			summary.parallelTests++
		}

		if node.fromTest && reaching[node] {
			summary.capturingTests++
		}
	}

	return summary
}

// capturePath renders one call chain from a violating test to a capture
// helper, shaped "Test -> helper -> gatecli.CaptureOutput".
func (graph *captureGraph) capturePath(start *captureFunction, reaching map[*captureFunction]bool) string {
	steps := []string{start.name}
	visited := map[*captureFunction]bool{start: true}

	if !graph.descend(start, reaching, visited, &steps) {
		return start.name + " -> ?"
	}

	return strings.Join(steps, " -> ")
}

// descend extends steps along the first chain of reachable callees that
// ends in a capture helper. visited keeps the walk finite inside a call
// cycle.
func (graph *captureGraph) descend(
	from *captureFunction,
	reaching, visited map[*captureFunction]bool,
	steps *[]string,
) bool {
	for _, callee := range from.callees {
		if !reaching[callee] || visited[callee] {
			continue
		}

		visited[callee] = true
		*steps = append(*steps, graph.label(from.pkg, callee))

		if callee.captures || graph.descend(callee, reaching, visited, steps) {
			return true
		}

		*steps = (*steps)[:len(*steps)-1]
	}

	return false
}

// label names one hop of a finding: bare inside the test's own package,
// qualified once the chain crosses into another package.
func (graph *captureGraph) label(from string, node *captureFunction) string {
	if node.pkg == from {
		return node.name
	}

	return graph.packageName(node.pkg) + "." + node.name
}

// captureViolationLine renders a violation the way the guard reports it.
func captureViolationLine(violation captureViolation) string {
	return violation.location + ": " + violation.test +
		" calls t.Parallel() and reaches CaptureOutput through " + violation.path
}
