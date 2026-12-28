# New workspace by name and location, and a workspace description

Status: **Done** (not released)

## 1. Summary

Creating a workspace means picking a folder in a system dialog; the folder has to be made there first, and its name becomes the workspace name without the user being asked. Make it work like a new project in IntelliJ: ask for a **name** and a **location**, and create the folder. Add an optional **description** of a workspace, shown only.

Asked by the owner, 2026-12-28.

## 2. Goals / non-goals

Goals: one form for an empty workspace and for one from a spec (file or web address); name = workspace name = folder name; see the resulting path before creating; an optional description, set at creation and editable later.

Not goals: renaming or moving a workspace; templates; any change to `clrsig init`; the description affecting any run or report.

## 3. Requirement review

- Consistent with `CLAUDE.md`: the folder work goes in the core, the app only shows the form. No new dependency.
- **Format change:** a `description` key in the project file (`clrsig.yaml`), so `format-spec.md` changes.
- **Compatibility:** releases up to 0.32.0 refuse a project file with a key they do not know. A workspace given a description cannot be used by an older `clrsig` (for example a CI step pinned to 0.32.0). Without a description nothing changes, and no file is written for it. See decision 1.
- No name is stored: the folder name stays the only name, so the two cannot disagree.

## 4. Design

**New Workspace** (menu, landing page, side bar) opens a form instead of the folder dialog:

| Field | Behaviour |
|---|---|
| Name | required; also the folder name. Refused: path separators, characters or names a file system does not allow, a leading or trailing dot or space |
| Location | the parent folder, with **Choose…**; starts with the one used last, else the home folder |
| Description | optional, one or two lines |
| (line below) | "Will be created: `<location>/<name>`" |

An empty workspace gets the same starter files as today.

**Start from a Spec** keeps its spec fields and replaces "Folder for the workspace" with the same three fields. The name is suggested from the spec's title and stays editable.

**An existing folder:** New Workspace refuses one that is not empty and points to **Open Workspace**. Start from a Spec keeps today's behaviour (files already there are kept, and listed in the preview).

**Description** is shown and edited on the Workspace page, and shown under the name in the recent list on the first screen. It is plain text, never read as anything else.

**Architecture:** name checking and joining the path in the core (beside `scaffold`); writing the key in `projectconfig` next to `SetSpec`, changing only that line; the app's bindings call both.

## 5. Phasing and acceptance criteria

One phase.

- New Workspace with a name and location creates that folder and opens it.
- Start from a Spec does the same from a file and from a web address.
- A refused name says why, and nothing is created.
- A description survives closing and reopening, and `clrsig` of the same release reads the file.
- A project file with comments keeps them when the description is edited.

## 6. Testing

Go: name rules, folder creation, writing and removing the key (YAML and JSON). Vitest: the form. Playwright: both creation paths and editing the description.

## 7. Documentation impact

User guide, `format-spec.md`, screenshots of the two dialogs and the Workspace page, engineering changelog.

## 8. Risks

- Older `clrsig` versions refuse a file with a description (section 3).
- The course chapters and Learn videos show the old folder dialog.

## 9. Open decisions

1. **Key name.** `description` (clear; older releases refuse the file) or `x-description` (older releases accept it; looks like a private extension). Recommendation: `description`, with the upgrade stated in the release note. Nobody depends on the app yet.
2. **A folder that is not empty, in New Workspace.** Refuse (recommended) or allow and keep the files.
3. **Where the description shows.** Workspace page and recent list (recommended), or the Workspace page only.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-28 | Proposed | Claude |
| 2026-12-28 | Accepted; all three recommendations (`description`, refuse a folder that is not empty, show on the Workspace page and the recent list) | Owner |
