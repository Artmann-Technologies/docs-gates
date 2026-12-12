package gatecli

import (
	"cmp"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	// captureModuleRoot is the root module, seen from this package's
	// directory. The guard reads its Go sources without loading packages.
	captureModuleRoot = "../.."

	// capturePackageKey is the module-relative directory that declares the
	// capture helpers.
	capturePackageKey = "internal/gatecli"

	// captureMinFiles is the smallest parseable root module. Fewer Go files
	// means the walk read the wrong directory and would pass vacuously.
	captureMinFiles = 50

	captureGoSuffix    = ".go"
	captureGoMod       = "go.mod"
	captureModuleLine  = "module "
	captureTestSuffix  = "_test.go"
	captureTestPackage = "testing"
	captureOutputName  = "CaptureOutput"
	captureTimeoutName = "CaptureOutputWithTimeout"
)

// captureSelector is a call of the shape `x.F(...)` whose receiver is
// neither an import nor a testing value.
type captureSelector struct {
	receiver string
	method   string
}

// captureSource is one in-memory Go file of a synthetic module.
type captureSource struct {
	pkg  string // module-relative package key
	file string // file name; a _test.go suffix marks a test file
	src  string
}

// captureImport is one import of a parsed file. An import without an alias
// is known by its identifier only once the imported directory is parsed.
type captureImport struct {
	path  string
	alias string
}

// captureFunction is one node of the name-based call graph: a top-level
// function, a method, or a function literal assigned to a package-level
// variable. Anonymous closures count as part of the function holding them.
type captureFunction struct {
	pkg       string // module-relative key of the declaring package
	name      string
	location  string            // "<package>/<file>:<line>"
	fromTest  bool              // declared in a _test.go file
	parallel  bool              // calls Parallel on a testing value
	captures  bool              // is a capture helper
	locals    []string          // unqualified calls, linked inside the declaring package
	selectors []captureSelector // x.F calls, linked against imports, then same-package methods
	callees   []*captureFunction
}

// captureFile is one parsed Go file: its function nodes and its imports.
type captureFile struct {
	pkg     string // module-relative key, ":<clause>" behind an external test package
	name    string // package clause
	base    string // file name
	testing string // identifier of the testing import, empty when absent
	imports []captureImport
	nodes   []*captureFunction
}

// capturePackage indexes what one package directory declares.
type capturePackage struct {
	key       string
	name      string // package clause, for findings
	functions map[string][]*captureFunction
	methods   map[string][]*captureFunction
}

// captureViolation is one test that calls t.Parallel() on a path to a
// capture helper.
type captureViolation struct {
	location string
	test     string
	path     string
}

// captureGraph is the parsed and linked module: every function node, the
// packages that declare them, and the problems the scan ran into.
type captureGraph struct {
	module         string // module path
	capturePackage string // key of the package declaring the capture helpers
	packages       map[string]*capturePackage
	files          []*captureFile
	nodes          []*captureFunction
	fileCount      int
	problems       []string
}

// newCaptureGraph prepares an empty graph for one module.
func newCaptureGraph(module, captureOwner string) *captureGraph {
	return &captureGraph{
		module:         module,
		capturePackage: captureOwner,
		packages:       map[string]*capturePackage{},
	}
}

// scanCaptureModule parses every Go file of the module rooted at root and
// links the result into a call graph. Hidden directories, testdata, vendor
// and directories that carry their own go.mod are skipped, so a nested
// module is never mistaken for the root one. Whatever cannot be read lands
// in problems instead of aborting the scan.
func scanCaptureModule(root string) *captureGraph {
	goMod, err := os.ReadFile(filepath.Join(root, captureGoMod))

	graph := newCaptureGraph(captureModulePath(string(goMod)), capturePackageKey)

	if err != nil {
		graph.problems = append(graph.problems, captureGoMod+": "+err.Error())
	}

	fset := token.NewFileSet()

	walkErr := filepath.WalkDir(root, func(name string, entry fs.DirEntry, stepErr error) error {
		switch {
		case stepErr != nil:
			return stepErr
		case entry.IsDir() && captureSkipsDir(root, name):
			return filepath.SkipDir
		case entry.IsDir(), !strings.HasSuffix(name, captureGoSuffix):
			return nil
		}

		dir, relErr := filepath.Rel(root, filepath.Dir(name))
		if relErr != nil {
			return relErr
		}

		return graph.addFile(fset, filepath.ToSlash(dir), name, nil)
	})
	if walkErr != nil {
		graph.problems = append(graph.problems, walkErr.Error())
	}

	graph.link()

	return graph
}

