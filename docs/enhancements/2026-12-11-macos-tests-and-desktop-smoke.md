# Core and CLI tests on macOS, and a smoke test of the installed desktop app (1.0 criterion 9)

**Status:** Done (2026-12-12): proved by the pre-release v0.28.9-rc.2 (the macOS tests ran inside the release and it waited for them; the installed desktop app printed `self-check ok <tag>` on macOS, Windows and two Ubuntu versions). Backlog: B-037, `docs/process/path-to-1.0.md` criterion 9.

## 1. Summary

CI runs the Go tests on Linux, and since 2026-12-09 the core and CLI tests on Windows too. Two things are still unproven on the platforms users have:

1. **The core and CLI tests have never run on macOS.** The released `clrsig` for macOS (and the macOS desktop app, which embeds the same core) is built there but tested only on Linux and on the owner's Mac.
2. **Nobody tests the installed desktop app.** The browser tests run the frontend against a mock bridge on Linux. Whether the signed, installed app on Windows, macOS and Linux starts, opens its window and reaches its Go core is checked only by hand.

Both are cheap to do badly and expensive to do loudly: macOS runners are scarce (a job once waited 15 minutes and was cancelled, turning green changes red, see the changelog of 2026-12-02), so a macOS job must not run on every push.

## 2. Goals / non-goals

- **Goals:** (1) the core and CLI Go tests run on macOS before every release and can be started by hand; (2) after a release, the downloaded desktop app is started on each of the three systems and proves that it is alive; (3) a failure says which system and which step.
- **Non-goals:** macOS tests on every push or pull request; a full UI test of the installed app (the browser tests cover the screens); testing the Homebrew or Scoop install (the post-release smoke already does); Linux desktop beyond what the `.deb` smoke covers.

## 3. Requirement review

- **Consistent with** `CLAUDE.md`: workflows and one small, optional program mode. No new dependency. No change to a project file format.
- **Rule 5 (no unauthenticated local HTTP control server):** the smoke test must not add one. The design below uses a start-up self-check that prints and exits, not a server.
- **Size:** part A is small (one workflow, one release dependency). Part B is medium: a start-up mode in the app, three jobs, a first run per system.
- **Release impact:** part B adds a flag to the desktop app, so it ships in the next release; part A needs no release.
- **Not unnecessary:** the Windows job already found nothing wrong, but the same was assumed of Linux and Windows before the snapshot tests found CRLF and timing differences that only a second platform showed. macOS is the platform with the oldest shell, a case-insensitive file system by default and different temp paths.

## 4. Design

### A. macOS core and CLI tests

- A workflow `macos-tests.yml` (`workflow_dispatch` and `workflow_call`) runs `go test -count=1 ./...` in `packages/core` and `apps/cli` on `macos-latest`, the same two steps as the Windows job in `ci.yml`.
- **Not in `ci.yml`.** It is called by `release.yml` as a dependency of `publish`, next to the macOS desktop build that already needs a macOS runner, and run by hand on the release commit from the checklist in `release-process.md` before tagging. A queue wait then delays a release, which is acceptable; it never turns a normal push red.
- It runs the same snapshot tests, so a platform difference in a command, a flag or a report shape is caught before 1.x.

### B. Smoke test of the installed desktop app

- **Start-up self-check.** `clear-signal --self-check` (a flag of the desktop program, not of `clrsig`; hidden from the CLI surface snapshot because it is a different binary) starts the Go core with a temporary workspace folder, runs one request against a local test listener it opens itself on `127.0.0.1` with a random port for the length of the check, prints `self-check ok <version>` and exits 0, or prints the failing step and exits 1. It opens no window and keeps nothing listening after it exits. It is not reachable from outside the process that started it.
- **Smoke jobs.** In `smoke.yml` (already run after the release and by hand), a job per system downloads the published installer or archive, installs it the way the README says (`.deb` with `apt`, the macOS download opened from its disk image, the Windows installer run silently), runs `--self-check`, and compares the printed version with the tag. For macOS it also checks that Gatekeeper accepts the app (`spctl --assess`), for Windows that the signature is valid (`Get-AuthenticodeSignature`), which are the two things signing promised.
- **What it does not prove:** that the window draws. A headless runner cannot show that; the browser tests and the owner's manual check keep that.

## 5. Phasing and acceptance criteria

1. **macOS tests.** `macos-tests.yml` runs green by hand on `main`; `release.yml` lists it in `publish`'s `needs`; the checklist line exists. Done when a release run includes it.
2. **Self-check.** `--self-check` exists with a Go test (real local listener, no mocks); it passes on the three systems in the existing CI builds.
3. **Smoke jobs.** One job per system in `smoke.yml`, each green for a published release and red when the downloaded version is wrong (checked once by pointing a job at an older tag).

Each phase ships on its own; phase 2 and 3 need a release to be useful.

## 6. Testing

Part A is itself a test job; its first run is the check. For part B, the Go test of `--self-check`, and the smoke jobs run once for the newest release and once against a deliberately wrong version.

## 7. Documentation impact

`docs/process/release-process.md` (the macOS step, the self-check), `docs/process/path-to-1.0.md` criterion 9, the engineering changelog. The user guide does not mention `--self-check` unless the owner wants it listed as a support tool.

## 8. Risks

- **A scarce macOS runner delays a release.** Mitigation: it runs only at release time, next to a job that already waits for a macOS runner; it can be re-run.
- **The self-check drifts from what the app does at start-up.** Mitigation: it calls the same start-up function the window uses; the Go test starts that function.
- **Installing on a hosted runner differs from a user's machine** (a disk image mounted without a user, a `.deb` on a fresh image). Mitigation: it is a smoke test, not a promise; the owner's manual check stays on the checklist.
- **A flag on the desktop program is a surface.** Mitigation: documented as a support tool, not a promised interface.

## 9. Open decisions

1. **Should the macOS tests block a release (`publish` needs them)?** Recommendation: yes. A release is rare and already depends on a macOS runner.
2. **Is a `--self-check` flag on the desktop app acceptable?** Recommendation: yes; it is the smallest way to prove that the installed program reaches its core without a window and without a server. The alternative, driving the real window with an accessibility API on three systems, is far larger and fragile.
3. **Start with part A only?** Recommendation: yes. It needs no release and removes the larger doubt (the core and CLI on macOS). Part B follows once the owner accepts the flag.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-11 | Proposed | Claude, for the owner |
| 2026-12-11 | Accepted: the macOS tests block a release; a `--self-check` flag on the desktop app is acceptable; build part A first | Owner |
| 2026-12-11 | Part B built: `clear-signal --self-check [file]` (the interface is inside the program, the HTTP engine sends and reads a request on a local listener, the history database can be created; nothing from the user's folders), the version in every desktop build, smoke jobs for macOS and Windows and the self-check in the Linux `.deb` smoke, and the same check in CI on Linux. Differences from the text: it uses the engine and the history store directly, not the start-up function of the window (that function needs the window's context, and the history store of a real run would record a request in the user's history); a result file argument exists because a Windows program built without a console has no stdout a script can always read | Claude |
| 2026-12-11 | Part A built: `macos-tests.yml`, `release.yml` job `macos-tests` that `publish` needs, `TestTheReleaseWaitsForTheMacOSTests`, a checklist line | Claude |
