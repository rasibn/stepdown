// Command stepdown checks that each Go file reads as a person would want:
// data design first, then functions top-down. Types, variables and constants
// go just above their first use; a function goes below its first caller.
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
	Doc:  "reports functions declared above their first use, and types, variables and constants not declared just above it",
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

	for _, d := range decls {
		user := firstOneWayUser(d, decls)
		switch {
		case user == nil:
		case !d.isFunc && !isJustAbove(d, user, decls):
			pass.Reportf(d.pos(), "%s should be declared just above %s, its first use",
				d.name(), user.name())
		case d.isFunc && d.pos() < user.pos():
			pass.Reportf(d.pos(), "%s is declared above %s, which uses it; move %s below it",
				d.name(), user.name(), d.name())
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

func firstOneWayUser(d *decl, decls []*decl) *decl {
	for _, other := range decls {
		if other != d && other.uses(d) && !d.uses(other) {
			return other
		}
	}
	return nil
}

func isJustAbove(d, user *decl, decls []*decl) bool {
	if d.pos() > user.pos() {
		return false
	}
	for _, between := range decls {
		if between.pos() > d.pos() && between.pos() < user.pos() && between.isFunc {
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
