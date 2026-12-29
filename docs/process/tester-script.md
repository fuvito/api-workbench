# Tester script: open, check, fix (B-244)

One page, about 20 minutes, one person who works with APIs and has not seen Clear Signal. For a longer test of the first screen, see [new-user-test.md](new-user-test.md); do not run both with the same person.

## Before they arrive

- Install the latest release, on a computer or account that never ran the app if you can.
- Run the three tasks once yourself. Have a text editor ready.

## Read to them

"We are testing the app, not you. If something is unclear, that is the app's fault. Please say what you are thinking as you go. You can stop at any time."

## Your rules

Do not explain or point. If asked, say "What would you try?" After 2 minutes stuck, give one hint and write it down. After 2 more, move on (for task 2 or 3, set up the starting point yourself).

## Tasks

Read each aloud. Avoid other words from the app.

**1. Open.** Start on the app's first screen. Choose **Help → Dev Servers → Start Conformance Server** yourself, then hand over.
> "A project for an API is now open. The API comes with a file that describes how it should behave. Find out whether it really behaves that way."

Done when they have run a check against the file.

**2. Understand.**
> "Pick one problem. Tell me what is wrong, and show me where the description says otherwise."

Done when they explain it in their own words and have seen the line in the file.

**3. Fix.**
> "Decide that the API is right and the description is wrong. Correct it, and show me that the problem is gone."

The file is `specs/conformance-openapi.yaml` in the opened project's folder. Done when a new run no longer shows that problem. If they cannot find the file, that is a finding; open it for them after the hint.

## Ask afterwards

1. What would you use this app for?
2. Where did you have to stop and think?
3. What did you expect to happen that did not?

## Notes

Copy to `docs/reports/usability-test-YYYY-MM-DD.md`. The repository is public: no names or employers.

**Date:** ____  **Version:** ____  **Role, in general words:** ____  **Fresh account:** yes / no

| Task | First thing clicked | Where they stopped or went wrong (their words) | Hint | Alone / with help / not done |
|---|---|---|---|---|
| 1. Open | | | | |
| 2. Understand | | | | |
| 3. Fix | | | | |

**Answers to 1 to 3:**

**Top three problems** (what happened, where, why we think so; mark a guess as a guess):

## For you only

A run with the defaults should show 2 operations passing and 6 failing. Afterwards, add each confirmed problem to the [backlog](../planning/backlog.md). One person shows problems; it does not prove the app is easy to use.
