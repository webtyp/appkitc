package appkitc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"webtyp.com/server"
)

// fieldOffline is the field of browser.Module that builds a module over the device's database: when config/screens
// sets it, the browser main gives screens.Browser the IndexedDB database and the browser's device (appkit/frontend).
const fieldOffline = "Offline"

// typeModule is browser.Module, the literal that carries Offline.
const typeModule = "Module"

// appWorksOffline tells whether a browser.Module literal in config/screens sets Offline. The modules are usually the
// untyped elements of `Modules: []browser.Module{…}`, so the slice literal is checked too.
func appWorksOffline(rootDir string) bool {
	dir := filepath.Join(rootDir, server.ConfigDir, dirScreens)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		node, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, 0)
		if err != nil {
			continue
		}
		found := false
		ast.Inspect(node, func(n ast.Node) bool {
			if found {
				return false
			}
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if isModuleType(lit.Type) && setsField(lit, fieldOffline) {
				found = true
				return false
			}
			if arr, ok := lit.Type.(*ast.ArrayType); ok && isModuleType(arr.Elt) {
				for _, e := range lit.Elts {
					if inner, ok := e.(*ast.CompositeLit); ok && setsField(inner, fieldOffline) {
						found = true
						return false
					}
				}
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

// isModuleType tells whether t names browser.Module, under any import alias.
func isModuleType(t ast.Expr) bool {
	sel, ok := t.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == typeModule
}

// setsField tells whether the literal sets field by name.
func setsField(lit *ast.CompositeLit, field string) bool {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == field {
				return true
			}
		}
	}
	return false
}
