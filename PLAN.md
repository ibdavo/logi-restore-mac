# Requirements and recovery proposal

Recover missing Options+ configuration files for the current macOS user from a trusted, consolidated ZIP. No administrator privileges, cloud services, persistent application state, downloads or spending. The only outputs are the recovered files and local audit reports. Track only the reviewed configuration bundle and digest in this private repository.

1. Inventory standard app, agent, updater and launch files. Report missing components for IT. Do not install software or modify system directories.
2. Verify a separately supplied SHA-256 digest, a fixed set of portable preferences and a regular settings.db entry, bounded size and SQLite integrity. Preview by default.
3. Require explicit apply, installed app and agent, idle processes, no database sidecars and a safe user destination. Stage privately, publish without replacement and verify contents. Preserve any existing file, including conflicting settings.
4. Log timestamped decisions, source, destination, sizes, hashes, errors, totals and next steps without recording settings contents. Fail closed on preflight errors.
5. Accept after local Go tests, vet, Intel and Apple silicon builds, actual archive preview and isolated copy/repeat test. Real workplace compatibility and profile behavior require a separate authorized Mac trial.

Prerequisites include a Go toolchain, macOS system tools, a trusted backup and workplace approval. Existing settings migration, OS permissions, pairing and repair of missing binaries remain outside this utility. Avoid changing an existing profile because it may contain newer work-specific settings.

## Configuration-only revision for issue #3

Compare portable JSON preferences, the preference plist and consolidated database independently. Resolve logical User/ paths against the destination account. Strip source display, host, login and permission flags from JSON. Remove stale artwork paths from the packaged snapshot. Keep machine and installation state diagnostic-only. Validate each input before publishing any, retain per-file logs, and test mixed missing and populated targets under a different home. No app, installer or executable payload.

## Additional file review for issue #4

Restore the null device placeholder and render Flow XML using the destination Bonjour name. Require valid local host syntax and never copy Flow pairings. Retain the two versioned catalogs as separate reference data for authorized IT review. Leave consent, permissions, empty migration state and installer metadata on the target. Validate hostname substitution, partial reruns and extraction using README commands.

## Native interface for issue #5

Use Go and AppKit through a vendored purego bridge. Reuse the recovery engine, gate Repair on a current preview and confirmation, display per-file outcomes and keep a separate log for every pass. Accept after offline build checks for Intel and Apple silicon, GUI smoke test on this Mac and verification of the source archive. Keep raw inputs and logs outside Git. No additional spending.

## Safe exit for issue #6

Exit, window close and application quit must wait until perform returns after log sync and close. Reject duplicate work while pending. Leave errors visible for review. Test idle and queued termination, then rebuild the offline package.

## Clone-only setup for issue #7

With the owner's approval, include the reviewed snapshot and checksum in the private repository. Remove host history, serial records and unnecessary telemetry. Preserve both profiles and the six-file format. Verify repository visibility, archive integrity, profile equivalence, offline builds and a read-only scan from a new clone. Keep original source data and run logs local.
