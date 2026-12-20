# Logi Config Repair for macOS

Use this Go utility to find and restore up to six missing Options+ configuration files. The native Mac window shows what it found and asks before copying. It keeps existing files, including files that differ from the backup. It cannot repair the Options+ application or install its services.

## Set up the GUI on your work Mac

Use a normal account on an authorized Mac with Go 1.25 or newer. You need Git and access to the private GitHub repository for the clone. The application uses AppKit and the built-in macOS tools ps, scutil, plutil, open and sqlite3 with JSON support. The vendor folder contains the purego library source, so testing and compilation work offline. No sudo is needed.

**The private backup travels separately from GitHub.** Choose one setup method below. Both lead to the same build commands.

### Option A — Clone main and add your backup

1. Transfer **Logi-Backup-Only.zip** through an approved channel. Extract it in Downloads. Leave the inner `Logi-Config.zip` compressed. Check that `Logi-Config.zip` and `archive.sha256` are together in `~/Downloads/Logi-Backup-Only`.
2. Open Terminal in a writable folder where you want to keep the project. Run each command separately. Stop if any command fails.

```sh
git clone --branch main https://github.com/ibdavo/logi-restore-mac.git
cd logi-restore-mac
cp -n "$HOME/Downloads/Logi-Backup-Only/Logi-Config.zip" .
cp -n "$HOME/Downloads/Logi-Backup-Only/archive.sha256" .
```

If you already have **Logi-Config-GUI-v2.zip** or **Logi-Config-GUI-v3.zip**, you can copy those same two files from its extracted folder instead. Keep them beside go.mod. Never commit the personal backup, checksum or logs.

If you previously cloned the feature branch, open Terminal in that clone, save any local edits, and run `git fetch origin`, `git switch main` and `git pull --ff-only origin main`. Keep the existing backup pair if it is current. Rebuild below.

### Option B — Use the complete ZIP without GitHub

Extract **Logi-Config-GUI-v3.zip** into a writable folder. Leave the inner **Logi-Config.zip** compressed. In Terminal type `cd ` with a trailing space, drag the extracted **Logi-Config-GUI** folder into Terminal and press Return. The two private files are already included.

### Compile and launch

Run these commands from the folder containing go.mod. Stop if a test or build fails.

```sh
go version
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
go test -mod=vendor ./...
go build -mod=vendor -o logi-restore .
./logi-restore -gui
```

Keep Terminal open while using the window. Choose **Exit** at the bottom right or use the red close button. If a scan, repair or verification is running, the window waits for it to finish and its log to close. On error the window stays open for review. Choose Exit again when ready. Avoid force quitting or closing Terminal while the tool is working. On later visits, open Terminal in the same folder and run just `./logi-restore -gui`. Build on the destination Mac so Go selects its processor automatically.

## Using the window

1. Choose **Scan**. Green means present or verified. Amber means the file differs and was preserved. Red means missing or requiring review. Read the text beside each file.
2. If files are missing, quit Options+ and its user agent in Activity Monitor and scan again. **Repair** becomes available when there are gaps, the backup passes checks, the app and agent are installed and idle, and the scan has no blocking errors. Ask IT if a managed agent restarts. Leave journal files and existing preferences in place.
3. Choose **Repair** and confirm. The program rechecks paths and copies only missing files. Check the copied and verified totals. If they differ, review the log before reopening Options+.
4. **View Log** opens the latest report in a text editor. **Export Log** saves a separate Logi-report-*.txt in your Downloads folder. Export the repair report before choosing Verify if you want a copy of that specific run. Each original log remains in the launch folder.
5. Choose **Verify** for a new read-only scan. Reopen Options+ and check startup and assignments. If the missing-files message remains, save its exact text along with the log for IT.

The package includes private device and application metadata. Use an approved transfer channel. Logs contain local paths. Review them before sharing. The utility does not email or upload anything.

## Optional command line

Run `./logi-restore` for a read-only preview. Run `./logi-restore -apply` to request missing-file recovery without a graphical confirmation. The CLI exit codes below apply to these commands. Scan and Verify both log as PREVIEW, and Repair logs as APPLY.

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
