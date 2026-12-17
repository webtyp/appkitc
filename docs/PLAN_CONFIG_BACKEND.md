---
PLAN: "refactor: config/backend replaces config/services, the screens move to the config root (ARCHITECTURE D91)"
EXECUTOR: local
REVIEWER: none
---

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Ejecución local:** cuando pase la verificación de entrega, marca 🟢 local en la fila D91 de
> `webtyp/docs/ARCHITECTURE_MASTER_PLAN.md` y detente. Nunca hagas push, tag ni publiques (skill `master-plan`
> «Local execution»).

# appkitc — el lado servidor de `config/` se llama `backend` (D91)

## Por qué

Los lados del ecosistema son la raíz (compartida), `frontend/`, `backend/` y `buildassets/` (skill **project-layout**
«Sides»), y solo `backend/` se aísla. `config/` usaba otros dos nombres, `services` (servidor) y `screens` (navegador),
y el control de lados solo reconoce `backend` (`sitec/wasm_builder_exec.go:168`, `devflow/sides.go:22`): si el
navegador importaba `config/services`, nadie lo rechazaba por carpeta. Decisión del dueño (P47 B): `config/backend/`
para el servidor, y las pantallas a la raíz de `config/`.

## Puerta de api-design

- **Búsqueda en el ecosistema:** `grep -rln 'config/services\|config/screens'` en ambos árboles: lo usan solo
  `appkitc` (generador y `tests/fixtureapp`), `app` (`app_migrate_removed.go:17`) y `veltylabs/mjosefa-cms`; el resto
  son comentarios y documentación (lista en la Etapa 4). Se **extiende** la convención `backend/` que ya existe; nada nuevo.
