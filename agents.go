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

// fieldOpenToAgents is the field of appkit.App that opens entities to AI agents: when config/app.go declares it, the
// browser main registers their tools in the browser's WebMCP (webtyp.com/webmcp); an app without it never ships webmcp.
const fieldOpenToAgents = "OpenToAgents"

// libraryWebMCP is what the generated browser main imports when the app opens entities to agents.
const libraryWebMCP = "webtyp.com/webmcp"

// appOpensToAgents tells whether `var App = appkit.App{…}` in config/ declares OpenToAgents.
func appOpensToAgents(rootDir string) bool {
	configDir := filepath.Join(rootDir, server.ConfigDir)
	entries, err := os.ReadDir(configDir)
	if err != nil {
		return false
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		node, err := parser.ParseFile(fset, filepath.Join(configDir, entry.Name()), nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range node.Decls {
			if declaresField(decl, server.AppVarName, fieldOpenToAgents) {
				return true
			}
		}
	}
	return false
}

// declaresField tells whether decl is `var <varName> = X{…}` whose literal sets field.
func declaresField(decl ast.Decl, varName, field string) bool {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return false
	}
	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for i, name := range vs.Names {
			if name.Name != varName || i >= len(vs.Values) {
				continue
			}
			lit, ok := vs.Values[i].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range lit.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					if key, ok := kv.Key.(*ast.Ident); ok && key.Name == field {
						return true
					}
				}
			}
		}
	}
	return false
}
