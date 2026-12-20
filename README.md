# Logi Restore for macOS

This utility fills one gap in an existing Options+ installation. It can copy a missing settings.db from the enclosed personal backup. It never merges, replaces or deletes existing settings. If Options+ already created a default database, expect a skip. A different file hash alone does not establish corruption or a difference in device assignments.

## Requirements

- An authorized work Mac with Options+ installed for your user. Use the same or a compatible Options+ version. Check with IT before transferring personal settings or running code.
- Go 1.25 or newer already installed, macOS Terminal, /bin/ps and /usr/bin/sqlite3 with JSON support. No network, package downloads, administrator account or sudo required.
- A writable local directory and a trusted ZIP with a single consolidated settings.db. Keep both ZIPs private. They can include device identifiers, local paths and account metadata. A checksum alongside a ZIP detects accidental corruption. Compare with the trusted original separately to detect substitution.

## Build and preview

Extract the outer ZIP. Leave Logi-Settings.zip compressed. In Terminal type cd followed by a space, drag the extracted Logi-Restore folder into Terminal and press Return. Run these commands one at a time. Stop on build or test failure.

```sh
go version
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
go test ./...
go build -o logi-restore .
./logi-restore -sha256 "$(cat archive.sha256)"
```

Preview writes a private log and uses temporary validation files. It does not change your Options+ folders. Review the SUMMARY and all warnings before proceeding.

## Restore a missing file

Only proceed for a missing database on a working installation. Quit Options+ and its agent using Activity Monitor. If the agent restarts automatically, consult IT. Do not disable management controls or remove journal files. Run from the same directory.

```sh
./logi-restore -sha256 "$(cat archive.sha256)" -apply
```

The destination is ~/Library/Application Support/LogiOptionsPlus/settings.db. The tool checks for matching process names twice around staging, excluding the updater. Process checks are best effort. A same-directory hard link prevents overwriting a database created concurrently. Missing directories may be created. No system files are changed.

## Read the result

Each run creates Logi-restore-<random>.log in the current directory with UTC times, component paths, file sizes, SHA-256 checksums, decisions, errors and totals. Keep logs private because paths can identify your account. Startup and usage errors appear in Terminal. No database contents are logged.

- copied=1 verified=1 means the published bytes matched the backup. Reopen Options+ and test device assignments. This does not verify application compatibility.
- skipped=1 means an existing file was preserved. For differing settings use the approved Options+ backup restore workflow. Never delete a database to force this utility to copy.
- copied=1 verified=0 means publication occurred but verification failed. Stop and have IT inspect the file and log before reopening Options+. There is no automatic rollback.
- unavailable_components counts missing or inaccessible standard paths. The app and agent are mandatory for copying. Updater and launch files are advisory. These checks do not verify code signatures, pairing, permissions or service health. IT must repair missing software.
- Exit 0 means completed preview, verified copy or matching file. Exit 1 means review required, including conflicts. Exit 2 means usage error. Exit 3 means component warnings. Check the mode and counters even on exit 0.

## Repeat recovery

Keep the original package unchanged. For a future backup use a trusted, consistent SQLite snapshot that includes committed journal changes. Never copy a live database on its own. ZIP just settings.db at archive root. Both ZIP and extracted file must be at most 32 MiB. On the trusted source Mac record the archive digest with shasum -a 256 and provide its 64-character value via -sha256 and the new path via -zip. Preview again. Other database formats or future schemas may fail validation.

See PLAN.md for the proposal, scope and acceptance criteria. Developers can run make check for formatting, vet, tests and both architectures. The private archive test is optional and uses LOGI_TEST_ARCHIVE and LOGI_TEST_SHA256. No private backup belongs in source control.
