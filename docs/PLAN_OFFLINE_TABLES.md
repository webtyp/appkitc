---
PLAN: "feat: every app migrates the tables of idempotent writes, the change log and device sync"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark it 🟢 local in the master's F2b row and stop. Never push,
> tag or publish (skill `master-plan` «Local execution»).

# appkitc — offline tables (offline-first F2b, part 1 of 3)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D1, D4, D14). `appkit` (part 3) always mounts the
idempotency middleware (a queued write sent twice is applied once) and, when a module works offline, wraps the
database in a change log and serves `dbsync`. Their tables must exist. Like `externalcalls` (`migrations.go:56`), every
app gets them and lists no module for them: the app cannot forget a table.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Stage 1 — the steps (apply exactly)

`migrations.go`, after the `callQueueMigration…` const block:

```go
// Every app gets the tables of offline work: appkit always answers a repeated write once (idempotency) and, when a
// module works offline, logs every change (changelog) and registers each device (dbsync). The app lists no module for
// them.
const (
	idempotencyMigrationName = "idempotency"
	idempotencyMigrationPath = "webtyp.com/idempotency/migrate"
	changeLogMigrationName   = "changelog"
	changeLogMigrationPath   = "webtyp.com/changelog/migrate"
	deviceSyncMigrationName  = "dbsync"
	deviceSyncMigrationPath  = "webtyp.com/dbsync/migrate"
)
```

In `generateMigrationsFile`, right after
`usedAliases["externalcallsmigrate"] = true`:

```go
	for _, st := range []migrationStepData{
		{Name: idempotencyMigrationName, Alias: "idempotencymigrate", ImportPath: idempotencyMigrationPath},
		{Name: changeLogMigrationName, Alias: "changelogmigrate", ImportPath: changeLogMigrationPath},
		{Name: deviceSyncMigrationName, Alias: "dbsyncmigrate", ImportPath: deviceSyncMigrationPath},
	} {
		steps = append(steps, st)
		usedAliases[st.Alias] = true
	}
```

## Stage 2 — test

`tests/maingen_test.go`, after the `externalcalls` check (line 609-611):

```go
	for _, step := range []string{
		`{Name: "idempotency", Run: idempotencymigrate.Migrate}`,
		`{Name: "changelog", Run: changelogmigrate.Migrate}`,
		`{Name: "dbsync", Run: dbsyncmigrate.Migrate}`,
	} {
		if i := strings.Index(got, step); i == -1 || i > mod1 {
			t.Fatalf("the offline tables must always be migrated before the app's modules (%s):\n%s", step, got)
		}
	}
```

Regenerate the fixture app (`tests/fixtureapp/config/services/migrations.go`) the way the repo's tests already do it;
it gains the three steps after `externalcalls`.

## Stage 3 — documentation

`docs/ARCHITECTURE.md`, where it lists the steps every app gets (`externalcalls`): add `idempotency`, `changelog`,
`dbsync`, with the reason in one line each.

## Delivery check

```bash
gotest   # in appkitc/ ✅
grep -c "dbsyncmigrate" tests/fixtureapp/config/services/migrations.go   # ≥ 1
```
