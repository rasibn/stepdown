// Command stepdown checks that each Go file reads as a person would want:
// data design first, then functions, both top-down. Data (types, variables,
// constants) goes just above the first function that uses it, each piece
// just below the data that uses it; a function goes below its first caller.
//
//	go tool stepdown ./...
//
// See README.md for the rules and examples.
package main

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

var Analyzer = &analysis.Analyzer{
	Name: "stepdown",
	Doc:  "reports declarations out of top-down order: data just above the functions that use it, functions below their first caller",
	Run:  run,
}

func main() {
	singlechecker.Main(Analyzer)
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !ast.IsGenerated(file) {
			checkFile(pass, file)
		}
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, file *ast.File) {
	decls := topLevelDecls(pass, file)
	data := dataOnly(decls)

	for _, d := range decls {
		if d.isFunc {
			checkFunc(pass, d, decls)
		} else {
			checkData(pass, d, decls, data)
		}
	}
}

type decl struct {
	isFunc  bool
	defines []types.Object
	used    map[types.Object]bool
}

func topLevelDecls(pass *analysis.Pass, file *ast.File) []*decl {
	var decls []*decl
	for _, node := range file.Decls {
		if d := newDecl(pass, node); len(d.defines) > 0 {
			decls = append(decls, d)
		}
	}
	return decls
}

func newDecl(pass *analysis.Pass, node ast.Decl) *decl {
	fn, isFunc := node.(*ast.FuncDecl)
	d := &decl{isFunc: isFunc, used: make(map[types.Object]bool)}

	ast.Inspect(node, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if obj := pass.TypesInfo.Defs[id]; obj != nil && (inPackageScope(pass, obj) || isMethodName(fn, id)) {
			d.defines = append(d.defines, obj)
		}
		if obj := pass.TypesInfo.Uses[id]; obj != nil {
			d.used[uninstantiated(obj)] = true
		}
		return true
	})
	return d
}

func dataOnly(decls []*decl) []*decl {
	var data []*decl
	for _, d := range decls {
		if !d.isFunc {
			data = append(data, d)
		}
	}
	return data
}

func checkFunc(pass *analysis.Pass, fn *decl, decls []*decl) {
	if user := firstOneWayUser(fn, decls); user != nil && fn.pos() < user.pos() {
		pass.Reportf(fn.pos(), "%s is declared above %s, which uses it; move %s below it",
			fn.name(), user.name(), fn.name())
	}
}

func checkData(pass *analysis.Pass, d *decl, decls, data []*decl) {
	if user := firstOneWayUser(d, data); user != nil {
		if !onlyDataBetween(user, d, decls) {
			pass.Reportf(d.pos(), "%s should be declared just below %s, its first use",
				d.name(), user.name())
		}
		return
	}
	if user := firstOneWayUser(d, decls); user != nil && !onlyDataBetween(d, user, decls) {
		pass.Reportf(d.pos(), "%s should be declared just above %s, its first use",
			d.name(), user.name())
	}
}

func firstOneWayUser(d *decl, candidates []*decl) *decl {
	for _, other := range candidates {
		if other != d && other.uses(d) && !d.uses(other) {
			return other
		}
	}
	return nil
}

func onlyDataBetween(above, below *decl, decls []*decl) bool {
	if above.pos() > below.pos() {
		return false
	}
	for _, between := range decls {
		if between.pos() > above.pos() && between.pos() < below.pos() && between.isFunc {
			return false
		}
	}
	return true
}

func (d *decl) uses(other *decl) bool {
	for _, obj := range other.defines {
		if d.used[obj] {
			return true
		}
	}
	return false
}

func (d *decl) name() string { return d.defines[0].Name() }

func (d *decl) pos() token.Pos { return d.defines[0].Pos() }

func inPackageScope(pass *analysis.Pass, obj types.Object) bool {
	return obj.Parent() == pass.Pkg.Scope()
}

func isMethodName(fn *ast.FuncDecl, id *ast.Ident) bool {
	return fn != nil && fn.Recv != nil && id == fn.Name
}

func uninstantiated(obj types.Object) types.Object {
	if fn, ok := obj.(*types.Func); ok {
		return fn.Origin()
	}
	return obj
}
