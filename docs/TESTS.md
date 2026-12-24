| Name | rule |
|---|---|
| [TestDetectRegisterArgs](../register_args_test.go) | DetectRegisterArgs |
| [TestEscapeHatch_UserMainNotOverwritten](../tests/maingen_test.go) | EscapeHatch_UserMainNotOverwritten |
| [TestFixtureApp_BrowserMainCompilesForWasm](../tests/fixtureapp_test.go) | FixtureApp_BrowserMainCompilesForWasm |
| [TestFixtureApp_GeneratedFilesAreCurrent](../tests/fixtureapp_test.go) | FixtureApp_GeneratedFilesAreCurrent |
| [TestFixtureApp_MainsDoNotImportTheGenerator](../tests/fixtureapp_test.go) | FixtureApp_MainsDoNotImportTheGenerator |
| [TestFixtureApp_ServerAndMigrateMainsCompile](../tests/fixtureapp_test.go) | FixtureApp_ServerAndMigrateMainsCompile |
| [TestGenerateMain_App](../tests/maingen_test.go) | GenerateMain_App |
| [TestGenerateMain_MigrateOfARequiredSubpackage](../tests/maingen_test.go) | A required module's subpackage in App.Modules gets its migrate step even when the generator runs from another folder. |
| [TestGenerateMain_OfflineAppGetsTheDeviceDatabase](../tests/maingen_test.go) | an app whose config sets browser.Module.Offline gets IndexedDB and frontend.Device in its browser main |
| [TestGenerateMain_HandWrittenNotTouched](../tests/maingen_test.go) | GenerateMain_HandWrittenNotTouched |
| [TestGenerateMain_Idempotent](../tests/maingen_test.go) | GenerateMain_Idempotent |
| [TestGenerateMain_OldHeaderRewritten](../tests/maingen_test.go) | GenerateMain_OldHeaderRewritten |
| [TestGenerateMain_ParsesAndImportsRoutes](../tests/maingen_test.go) | GenerateMain_ParsesAndImportsRoutes |
| [TestGenerateMain_PlainHTTPAndNoCARoute](../tests/maingen_test.go) | GenerateMain_PlainHTTPAndNoCARoute |
| [TestGenerateMain_WritesWebServerMainGo](../tests/maingen_test.go) | GenerateMain_WritesWebServerMainGo |
| [TestMainGen_UpgradesLibrariesWhenOutputChanges](../tests/maingen_test.go) | MainGen_UpgradesLibrariesWhenOutputChanges |
| [TestMainGen_ForReleaseNeverUpgrades](../tests/maingen_test.go) | GenerateMainForRelease writes the mains and never runs go get (D41) |
| [TestMainGen_RemovedWrittenOnce](../tests/maingen_test.go) | MainGen_RemovedWrittenOnce |
| [TestMainGen_SignInMigratesAccessFirst](../tests/maingen_test.go) | with Backend.SignIn: access first, then the tables of the chosen sign-in modes (`auth.MigrateModes`, D82), and the external calls queue table always migrated |
| [TestMainGen_OldConfigLayoutRefused](../tests/maingen_test.go) | an app with config/services or config/screens receives ErrOldConfigLayout and no file is written |
| [TestMainGen_ScreensInConfigRoot](../tests/maingen_test.go) | config/browser.go with Offline generates config.Browser and IndexedDB in the browser main |
| [TestMaingen_RefusesAppWithoutServicesPackage](../tests/maingen_test.go) | Maingen_RefusesAppWithoutServicesPackage |
| [TestMaingen_UsesSideSpecificDevtoolsImports](../tests/maingen_test.go) | web/server imports devtools/backend and web/browser imports devtools/frontend |
| [TestGenerateMain_ServerUsesHttpdFromEnv](../tests/maingen_test.go) | web/server/main.go calls httpd.FromEnv() |
| [TestGenerateMain_UnresolvedModuleMigrateFailsInsteadOfDropping](../tests/maingen_test.go) | A module whose migrate package cannot be resolved fails generation instead of being dropped from the Schema (D41) |
