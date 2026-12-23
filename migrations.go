package appkitc

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"webtyp.com/server"
)

type migrationStepData struct {
	Name       string
	Alias      string
	ImportPath string
	Run        string // the step's function as Go code; "" = Alias.Migrate
}

// importData is one import of the generated file.
type importData struct {
	Alias string
	Path  string
}

type migrationsTemplateData struct {
	Imports []importData
	Steps   []migrationStepData
}

// The app that declares Backend.SignIn gets the sign-in's tables first: appkit builds the sign-in itself, so the app lists no module for it.
const (
	signInMigrationName = "access"
	signInMigrationPath = "webtyp.com/access/migrate"
)

// The app that declares Backend.SignIn also gets the tables of the modes it chose (D82): auth.MigrateModes runs Migrate of
// each mode that keeps tables (passkey), reading the modes from appbackend.Backend itself.
const (
	signInModesMigrationName = "signin_modes"
	authImportPath           = "webtyp.com/auth"
	authAlias                = "auth"
	signInModesRun           = "auth.MigrateModes(Backend.SignIn)"
	fieldSignIn              = "SignIn"
	typeBackend              = "Backend"
)

// The app that declares Backend.SignIn also gets the table of each person's preferences: appkit builds webtyp/preferences
// itself, so the app lists no module for it.
const (
	preferencesMigrationName  = "preferences"
	preferencesMigrationAlias = "preferencesmigrate"
	preferencesMigrationPath  = "webtyp.com/preferences/mine/migrate"
)

// Every app gets the queue of external calls: appkit always builds it, and starts its executor when a module declares calls, so the app
// lists no module for it and cannot forget the table (without it the executor fails with: relation "queued_call" does not exist).
const (
	callQueueMigrationName = "externalcalls"
	callQueueMigrationPath = "webtyp.com/externalcalls/migrate"
)

// Every app gets the tables of offline work: appkit always answers a repeated write once (idempotency) and, when a
// module works offline, logs every change (changelog), registers each device (dbsync), and keeps the versions of the tables that declare KeepVersions (crud). The app lists no module for
// them.
const (
	idempotencyMigrationName = "idempotency"
	idempotencyMigrationPath = "webtyp.com/idempotency/migrate"
	changeLogMigrationName   = "changelog"
	changeLogMigrationPath   = "webtyp.com/changelog/migrate"
	deviceSyncMigrationName  = "dbsync"
	deviceSyncMigrationPath  = "webtyp.com/dbsync/migrate"
	versionsMigrationName    = "versions"
	versionsMigrationPath    = "webtyp.com/crud/migrate"
	scheduleMigrationName    = "schedule"
	scheduleMigrationPath    = "webtyp.com/schedule/migrate"
)

func generateMigrationsFile(rootDir string) error {
	configDir := filepath.Join(rootDir, server.ConfigDir)
	entries, err := os.ReadDir(configDir)
	if err != nil {
		return err
	}

	fset := token.NewFileSet()
	var (
		moduleIdents  []string
		hasSignIn     = backendHasSignIn(rootDir)
		identToImport = make(map[string]string)
	)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		filePath := filepath.Join(configDir, entry.Name())
		node, err := parser.ParseFile(fset, filePath, nil, 0)
		if err != nil {
			continue
		}

		for _, imp := range node.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if imp.Name != nil && imp.Name.Name != "" && imp.Name.Name != "_" && imp.Name.Name != "." {
				identToImport[imp.Name.Name] = impPath
			} else {
				base := filepath.Base(impPath)
				identToImport[base] = impPath
				if base == "module" {
					parent := filepath.Base(filepath.Dir(impPath))
					identToImport[parent] = impPath
				}
			}
		}

		for _, decl := range node.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.VAR {
				continue
			}
			for _, spec := range genDecl.Specs {
				valSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range valSpec.Names {
					if name.Name != server.AppVarName || i >= len(valSpec.Values) {
						continue
					}
					compLit, ok := valSpec.Values[i].(*ast.CompositeLit)
					if !ok {
						continue
					}
					for _, elt := range compLit.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						keyIdent, ok := kv.Key.(*ast.Ident)
						if !ok || keyIdent.Name != "Modules" {
							continue
						}
						modsLit, ok := kv.Value.(*ast.CompositeLit)
						if !ok {
							continue
						}
						for _, modElt := range modsLit.Elts {
							if sel, ok := modElt.(*ast.SelectorExpr); ok {
								if ident, ok := sel.X.(*ast.Ident); ok {
									moduleIdents = append(moduleIdents, ident.Name)
								}
							}
						}
					}
				}
			}
		}
	}

	var steps []migrationStepData
	usedAliases := make(map[string]bool)
	if hasSignIn {
		steps = append(steps, migrationStepData{Name: signInMigrationName, Alias: "accessmigrate", ImportPath: signInMigrationPath})
		usedAliases["accessmigrate"] = true
		steps = append(steps, migrationStepData{Name: preferencesMigrationName, Alias: preferencesMigrationAlias, ImportPath: preferencesMigrationPath})
		usedAliases[preferencesMigrationAlias] = true
	}
	steps = append(steps, migrationStepData{Name: callQueueMigrationName, Alias: "externalcallsmigrate", ImportPath: callQueueMigrationPath})
	usedAliases["externalcallsmigrate"] = true
	for _, st := range []migrationStepData{
		{Name: idempotencyMigrationName, Alias: "idempotencymigrate", ImportPath: idempotencyMigrationPath},
		{Name: changeLogMigrationName, Alias: "changelogmigrate", ImportPath: changeLogMigrationPath},
		{Name: deviceSyncMigrationName, Alias: "dbsyncmigrate", ImportPath: deviceSyncMigrationPath},
		{Name: versionsMigrationName, Alias: "crudmigrate", ImportPath: versionsMigrationPath},
		{Name: scheduleMigrationName, Alias: "schedulemigrate", ImportPath: scheduleMigrationPath},
	} {
		steps = append(steps, st)
		usedAliases[st.Alias] = true
	}

	for _, ident := range moduleIdents {
		impPath, ok := identToImport[ident]
		if !ok {
			continue
		}
		repoPath := impPath
		if strings.HasSuffix(impPath, "/module") {
			repoPath = strings.TrimSuffix(impPath, "/module")
		}
		migratePkgPath := repoPath + "/migrate"
		repoName := filepath.Base(repoPath)

		if !packageHasMigrate(rootDir, migratePkgPath, repoPath) {
			continue
		}

		alias := ident + "migrate"
		if usedAliases[alias] {
			alias = repoName + "migrate"
		}
		usedAliases[alias] = true

		steps = append(steps, migrationStepData{
			Name:       repoName,
			Alias:      alias,
			ImportPath: migratePkgPath,
		})
	}

	data := migrationsTemplateData{Steps: steps}
	if hasSignIn {
		modes := migrationStepData{Name: signInModesMigrationName, Run: signInModesRun}
		data.Steps = append([]migrationStepData{data.Steps[0], modes}, data.Steps[1:]...)
		data.Imports = append(data.Imports, importData{Alias: authAlias, Path: authImportPath})
	}
	for _, st := range steps {
		data.Imports = append(data.Imports, importData{Alias: st.Alias, Path: st.ImportPath})
	}
	_ = os.Remove(filepath.Join(rootDir, server.GeneratedMigrateDir, "migrations.go"))
	return writeGenerated(filepath.Join(rootDir, server.ConfigDir, dirBackend, "migrations.go"), migrationsTemplateText, data)
}

