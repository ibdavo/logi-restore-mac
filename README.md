# Logi configuration recovery for macOS

Extract the outer ZIP. Keep Logi-Config.zip compressed beside archive.sha256 and the Go files. This is a personal backup containing device and application metadata. Transfer it only through a channel authorized by your workplace. It contains no application, installer or compiled executable.

## Run on the work Mac

Requires a normal Mac user account, Go 1.25 or newer, macOS ps, plutil and sqlite3 with JSON support. No sudo, internet or additional packages. In Terminal type cd and a space, drag the extracted Logi-Config-Repair folder into Terminal and press Return. Run each command separately and stop if a test or build fails.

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

Each file is checked independently. Existing files stay intact even when different. Changes to the supplied snapshot and JSON files have passed structural checks only. Options+ may regenerate preferences or expect different fields. The tool does not infer a startup dependency from absence alone.

## Recovery and logging

The program checks the adjacent SHA-256 digest, the fixed ZIP layout, SQLite integrity and profile structure, JSON parsing and plist syntax before copying. The supplied digest detects accidental corruption. It cannot authenticate a replaced package. Standard app and agent executable paths are required to copy. Other component and machine-specific checks are advisory. No installation metadata, permissions, cookies, Flow identities or launch services are transferred.

Each run writes Logi-restore-<random>.log in the current working directory. UTC events show the mapping, sizes, hashes, decisions, copy results and verification. Logs include personal paths. Keep them private. Usage and startup errors appear in Terminal.

- initially_missing_config counts gaps before copying. different_preserved counts existing files with different hashes. Journal changes are excluded from database comparisons.
- RESULT lists every destination published. Compare copied and verified. If they differ, stop and have IT review the log. Each file is published independently with no overwrite. There is no batch rollback.
- report_only_absent and unavailable_components are informational counts. These files may vary by installation. An absent diagnostic item does not prove a defect.
- Exit 0 means the scan or requested operations completed. Exit 1 means review required, possibly after partial recovery. Exit 2 indicates usage or package setup error. Exit 3 indicates component warnings.

The tool refuses unsafe paths, checks for running processes before writing, and checks for database journal files when settings.db is missing. Process checks are best effort. Keep the original archive intact for repeat runs. For a trusted digest from a separate source use -sha256 followed by the value. Developers can run make check. The optional private test uses LOGI_TEST_ARCHIVE and LOGI_TEST_SHA256 for the four-file bundle.
