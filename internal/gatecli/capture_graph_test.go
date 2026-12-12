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

// addDecl records the functions of one top-level declaration.
func (graph *captureGraph) addDecl(file *captureFile, fset *token.FileSet, decl ast.Decl) {
	switch typed := decl.(type) {
	case *ast.FuncDecl:
		graph.addFunction(file, fset, typed.Name.Name, typed.Type.Params, typed.Body, typed.Pos(), typed.Recv != nil)
	case *ast.GenDecl:
		for _, spec := range typed.Specs {
			graph.addVariableFunction(file, fset, spec)
		}
	}
}

// addVariableFunction records a function literal assigned to a package
// level variable, `var run = func() {...}`, as a function named after the
// variable.
func (graph *captureGraph) addVariableFunction(file *captureFile, fset *token.FileSet, spec ast.Spec) {
	value, ok := spec.(*ast.ValueSpec)
	if !ok {
		return
	}

	for index, ident := range value.Names {
		if index >= len(value.Values) {
			break
		}

		literal, isFunction := value.Values[index].(*ast.FuncLit)
		if !isFunction {
			continue
		}

		graph.addFunction(file, fset, ident.Name, literal.Type.Params, literal.Body, literal.Pos(), false)
	}
}

// addFunction records one function node and files it under its package,
// as a method or as a top-level function.
func (graph *captureGraph) addFunction(
	file *captureFile,
	fset *token.FileSet,
	name string,
	params *ast.FieldList,
	body *ast.BlockStmt,
	position token.Pos,
	method bool,
) {
	line := fset.Position(position).Line

	node := &captureFunction{
		pkg:      file.pkg,
		name:     name,
		location: file.name + "/" + file.base + ":" + strconv.Itoa(line),
		fromTest: strings.HasSuffix(file.base, captureTestSuffix),
	}

	file.collect(node, params, body)
	graph.nodes = append(graph.nodes, node)
	file.nodes = append(file.nodes, node)

	catalog := graph.packages[file.pkg]

	target := catalog.functions
	if method {
		target = catalog.methods
	}

	target[name] = append(target[name], node)
}

// collect walks one function for the calls it makes. Anonymous closures
// count as part of the function holding them: a subtest body passed to
// t.Run is where a parallel capture usually hides.
func (file *captureFile) collect(node *captureFunction, params *ast.FieldList, body *ast.BlockStmt) {
	testingValues := map[string]struct{}{}
	file.addTestingValues(testingValues, params)

	if body == nil {
		return
	}

	ast.Inspect(body, func(cursor ast.Node) bool {
		switch typed := cursor.(type) {
		case *ast.FuncLit:
			file.addTestingValues(testingValues, typed.Type.Params)
		case *ast.CallExpr:
			file.classify(node, typed, testingValues)
		}

		return true
	})
}

// addTestingValues adds the parameter names that hold a testing value.
func (file *captureFile) addTestingValues(names map[string]struct{}, params *ast.FieldList) {
	if file.testing == "" || params == nil {
		return
	}

	for _, param := range params.List {
		if !isTestingType(param.Type, file.testing) {
			continue
		}

		for _, ident := range param.Names {
			names[ident.Name] = struct{}{}
		}
	}
}

// isTestingType reports whether expr is testing.T, testing.B, testing.F or
// testing.TB, optionally behind a pointer.
func isTestingType(expr ast.Expr, testing string) bool {
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = pointer.X
	}

	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	switch selector.Sel.Name {
	case "T", "B", "F", "TB":
	default:
		return false
	}

	owner, ok := selector.X.(*ast.Ident)

	return ok && owner.Name == testing
}

// classify records one call. An unqualified call and a call through an
// import become edges at link time; a call on a testing value is read for
// t.Parallel() only.
func (file *captureFile) classify(node *captureFunction, call *ast.CallExpr, testingValues map[string]struct{}) {
	switch typed := captureCallee(call.Fun).(type) {
	case *ast.Ident:
		node.locals = append(node.locals, typed.Name)
	case *ast.SelectorExpr:
		file.classifySelector(node, typed, testingValues)
	}
}

// captureCallee strips the parentheses and type arguments around a callee
// expression, so `fn[T](...)` and `(fn)(...)` read like `fn(...)`.
func captureCallee(expr ast.Expr) ast.Expr {
	for {
		switch typed := expr.(type) {
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.IndexExpr:
			expr = typed.X
		case *ast.IndexListExpr:
			expr = typed.X
		default:
			return expr
		}
	}
}

// classifySelector reads one `x.F(...)` call. A testing receiver makes it
// a t.Parallel() or a t.Run(...) and never an edge; an import identifier
// is resolved at link time; anything else is a candidate method call.
func (file *captureFile) classifySelector(
	node *captureFunction,
	call *ast.SelectorExpr,
	testingValues map[string]struct{},
) {
	receiver, ok := call.X.(*ast.Ident)
	if !ok {
		return
	}

	if _, onTestingValue := testingValues[receiver.Name]; onTestingValue {
		node.parallel = node.parallel || call.Sel.Name == "Parallel"

		return
	}

	node.selectors = append(node.selectors, captureSelector{receiver: receiver.Name, method: call.Sel.Name})
}
