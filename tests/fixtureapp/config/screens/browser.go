//go:build wasm

package screens

import (
	"webtyp.com/appkit/browser"
	passkeyentry "webtyp.com/auth/passkey/entry"
	"webtyp.com/model"
	"webtyp.com/rpc"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

// Browser is what runs in the browser of the fixture app: no module screens, the passkey entry screen (wasm only:
// WebAuthn exists only in a browser).
//
// Example: browser.Run(config.App, screens.Browser, layoutapp.New(devtools.Menu()))
var Browser = browser.Browser{
	Caller: rpc.NewCaller(""),
	NewIDs: func() (model.IDGenerator, error) { return unixid.NewUnixID() },
	SignIn: []view.EntryScreen{passkeyentry.Screen},
}
