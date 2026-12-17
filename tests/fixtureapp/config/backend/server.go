
package backend

import (
	"webtyp.com/appkit/backend"
	"webtyp.com/model"
	"webtyp.com/sqlite"
	"webtyp.com/unixid"
)

// Server is what only the native server decides: the database driver and how ids are made.
//
// Example: built, err := backend.Build(config.App, appbackend.Backend, appbackend.Server, dsn, appbackend.Schema)
var Server = backend.Server{
	Database: sqlite.Open,
	NewIDs:   func() (model.IDGenerator, error) { return unixid.NewUnixID() },
}