// parseCaptureSources links in-memory files of the synthetic module into the
// same call graph. It is the seam the guard's own table test drives with
// small packages.
func parseCaptureSources(sources []captureSource) *captureGraph {
	graph := newCaptureGraph(captureFixtureModule, captureFixturePackage)
	fset := token.NewFileSet()

	for _, source := range sources {
		err := graph.addFile(fset, source.pkg, source.file, source.src)
		if err != nil {
			graph.problems = append(graph.problems, err.Error())
		}
	}

	graph.link()

	return graph
}

// captureSkipsDir reports whether the walk must not descend into name. The
// root itself is always walked, whatever its own directory is called.
func captureSkipsDir(root, name string) bool {
	relative, err := filepath.Rel(root, name)
	if err != nil || relative == "." {
		return false
	}

	base := filepath.Base(relative)
	if strings.HasPrefix(base, ".") || slices.Contains([]string{"testdata", "vendor"}, base) {
		return true
	}

	_, modErr := os.Stat(filepath.Join(name, captureGoMod))

	return modErr == nil
}

// captureModulePath reads the module line of a go.mod file. An unreadable
// or module-less file yields an empty path, under which no import resolves.
func captureModulePath(goMod string) string {
	for line := range strings.Lines(goMod) {
		module, found := strings.CutPrefix(line, captureModuleLine)
		if found {
			return strings.TrimSpace(module)
		}
	}

	return ""
}

// isCaptureHelper names the functions that swap the process streams.
func isCaptureHelper(name string) bool {
	return name == captureOutputName || name == captureTimeoutName
}

// addFile parses one Go file and records its function nodes. src is nil
// for a file on disk and a string for a synthetic one.
func (graph *captureGraph) addFile(fset *token.FileSet, dir, filename string, src any) error {
	parsed, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	graph.fileCount++

	name := parsed.Name.Name

	key := dir
	if strings.HasSuffix(name, "_test") {
		key += ":" + name
	}

	file := &captureFile{
		pkg:  key,
		name: name,
		base: filepath.Base(filename),
	}
	file.imports = captureImportPaths(parsed.Imports)
	file.testing = captureTestingName(file.imports)

	if _, known := graph.packages[key]; !known {
		graph.packages[key] = &capturePackage{
			key:       key,
			name:      name,
			functions: map[string][]*captureFunction{},
			methods:   map[string][]*captureFunction{},
		}
	}

	graph.files = append(graph.files, file)

	for _, decl := range parsed.Decls {
		graph.addDecl(file, fset, decl)
	}

	return nil
}

// captureImportPaths lists the imports of a file with their explicit alias.
func captureImportPaths(imports []*ast.ImportSpec) []captureImport {
	paths := make([]captureImport, 0, len(imports))

	for _, spec := range imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		alias := ""
		if spec.Name != nil {
			alias = spec.Name.Name
		}

		paths = append(paths, captureImport{path: imported, alias: alias})
	}

	return paths
}

// captureTestingName returns the identifier a file uses for the testing
// package, or an empty string when it does not import it.
func captureTestingName(imports []captureImport) string {
	for _, imported := range imports {
		if imported.path == captureTestPackage {
			return cmp.Or(imported.alias, captureTestPackage)
		}
	}

	return ""
}
