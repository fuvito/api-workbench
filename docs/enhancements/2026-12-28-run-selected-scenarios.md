# Run scenarios by name (B-022)

Status: **In progress**: phase 1 built 2026-12-28, not released

## Summary

`clrsig run` takes files and folders. Running "the login ones" means naming each file.

## Goals / non-goals

- **Goal:** `clrsig run scenarios/ --name 'login*'` runs the matching files.
- **Non-goal:** tags, for now. A scenario has no `tags` field, so tags change the file format.

## Requirement review

- **Consistency:** `conform` has `--tags` for OpenAPI tags. Scenario tags would be a second meaning of the word.
- **Format:** selecting by name changes no file. Tags would need `format-spec.md`, a migration note, and older releases would have to tolerate the key.
- **Need:** folders already group scenarios, so this is a convenience.
- **Size:** small for names, medium with tags.

## Design

1. `--name PATTERN`, repeatable; a scenario runs if any pattern matches. `*` and `?` as in a shell.
2. It matches the file name without its extension, or the title, ignoring case.
3. **Nothing matched is an error** (exit 2) that names the patterns, so a typing mistake cannot pass in CI.
4. The summary says how many were left out: "3 of 12 scenarios selected by --name".
5. `run.scenarios` in `clrsig.yaml` still says where to look; `--name` narrows it.

**App:** no change. The Scenarios panel already filters by name.

## Phasing and acceptance criteria

Phase 1: `--name`. Phase 2, only if asked for: tags. Accepted when a pattern selects by file or title, and a pattern matching nothing fails the run.

## Testing

CLI tests for match by file, by title, several patterns, no match, and use with `--fail-fast`.

## Documentation impact

CLI guide, user guide, `clispec` catalog, change log, engineering changelog.

## Risks

A filtered CI run may look like a full one. The summary line in point 4 is the guard.

## Open decisions

1. Names only now? **Recommendation: yes.**

## Decision log

- 2026-12-28: proposed for the next release (owner chose the item); design not yet agreed.
- 2026-12-28: agreed as recommended (owner).
