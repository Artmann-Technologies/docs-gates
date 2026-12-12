package gatecli

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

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