- **Precedentes:** SvelteKit `$lib/server` (https://svelte.dev/docs/kit/server-only-modules), React Router `.server`
  (https://reactrouter.com/api/framework-conventions/server-modules): una sola marca de «solo servidor», reconocida por
  la herramienta de build. Ya son el precedente de **project-layout**; aquí se aplica también a `config/`.
- **Nombres:** `config/backend` (paquete `backend`) y `config.Browser`. Donde un archivo importa también
  `webtyp.com/appkit/backend`, el paquete de la app se importa **siempre** con el alias `appbackend` («el backend de la
  app»): `backend.Build(config.App, appbackend.Backend, appbackend.Server, …, appbackend.Schema)`.
- **Balance:** conceptos −1 (`services`/`screens` dejan de existir; queda el lado `backend` que ya se conocía) · carpetas
  de `config/` −1 · formas de hacer lo mismo −1.
- **Qué borra:** `dirServices`, `dirScreens`, `packageServices`, `moveToServices` y `ErrNoServicesPackage`
  (`services.go`); el camino viejo `config/removed.go` y la copia de la ruta en `app` (Etapa 3).

## Etapa 1 — generador (`appkitc`)

1. `services.go` → renombrar a `backend_dir.go` con:
   ```go
   // Where an app declares its server side: config/backend (package backend). The screens live in config itself.
   const (
       dirBackend     = "backend"
       packageBackend = "package backend"
   )

   // RemovedFile is the app's []ddl.Removed, relative to the app root: webtyp dev's DATABASE tab rewrites it.
   const RemovedFile = "config/backend/removed.go"

   // ErrOldConfigLayout: the app still has config/services or config/screens.
   var ErrOldConfigLayout = errors.New("config/services and config/screens no longer exist: move config/services to config/backend (package backend) and the files of config/screens to config (package config)")
   ```
   `checkConfigLayout(rootDir string) error`: devuelve `ErrOldConfigLayout` si existe `config/services` o
   `config/screens`, y un error que nombra la carpeta si falta `config/backend`. Borrar `moveToServices`,
   `ErrNoServicesPackage`, `dirServices`, `dirScreens`, `packageConfig`, `packageServices`, `GeneratedRemovedFile`.
   `errors.New`, como el código actual (`appkitc` es herramienta de desarrollo: AGENTS.md «Stdlib is legitimate here»).
2. `generate.go:52,65,71,84`: `data.Browser = "config.Browser"`; las rutas usan `dirBackend`; `moveToServices` →
   `checkConfigLayout`; `removed.go` se escribe en `filepath.Join(rootDir, RemovedFile)`.
3. `offline.go:14-24`: lee los archivos `.go` de `config/` (raíz, sin bajar a subcarpetas) en vez de `config/screens`;
   comentarios a `config.Browser`.
4. `migrations.go:40,220-225`: `dirBackend`; comentarios a `config/backend`.
5. `templates.go`:
   - servidor (`:67-101`): import `appbackend "{{.ModulePath}}/config/backend"`; `services.` → `appbackend.`.
   - migrate (`:127-140`): import `appbackend "{{.ModulePath}}/config/backend"`; `services.` → `appbackend.`.
   - `removedTemplateText` y `migrationsTemplateText`: `package backend`; comentarios a `config/backend/removed.go`.
   - navegador (`:195-202`): quitar el import de `config/screens`; `b := config.Browser`; comentario a
     `config: browser.Module.Offline`.
6. `templates.go:10-11` y `README.md`, `AGENTS.md` («This repo»), `docs/ARCHITECTURE.md`, `docs/TESTS.md`,
   `docs/diagrams/GENERATED_MAINS.md`: `config/services` → `config/backend`, `config/screens` → `config`.

## Etapa 2 — pruebas y fixture (`appkitc/tests`)

1. `git mv tests/fixtureapp/config/services tests/fixtureapp/config/backend`; cambiar `package services` →
   `package backend` en `backend.go` y `server.go`; `git mv tests/fixtureapp/config/screens/browser.go
   tests/fixtureapp/config/browser.go` con `package config`; borrar la carpeta `screens`.
2. `tests/maingen_test.go`: `writeConfigApp` (`:205-210`) crea `config/backend`; cada `services.` esperado →
   `appbackend.`; `screens.Browser` → `config.Browser`; `config/services/` → `config/backend/`; `package services` →
   `package backend`; la prueba offline (`:393-411`) escribe `config/browser.go` con `package config`.
3. Pruebas nuevas (fallan hoy):
   - `TestMainGen_OldConfigLayoutRefused`: una app con `config/services/` recibe `ErrOldConfigLayout` y no se escribe
     ningún archivo.
   - `TestMainGen_ScreensInConfigRoot`: `config/browser.go` con `Offline` → el main del navegador usa `config.Browser`
     e IndexedDB.
4. `APPKITC_UPDATE_FIXTURE=1 gotest` regenera los goldens; luego `gotest` sin la variable.

## Etapa 3 — `webtyp/app` (con `replace webtyp.com/appkitc => ../appkitc` en `app/go.mod`)

`app_migrate_removed.go:14-26`: `removedFilePath` devuelve `filepath.Join(rootDir, appkitc.RemovedFile)` si existe,
o `""`; se borra la lista con `config/services/removed.go` y el camino viejo `config/removed.go`.
`tests/database_tab_test.go:71` escribe `config/backend/removed.go` con `package backend`. `gotest` en `app`.

## Etapa 4 — comentarios, README y skills (solo texto; se publican con la próxima cascada)

Reemplazar `services.X` → `appbackend.X`, `screens.Browser` → `config.Browser`, `config/services` → `config/backend`,
`config/screens` → `config`:
`appkit/backend/build.go:43,360,396` · `appkit/browser/browser.go:69,87` · `appkit/README.md:40-111` ·
`devtools/backend/server.go:17` · `devtools/frontend/menu.go:16` · `layout/app/browser.go:26` · `view/session.go:32` ·
`ddl/capture.go:19` · `migrate/migrate.go:60,93` · `webmcp/webmcp.go:15,24` (texto de error: luego `langc sync .` en
`webmcp`) · `webmcp/README.md:13-16` · skills `project-layout` (árbol `:12-24` y párrafo `:36-41`), `app-server-main`,
`app-modules`, `printable-documents`, `sign-in-and-permissions` en `webtyp/devskills/skills/`, luego `devskills -f`.
`gotest` en cada repo de código tocado (`appkit`, `devtools`, `layout`, `view`, `ddl`, `migrate`, `webmcp`).

## Verificación de entrega

```bash
cd ~/Dev/Project/webtyp/appkitc && gotest                    # ✅, sin sides ❌
cd ~/Dev/Project/webtyp/app && gotest                        # ✅
grep -rn 'config/services\|config/screens\|screens\.Browser\|services\.\(Backend\|Server\|Schema\)' \
  --include=*.go --include=*.md ~/Dev/Project/webtyp | grep -v '_MASTER_PLAN\|PLAN_CONFIG_BACKEND'   # vacío
test ! -e ~/Dev/Project/webtyp/appkitc/tests/fixtureapp/config/services
```

Después: `veltylabs/mjosefa-cms/docs/PLAN_CONFIG_BACKEND.md`.
