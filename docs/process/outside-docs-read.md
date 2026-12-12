# Outside read of the documents (1.0 criterion 8)

Can a person who did not build Clear Signal get from the README to a working check using **only the documents**? About 90 minutes with one reader, who works alone. This is the "docs pass by someone who has not built it" of `docs/process/path-to-1.0.md` criterion 8. It tests the documents, not the reader and not the app's interface (that is `docs/process/new-user-test.md`).

**We know it worked if the reader finishes tasks 1 to 4 without asking us anything, and every place where they stopped is written down.** One reader finds problems; it does not prove the documents are complete. Two readers on different systems are better than one.

**Who:** someone who works with APIs (calls them, tests them or writes them), has a laptop of their own, and has **not** read these documents, seen the app, or been told what it does. Not someone who has watched you work on it.

## Prepare (before the reader starts)

- [ ] Use the **newest stable release** (v0.28.9 or later), not `main`. The reader installs it the way the README says.
- [ ] Ask the reader which system they use (macOS, Windows or Ubuntu/Debian) and give them a task 1 route for that system only.
- [ ] Give them: the link to the repository (`github.com/fuvito/api-workbench`) and this one sentence: *"Use only what you find in the documents. If you get stuck, write down where and what you tried; do not ask me, and do not search the web or ask an AI assistant. Stop a task after 15 minutes and say so."* Nothing else: not what the product is for, not where to look.
- [ ] Give them the **form** at the end of this page (as a copy of this file or a shared document) and ask them to fill it in as they go, not afterwards.
- [ ] Try all four tasks yourself first, on a clean account, so you know the answers and the time they take. Fix what is broken before the reader starts; this test is for what you cannot see any more.

## Rules for you

- Do not help, hint, or answer questions during the tasks. If they message you, answer: *"Write it down and try the next thing."* The one exception is a task that cannot be done because of a bug (a download that does not exist, a command that crashes); write that down as a bug, not as a documents problem, and give them the way past it.
- Do not defend the documents, in writing or when you talk afterwards. Thank the reader, and read the form only after they send it.
- Ask before using their name in the project's notes; the default is not to.

## Tasks

The reader writes the time they start and stop each task. Each task has a *done when*; they tell you when they think they are done, and you check it.

### 1. Install and start (15 minutes)

> "Install Clear Signal on your computer, using the documents, and open it."

*Done when:* the desktop app shows its first page, and in a terminal `clrsig --version` prints a version. (If the reader chooses to install only the command-line program, that counts: `clrsig --version` is the evidence.)

What we want to learn: did the README's *Install* section and the table of downloads make the right choice obvious? Was the signed-download note (SmartScreen or Gatekeeper) understood and not frightening? Did the `clrsig` name and the app name confuse them?

### 2. A first check (20 minutes)

> "Using the documents, run a check against the example API that comes with the project, and tell me what it found."

*Done when:* the reader has run a check (a scenario or a conformance run) against the example server and can say, in their own words, one thing that passed and one thing that failed or was reported.

What we want to learn: does "Try it in under two minutes" (README) and `docs/guides/cli/getting-started.md` work as written, with no missing step, on their system? Were the terms (**Contract Validation**, **Spec Conformance**, spec, scenario) explained where they first appear?

### 3. Check your own API (25 minutes)

> "Pick any API you can call from your computer (a public one is fine). Using the documents, check that it still behaves the way you expect, and keep that check in a file you could give to a colleague."

*Done when:* a scenario or request file exists in a folder of the reader's choice and runs, and they say what the check protects and what it does not.

What we want to learn: can they find the right guide (`task-check-an-api.md`, `task-test-a-workflow.md`, the user guide) from the README alone? Do they understand how far a check reaches without a spec (CLAUDE.md: say honestly what is and is not covered)? Where did they have to guess?

### 4. Run it in CI (20 minutes)

> "Using the documents, write the few lines that would run this check automatically on every pull request in a GitHub repository. You do not have to run it."

*Done when:* the reader has a workflow file (or the command for their CI system) that matches what `docs/guides/ci-integration.md` says to do, and can say what makes the build fail (the exit code, a failed check) and where the result is shown.

What we want to learn: is the Action version, the `uses:` line and the input names right and findable? Did they understand the exit codes and the JSON or text reports?

## After the tasks

Ask in this order, in writing, and do not reply until they have sent all of it:

1. In a sentence: what does Clear Signal do? And for whom?
2. Which document helped most, and which one helped least or got in the way?
3. What did you expect to find in the documents and did not?
4. Which words were used without being explained?
5. Was anything in the documents wrong, out of date, or different from what the software did?
6. Would you use it on a real project? What would stop you?

## What to do with the answers

- A **bug** (a command that fails as written, a missing file, a wrong version, a dead link): fix it, and add a test if one is missing (`packages/core/doccheck` already checks links, versions, commands and the catalog).
- A **missing step or a missing sentence:** fix the document; do not explain it to the reader.
- A **missing document** (something the reader looked for and no page exists): add it to the backlog with the reader's exact words.
- Record the result in `docs/process/engineering-changelog.md` (date, system, tasks done, places stopped, what changed) and tick the "docs pass by someone who has not built it" part of criterion 8. Keep the filled-in form in the private project notes, not in this repository.
- Do the same, with a different reader on a different system, after larger documentation changes and before 1.0.

## Form (the reader fills this in)

**System:** macOS / Windows / Ubuntu or Debian (circle one), version: ______
**Experience with APIs and testing (one line):** ______

| Task | Start time | Stop time | Done? (yes / partly / no) | Where I got stuck, and which page I was reading | What I tried | What I expected to see |
|---|---|---|---|---|---|---|
| 1. Install and start | | | | | | |
| 2. A first check | | | | | | |
| 3. Check my own API | | | | | | |
| 4. Run it in CI | | | | | | |

**Questions after the tasks** (answers in your own words):

1. What does Clear Signal do, and for whom?
2. Which document helped most, and which helped least?
3. What did you expect to find and did not?
4. Which words were not explained?
5. Was anything wrong or different from what the software did?
6. Would you use it on a real project? What would stop you?
