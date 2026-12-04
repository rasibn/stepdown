// Command stepdown checks that Go code reads from top to bottom: in each
// file, a declaration must come below a declaration that uses it.
//
//	go tool stepdown ./...
//
// Only uses within the same file count. A method's receiver is not a use,
// so types go above their methods. Two declarations that use each other
// are not reported. Generated files are skipped. See README.md for examples.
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
	var decls []*decl
	for _, node := range file.Decls {
		if d := newDecl(pass, node); len(d.defines) > 0 {
			decls = append(decls, d)
		}
	}

	for _, d := range decls {
		if user := firstUser(d, decls); user != nil && user.pos() > d.pos() {
			pass.Reportf(d.pos(), "%s is declared above %s, which uses it; move %s below it",
				d.name(), user.name(), d.name())
		}
	}
}

// decl is one top-level declaration: the names it defines and the names it
// uses. A parenthesised group, such as const ( … ), is one declaration.
type decl struct {
	defines []types.Object
	uses    map[types.Object]bool
}

func newDecl(pass *analysis.Pass, node ast.Decl) *decl {
	d := &decl{uses: make(map[types.Object]bool)}
	fn, _ := node.(*ast.FuncDecl)

	ast.Inspect(node, func(n ast.Node) bool {
		// Skip the receiver: it is not a use, so a type can go above its
		// methods. A function without one has a nil Recv, which Inspect
		// never visits, so this only matches methods.
		if fn != nil && n == fn.Recv {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if obj := pass.TypesInfo.Defs[id]; obj != nil && isTopLevel(pass, obj, id, fn) {
			d.defines = append(d.defines, obj)
		}
		if obj := pass.TypesInfo.Uses[id]; obj != nil {
			d.uses[origin(obj)] = true
		}
		return true
	})
	return d
}

// isTopLevel reports whether obj, defined at id, is a top-level name rather
// than a local one. Methods are not in the package scope, so a method is
// recognised as the name of its declaration fn.
func isTopLevel(pass *analysis.Pass, obj types.Object, id *ast.Ident, fn *ast.FuncDecl) bool {
	if fn != nil && id == fn.Name {
		return true
	}
	return obj.Parent() == pass.Pkg.Scope()
}

// firstUser returns the first declaration that uses something d defines,
// leaving out one that d uses in turn: two declarations that use each other
// can't both be below the other.
func firstUser(d *decl, decls []*decl) *decl {
	for _, other := range decls {
		if other != d && other.usesAny(d.defines) && !d.usesAny(other.defines) {
			return other
		}
	}
	return nil
}

func (d *decl) name() string { return d.defines[0].Name() }

func (d *decl) pos() token.Pos { return d.defines[0].Pos() }

func (d *decl) usesAny(objs []types.Object) bool {
	for _, obj := range objs {
		if d.uses[obj] {
			return true
		}
	}
	return false
}

// origin maps a method of an instantiated generic type, such as
// List[int].Push, back to the method declared on List[T].
func origin(obj types.Object) types.Object {
	if fn, ok := obj.(*types.Func); ok {
		return fn.Origin()
	}
	return obj
}
