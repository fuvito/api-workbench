# `clrsig conform` adds its run to Coverage (B-008)

Status: **In progress**: built 2026-12-28, not released

## Summary

The app can add a Conformance run to Coverage ("Add this run to Coverage"). `clrsig conform` cannot: it records to history only. So **Get CLI command** cannot reproduce that option.

## Goals / non-goals

- **Goal:** `clrsig conform --workspace DIR` adds the run to that workspace's Coverage, exactly as the app does.
- **Non-goal:** changing what Coverage counts, or recording without being asked.

## Requirement review

- **Consistency:** `clrsig run` already has `--workspace` (`-w`) for this. Today the rule for a conformance run lives in the desktop service, which breaks "the Go core is the product".
- **Format:** the Coverage store does not change.
- **Size:** small.
- **Smaller alternative:** say in the app that the option has no command. Cheaper, but leaves CI without Coverage.

## Design

1. Move the recording rule from `apps/desktop/wails/conformance_service.go` into `packages/core`, and call it from both.
2. Add `--workspace`/`-w` to `conform`. The same limits apply: a run filtered by `--tags`, `--paths` or `--changed-against` is not added, nor is a run that checked nothing.
3. One line on stderr says whether it was added, and why not. The exit code never changes because of Coverage. `--list` ignores the flag.
4. Get CLI command includes `-w` when the box is ticked.

**Security:** credentials in a spec address are redacted before storing, as the app does now. Writes stay inside the named folder.

## Phasing and acceptance criteria

One phase. A CLI run and an app run of the same spec and environment land on the same Coverage card with the same counts.

## Testing

Go tests in the core for each "not added" reason; a CLI test with a local server; the parity test for the flag.

## Documentation impact

CLI guide, user guide, `clispec` catalog, change log, engineering changelog.

## Risks

A project that always passes `-w` in CI writes a store nobody keeps. The guide says to commit it or upload it, as for `run`.

## Open decisions

1. Should `-w` default to the folder of `clrsig.yaml`? **Recommendation: no**, ask for it, as `run` does.

## Decision log

- 2026-12-28: proposed for the next release (owner chose the item); design not yet agreed.
- 2026-12-28: agreed as recommended (owner).