// backendHasSignIn reports whether a backend.Backend literal in config/backend sets SignIn.
func backendHasSignIn(rootDir string) bool {
	dir := filepath.Join(rootDir, server.ConfigDir, dirBackend)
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
			if sel, ok := lit.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == typeBackend && setsField(lit, fieldSignIn) {
				found = true
				return false
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

func packageHasMigrate(rootDir, migratePkgPath, repoPath string) bool {
	modPath := server.ReadModulePath(rootDir)
	if modPath != "" && strings.HasPrefix(migratePkgPath, modPath+"/") {
		rel := strings.TrimPrefix(migratePkgPath, modPath+"/")
		localDir := filepath.Join(rootDir, rel)
		if dirHasMigrateFunc(localDir) {
			return true
		}
	}

	replaces := readModReplaces(rootDir)
	if repTarget, ok := replaces[repoPath]; ok {
		targetDir := repTarget
		if !filepath.IsAbs(targetDir) {
			targetDir = filepath.Join(rootDir, targetDir)
		}
		if dirHasMigrateFunc(filepath.Join(targetDir, "migrate")) {
			return true
		}
	}
	if repTarget, ok := replaces[migratePkgPath]; ok {
		targetDir := repTarget
		if !filepath.IsAbs(targetDir) {
			targetDir = filepath.Join(rootDir, targetDir)
		}
		if dirHasMigrateFunc(targetDir) {
			return true
		}
	}

	repoBase := filepath.Base(repoPath)
	candidates := []string{
		filepath.Join(rootDir, repoBase, "migrate"),
		filepath.Join(rootDir, "..", repoBase, "migrate"),
		filepath.Join(rootDir, "..", "modules", repoBase, "migrate"),
		filepath.Join(rootDir, "..", "..", "veltylabs", "modules", repoBase, "migrate"),
		filepath.Join(rootDir, "..", "..", "webtyp", repoBase, "migrate"),
	}
	for _, cand := range candidates {
		if dirHasMigrateFunc(cand) {
			return true
		}
	}

	// The app's go.mod decides which version of the module holds the package, not the go.mod of whatever folder this
	// process runs in: without Dir, go/build asks `go list` from the working directory and a module required only by
	// the app (one in the module cache, never a sibling folder) is skipped without a word.
	ctx := build.Default
	ctx.Dir = rootDir
	if pkg, err := ctx.Import(migratePkgPath, rootDir, 0); err == nil && pkg.Dir != "" {
		if dirHasMigrateFunc(pkg.Dir) {
			return true
		}
	}

	return false
}

func dirHasMigrateFunc(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Name.Name == "Migrate" {
				return true
			}
		}
	}
	return false
}

func readModReplaces(rootDir string) map[string]string {
	replaces := make(map[string]string)
	data, err := os.ReadFile(filepath.Join(rootDir, "go.mod"))
	if err != nil {
		return replaces
	}
	lines := strings.Split(string(data), "\n")
	inReplaceBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "replace (") {
			inReplaceBlock = true
			continue
		}
		if inReplaceBlock {
			if trimmed == ")" {
				inReplaceBlock = false
				continue
			}
			parseReplaceLine(trimmed, replaces)
		} else if strings.HasPrefix(trimmed, "replace ") {
			parseReplaceLine(strings.TrimPrefix(trimmed, "replace "), replaces)
		}
	}
	return replaces
}

func parseReplaceLine(line string, replaces map[string]string) {
	parts := strings.Split(line, "=>")
	if len(parts) == 2 {
		src := strings.TrimSpace(parts[0])
		dst := strings.TrimSpace(parts[1])
		srcFields := strings.Fields(src)
		if len(srcFields) > 0 {
			src = srcFields[0]
		}
		dstFields := strings.Fields(dst)
		if len(dstFields) > 0 {
			dst = dstFields[0]
		}
		replaces[src] = dst
	}
}
