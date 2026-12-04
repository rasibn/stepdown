// Command stepdown checks that each Go file reads top-down: every
// declaration goes below its first use, except data (types, variables,
// constants) used by a function, which goes just above it. Data stays next
// to its first use, with only other data in between.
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
	Doc:  "reports declarations not below their first use, or data not just above the function that uses it",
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
		if user == nil {
			continue
		}
		if place, ok := placement(d, user, decls); !ok {
			pass.Reportf(d.pos(), "%s should be %s %s, its first use", d.name(), place, user.name())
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

func placement(d, user *decl, decls []*decl) (place string, ok bool) {
	switch {
	case d.isFunc:
		return "below", user.pos() < d.pos()
	case user.isFunc:
		return "just above", d.pos() < user.pos() && onlyDataBetween(d, user, decls)
	default:
		return "just below", user.pos() < d.pos() && onlyDataBetween(user, d, decls)
	}
}

func onlyDataBetween(above, below *decl, decls []*decl) bool {
	for _, d := range decls {
		if d.isFunc && above.pos() < d.pos() && d.pos() < below.pos() {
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
