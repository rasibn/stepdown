// Command stepdown checks that Go code reads from top to bottom: in each
// file, a declaration must come below a declaration that uses it.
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

func main() {
	singlechecker.Main(Analyzer)
}

var Analyzer = &analysis.Analyzer{
	Name: "stepdown",
	Doc:  "reports declarations that come above every declaration in the same file that uses them",
	Run:  run,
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
		if user := firstOneWayUser(d, decls); user != nil && user.pos() > d.pos() {
			pass.Reportf(d.pos(), "%s is declared above %s, which uses it; move %s below it",
				d.name(), user.name(), d.name())
		}
	}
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

func firstOneWayUser(d *decl, decls []*decl) *decl {
	for _, other := range decls {
		if other != d && other.uses(d) && !d.uses(other) {
			return other
		}
	}
	return nil
}

type decl struct {
	defines []types.Object
	used    map[types.Object]bool
}

func newDecl(pass *analysis.Pass, node ast.Decl) *decl {
	d := &decl{used: make(map[types.Object]bool)}
	fn, _ := node.(*ast.FuncDecl)

	ast.Inspect(node, func(n ast.Node) bool {
		if isReceiver(fn, n) {
			return false
		}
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

func isReceiver(fn *ast.FuncDecl, n ast.Node) bool {
	return fn != nil && fn.Recv != nil && n == fn.Recv
}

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
