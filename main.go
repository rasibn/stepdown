// Command stepdown checks that Go code reads from top to bottom: in each
// file, a declaration must come below a declaration that uses it. You meet a
// name where it is used first, and find its details further down.
//
//	go tool stepdown ./...
//
// Every top-level declaration counts: functions, methods, types, constants
// and variables (a parenthesised group counts as one declaration).
//
//   - Only uses within the same file count, since files are read one at a
//     time. Something nothing in its file uses (main, tests, an exported
//     API) is fine anywhere.
//   - A method's receiver is not a use, so a type still goes above its
//     methods.
//   - Two declarations that use each other can't both be below the other,
//     so those uses are ignored.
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
		// Skip code no one writes by hand, such as the main go test generates.
		if !ast.IsGenerated(file) {
			checkFile(pass, file)
		}
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, file *ast.File) {
	var decls []*decl
	for _, node := range file.Decls {
		if d := newDecl(pass, node); d != nil {
			decls = append(decls, d)
		}
	}

	for _, d := range decls {
		user := firstUser(d, decls)
		if user != nil && user.pos > d.pos {
			pass.Reportf(d.pos, "%s is declared above %s, which uses it; move %s below it",
				d.name, user.name, d.name)
		}
	}
}

// decl is one top-level declaration: what it defines, and which top-level
// names it uses.
type decl struct {
	name    string
	pos     token.Pos
	defines []types.Object
	uses    map[types.Object]bool
}

// newDecl returns nil for declarations that define nothing, such as imports.
func newDecl(pass *analysis.Pass, node ast.Decl) *decl {
	d := &decl{uses: make(map[types.Object]bool)}

	switch node := node.(type) {
	case *ast.FuncDecl:
		d.defines = append(d.defines, pass.TypesInfo.Defs[node.Name])
		// The signature and body, but not the receiver.
		d.addUses(pass, node.Type)
		if node.Body != nil {
			d.addUses(pass, node.Body)
		}

	case *ast.GenDecl:
		for _, spec := range node.Specs {
			for _, id := range specNames(spec) {
				if obj := pass.TypesInfo.Defs[id]; obj != nil {
					d.defines = append(d.defines, obj)
				}
			}
		}
		d.addUses(pass, node)
	}

	if len(d.defines) == 0 {
		return nil
	}
	d.name = d.defines[0].Name()
	d.pos = d.defines[0].Pos()
	return d
}

// firstUser returns the first declaration in the file that uses something d
// defines, leaving out one that d uses in turn.
func firstUser(d *decl, decls []*decl) *decl {
	for _, other := range decls {
		if other != d && other.usesAny(d.defines) && !d.usesAny(other.defines) {
			return other
		}
	}
	return nil
}

// addUses records every name used inside n.
func (d *decl) addUses(pass *analysis.Pass, n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if obj := pass.TypesInfo.Uses[id]; obj != nil {
				d.uses[origin(obj)] = true
			}
		}
		return true
	})
}

func (d *decl) usesAny(objs []types.Object) bool {
	for _, obj := range objs {
		if d.uses[obj] {
			return true
		}
	}
	return false
}

func specNames(spec ast.Spec) []*ast.Ident {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		return []*ast.Ident{spec.Name}
	case *ast.ValueSpec:
		return spec.Names
	default: // imports
		return nil
	}
}

// origin maps a use of a generic function, such as Map[int], to the
// function it instantiates.
func origin(obj types.Object) types.Object {
	if fn, ok := obj.(*types.Func); ok {
		return fn.Origin()
	}
	return obj
}
