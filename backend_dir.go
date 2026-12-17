package appkitc

import (
	"errors"
	"os"
	"path/filepath"

	"webtyp.com/server"
)

// Where an app declares its server side: config/backend (package backend). The screens live in config itself.
const (
	dirBackend     = "backend"
	packageBackend = "package backend"
)

// RemovedFile is the app's []ddl.Removed, relative to the app root: webtyp dev's DATABASE tab rewrites it.
const RemovedFile = "config/backend/removed.go"

// ErrOldConfigLayout: the app still has config/services or config/screens.
var ErrOldConfigLayout = errors.New("config/services and config/screens no longer exist: move config/services to config/backend (package backend) and the files of config/screens to config (package config)")

var errMissingBackendDir = errors.New("config/backend is missing: move Backend and Server to config/backend (package backend) and Browser to config (package config)")

// checkConfigLayout refuses an app still using config/services or config/screens, and requires config/backend.
func checkConfigLayout(rootDir string) error {
	for _, old := range []string{"services", "screens"} {
		if _, err := os.Stat(filepath.Join(rootDir, server.ConfigDir, old)); err == nil {
			return ErrOldConfigLayout
		}
	}
	info, err := os.Stat(filepath.Join(rootDir, server.ConfigDir, dirBackend))
	if err != nil || !info.IsDir() {
		return errMissingBackendDir
	}
	return nil
}
