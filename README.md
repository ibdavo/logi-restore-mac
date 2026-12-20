# Logi configuration recovery for macOS

**Terminal utility. No graphical interface.** Default mode previews changes. Use the six-file package for this version.

Extract the outer ZIP. Keep Logi-Config.zip compressed beside archive.sha256 and the Go files. This is a personal backup containing device and application metadata. Transfer it only through a channel authorized by your workplace. It contains no application, installer or compiled executable.

## Run on the work Mac

Requires a normal Mac user account, Go 1.25 or newer, macOS ps, scutil, plutil and sqlite3 with JSON support. No sudo, internet or additional packages. In Terminal type cd and a space, drag the extracted Logi-Config-Extended folder into Terminal and press Return. Run each command separately and stop if a test or build fails.

```sh
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
go test ./...
go build -o logi-restore .
./logi-restore
```

Preview is read-only for Options+. Review PLAN, REVIEW and REPORT ONLY messages. If there are missing portable files and the app and agent are installed, quit Options+ and its user agent using Activity Monitor before applying. If a managed agent restarts, ask IT for help.

```sh
./logi-restore -apply
```

Reopen Options+ and check startup and assignments. Run preview again. If a missing-files alert remains, preserve its exact wording and the log for IT. Do not delete existing files to force replacement.

## How paths work

The program looks beside the compiled executable for its archive and digest. Keep them together. It gets the home directory from the current macOS account, including nonstandard home locations. It uses a fixed list of destinations rather than extracting arbitrary paths. The archive's root settings.db is mapped to the same support directory as the JSON files.

| File | Location relative to the work account's home | Content |
|---|---|---|
| settings.db | Library/Application Support/LogiOptionsPlus | Consolidated profiles with stale source icon paths and some account metadata removed |
| config.json | Library/Application Support/LogiOptionsPlus | Device onboarding and migration lists |
| cc_config.json | Library/Application Support/LogiOptionsPlus | Interface preferences without the source host ID |
| com.logi.optionsplus.plist | Library/Preferences | Four Mac interface preferences |
| CrossSupportedDevices.json | Library/Application Support/LogiOptionsPlus | Original null placeholder |
| flow/config.xml | Library/Application Support/LogiOptionsPlus/flow | Generated with the work Mac LocalHostName and .local suffix |

Each file is checked independently. Existing files stay intact even when different. Changes to the supplied snapshot and JSON files have passed structural checks only. Options+ may regenerate preferences or expect different fields. The tool does not infer a startup dependency from absence alone.

## Recovery and logging

The program checks the adjacent SHA-256 digest, the fixed ZIP layout, SQLite integrity and profile structure, JSON parsing and plist syntax before copying. The supplied digest detects accidental corruption. It cannot authenticate a replaced package. Standard app and agent executable paths are required to copy. Other component and machine-specific checks are advisory. No installation metadata, permissions, cookies, source Flow identities or launch services are installed.

Each run writes Logi-restore-<random>.log in the current working directory. UTC events show the mapping, sizes, hashes, decisions, copy results and verification. Logs include personal paths. Keep them private. Usage and startup errors appear in Terminal.

- initially_missing_config counts gaps before copying. different_preserved counts existing files with different hashes. Journal changes are excluded from database comparisons.
- RESULT lists every destination published. Compare copied and verified. If they differ, stop and have IT review the log. Each file is published independently with no overwrite. There is no batch rollback.
- report_only_absent and unavailable_components are informational counts. These files may vary by installation. An absent diagnostic item does not prove a defect.
- Exit 0 means the scan or requested operations completed. Exit 1 means review required, possibly after partial recovery. Exit 2 indicates usage or package setup error. Exit 3 indicates component warnings.

The tool refuses unsafe paths, checks for running processes before writing, and checks for database journal files when settings.db is missing. Process checks are best effort. Keep the original archive intact for repeat runs. For a trusted digest from a separate source use -sha256 followed by the value. Developers can run make check. The optional private test uses LOGI_TEST_ARCHIVE and LOGI_TEST_SHA256 for the six-file bundle.

## Interpreting missing files

MANIFEST lines check the destination installation.json for standard Options+ resources before repair. User paths for the device placeholder map to the current home. The scan checks presence only. Missing resources can include optional components. Never use this list as authority to install system files.

The additional files reviewed are listed below. Sizes are uncompressed source bytes. Only the first two are eligible for automatic repair alongside the original four.

| Source | Bytes | Decision |
|---|---:|---|
| CrossSupportedDevices.json | 4 | Restore the original JSON null if absent |
| flow/config.xml | 45 | Build from the local Bonjour name without paired devices |
| permissions.json | 33 | Source records permissions granted. Use local macOS permission prompts |
| macros.db | 16,384 | No saved macros. Only a migration-completed flag |
| privacy_settings.db | 20,480 | Keep local consent choices |
| current.json | 135,128 | Use local build and update information |
| installation.json | 225,285 | Inspect the local file list. Preserve local service and uninstall paths |
| devices.json | 403,127 | Reference only. No matching file digest in the source installer list |
| app_permissions.json | 361 | Keep workplace feature controls |
| card_presets/card_presets_osx.json | 268,928 | Reference only. Source file digest differs from the source installation record |

IT-reference contains two JSON catalogs from build 900669 (3.10.1050079) for comparison. The program never installs these files. Different digests can reflect later updates. Use the authorized installer for missing application resources. No automatic copy runs in /Library or /Applications.

For a repeatable build use the extracted source directory and keep the compiled tool alongside its data. If Go reports a missing module, verify Terminal is inside the extracted folder containing go.mod. If the host lookup fails, Flow is skipped and the other files are evaluated independently. A fresh preview checks the result. Verify startup on the destination Mac separately.
