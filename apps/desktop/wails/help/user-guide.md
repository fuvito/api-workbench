# Clear Signal User Guide

**Version:** 0.33.0

---

## Table of Contents

1. [Opening or creating a workspace](#1-opening-or-creating-a-workspace)
2. [Working with requests](#2-working-with-requests)
3. [Understanding dirty state and saving](#3-understanding-dirty-state-and-saving)
4. [Organising requests into folders](#4-organising-requests-into-folders)
5. [Environments and variables](#5-environments-and-variables)
6. [Sending requests and reading responses](#6-sending-requests-and-reading-responses)
7. [Importing an OpenAPI specification](#7-importing-an-openapi-specification)
8. [Scenarios and Contract Validation](#8-scenarios-and-contract-validation)
9. [Coverage — coverage tracking](#9-coverage--coverage-tracking)
10. [CLI usage](#10-cli-usage)
11. [CI/CD integration](#11-cicd-integration)
12. [Settings](#12-settings)
13. [File format reference](#13-file-format-reference)
14. [Creating files with AI assistance](#14-creating-files-with-ai-assistance)
15. [Keyboard shortcuts](#15-keyboard-shortcuts)
16. [Troubleshooting](#16-troubleshooting)

---

## 1. Opening or creating a workspace

A **workspace** is an ordinary folder on your filesystem. Clear Signal reads and writes files inside it; nothing is stored in a cloud account or a hidden database.

**To open an existing workspace:** use **File → Open Workspace** in the menu bar, or choose **Switch workspace folder** in the **…** menu at the top of the Requests panel. That menu also holds New folder, Paste here and Refresh; **New request** and **Import** stay beside it. The Scenarios panel is the same: **Run all** and **New scenario** stay visible, and New scenario from template, New folder and Refresh are in its **…** menu.

**To create a new workspace:** use **File → New Workspace**. Give it a **Name** (also the name of its folder) and a **Location** (the folder it is created in); the form shows the folder that will be made. A **Description** is optional. Clear Signal creates a starter structure with a sample environment and a sample request so you can see the layout immediately. A folder that is already there and not empty is refused: use **Open Workspace** for it. **Start from a Spec** asks for the same three things; there, files already in the folder are kept.

The description is for people only. It shows on the **Workspace** page, where it can be changed, and under the name in the recent list. It is written as `description` in `clrsig.yaml`; `clrsig` 0.32.0 and earlier refuse a project file with this key.

When a workspace is opened, the first request file found in the tree is loaded automatically into the editor — no need to click a file manually to get started.

**Switching workspaces:** opening or switching to a workspace (via the File menu, the Open Workspace button, or a recent workspace entry) closes the current workspace and all its tabs first. If any tabs have unsaved changes, a confirmation dialog appears before the switch.

The app always starts on the landing page; recent workspaces are listed there. The environment you choose is remembered **per workspace** and restored when you open that workspace again (the temporary Demo and Conformance workspaces are never remembered).

**Recent workspaces:** The landing page (shown when no workspace is open) lists your recently used workspaces. If you have opened a workspace before, a **Resume** button appears at the top — it reopens the most recent workspace in one click. The File menu → Recent Workspaces submenu lists up to ten recent paths from anywhere in the app.

### Tips

The first time a workspace opens after the app starts (not on the landing page, and not over the very first workspace you open), a **Tips** window shows short highlights: what Contract Validation and Spec Conformance are, and things the app and `clrsig` can do, each with a command to copy or a picture of the app (with sample data) where one helps. The first time, the two purposes come first; after that the order is random. Move with **Previous** and **Next** or the arrow keys, and close it with **Close** or Escape.

Tick **Don't show tips when the app starts** to stop it. **Help → Tips…** opens the tips at any time, with or without a workspace; clear the box there to see them at start again.

### The Workspace page

Opening a workspace (File → Open or New Workspace, a recent entry, or Help → Dev Servers) opens the **Workspace** page as the leftmost tab, followed by the workspace's first request (if it has one), and leaves the Workspace page active. It is the first item in the Activity Rail, so you can come back to it at any time; the tabs you already had open stay open behind it. It is a page of its own: like Conformance, Spec Report and Agent Interoperability it has no sidebar, because the page already shows everything a sidebar would (the counts of requests, scenarios and specs sit under the workspace name).

![The Workspace page: what needs attention, the specs in use and the active environment](../../../../docs/images/17-workspace-page.png)

**The Activity Rail** is the bar on the far left. From the top it holds **Workspace**, set apart as the home page, then **Requests**, **Scenarios**, **Conformance** and **Coverage**, then **Spec Report**, then **Agent Interoperability**, and at the bottom **More** (⋯), Settings and Help. The two purposes are named above their pages: **Contract Validation** over Scenarios, **Spec Conformance** over Conformance and Coverage, and **Spec Review** over Spec Report, which only reads a spec document and sends nothing to the API (on a collapsed bar, in the tooltip). **Agent Interoperability** is an area of its own, set apart by a line. **More** is a small menu with the pages that are not on the bar: by default the **CLI Command Builder**. When one of its pages is open, the More entry is lit. You choose what is on the bar in Settings (Left bar): everything but Workspace can be on the bar or in More. It shows names beside the icons; **Collapse** leaves only the icons, and the app remembers your choice.

**Every rail icon opens its page.** Requests, Scenarios, Coverage, the CLI Command Builder and Agent Interoperability also have a sidebar on the left, to pick a file, a spec, a command or a check; Workspace, Conformance and Spec Report have none, because the page itself asks for what it needs. Clicking an icon brings back the tab you last had open under it (the last request, the last scenario or Run Results tab, and so on); with nothing open under it yet, its page opens (for Scenarios: New scenario, Browse templates and Run All Scenarios). Clicking the lit icon again collapses the sidebar. Clicking a tab lights its icon and points the sidebar at that icon; it never opens or closes the sidebar, so a collapse you chose is kept. The last tab of each icon is remembered for the session only. **The CLI Builder sidebar** lists the commands (`clrsig run`, `conform`, `grpc`, `validate`, `diff`, `impact`, `coverage list`, `coverage quality`, `coverage reset`, `bundle validate`, `bundle run`, `bundle import`, `bundle export`, `generate`, `request`, `init`, `init github-actions`, `config show`, `import`) under their headings, with their one-line goals; clicking one selects it on the page, and the selected command is marked. It only picks the command: every option stays on the page.

**What do you want to do?** is at the top of the page. Every button here only opens something: nothing is run, sent or imported until you do it on the page or panel that opens.

| Card or line | Button | What it opens |
|---|---|---|
| **Contract Validation**: check that what worked still works. No spec needed. | **Open Scenarios** | The Scenarios sidebar and page, or the last scenario tab |
| The same card, in a workspace with no scenarios | **Create your first scenario** | The Scenarios sidebar, with the name box for a new scenario |
| | **Browse templates** | The scenario template gallery |
| **Spec Conformance**: check that an API behaves as its OpenAPI spec says. | **Open Conformance** | The Conformance page; press Run there |
| Or try a single endpoint | **Send a request** | The Requests sidebar and a new, unsaved request |
| In a workspace with no requests and no scenarios: have an OpenAPI spec or a collection? | **Import it as requests** | The import choices: OpenAPI spec, Postman collection, Insomnia export |

A Contract Validation run checks what your scenarios assert. Consumer needs that no test covers are not protected.

Below it, the page shows, at a glance:

- **A reminder line** at the top: which environment is active and where that choice came from (*remembered for this workspace*, *chosen this session*, *temporary workspace, not remembered* or *none chosen*), and how many things need attention. Dismiss it with the cross.
- **Needs attention:** things that would make a run fail or mislead. Each says what is wrong, where, why it matters and how to fix it, with a button that goes there. The items are: no environment selected although scenarios use placeholders only an environment can supply; a placeholder that a scenario uses but the selected environment does not define (and nothing in the scenario defines either); an environment value that refers to a process variable (`${NAME}`) that is not set; a scenario that cannot be parsed or fails validation; a `requestRef` whose request file is missing; a `specFile` that does not exist (or lies outside the workspace, shown as information); and a spec whose last recorded run had failing operations. The page informs; it never blocks a run.
- **Specs:** the workspace's [main spec](#the-main-spec-of-a-workspace) first, then the other specs that scenarios name, whether each file is found, missing, outside the workspace or a URL (URLs are never fetched here), and the Coverage totals recorded for it.
- **Last results:** the latest scenario run, then one line for each environment with how many scenarios it has and how many failed there (see [which run counts](#which-run-counts)). This comes from the run log kept on disk, so it survives a restart.
- **Environment:** the active one, how many of its values are set, and the names of those that are not. The pencil opens all of them. A secret value is never shown.

Only what is sent counts as a use of a placeholder (URL, headers, query, body, auth and assertions, including the request files a step points at); notes, labels and descriptions do not. The page reads the workspace when it opens, whenever you come back to its tab, after a scenario run, when you change the environment, and when you press **Refresh**. It only reads; it never changes a file.

When you close or switch workspaces and have unsaved tabs, the confirmation also tells you what will be remembered (for example *The environment "Staging" will be remembered for this workspace.*).

### Dev Servers

**Help → Dev Servers** starts a sample API on your computer and opens a temporary workspace for it.

**Demo Server** is a well-behaved sample API; its temporary workspace includes its spec as `specs/openapi.yaml` (which its scenarios use too, so scenario runs and conformance runs share one Coverage card) and an environment that supplies every value the spec needs, so **Conformance** can choose that spec and run (reads only, all of which pass).

**Conformance Server** is a deliberately imperfect one for trying Spec Conformance: its spec (**Help → Dev Servers → Conformance Server API Spec**) is correct, but six operations break it, one for each kind of problem the check finds: `GET /products/{id}` returns `price` as a string, `GET /categories` omits the required `name`, `GET /orders` returns `id` as a string, `GET /widgets` is served as `text/plain` although the spec says JSON, `GET /inventory` never sends the required `X-Total-Count` header, and `GET /status` answers `503`, which the spec does not declare. Download `/openapi.yaml` and `/environment.yaml` from the server's address (shown in the status bar) and run `clrsig conform openapi.yaml --env environment.yaml --base-url http://localhost:PORT`: exactly those six fail. The environment sets `id` and `name`, which the generated requests use as placeholders. For the desktop, choose **Help → Dev Servers → Start Conformance Server**: like the Demo Server, it starts the server and opens a temporary workspace with the spec and a `local` environment, with a sample scenario and requests, so **Conformance** and the Scenarios panel work at once (stopping the server removes that workspace and reopens your previous one; stop the Demo Server first, since only one temporary workspace can be open). While one of the three servers runs, stop it from **Stop** near the bottom of the left bar, from the status bar, or from **Help → Dev Servers**. The server's temporary workspace takes the place of yours, which opens again, with its tabs, when you stop. The workspace that is open is named in the status bar and at the top: under **Workspace** on the expanded left bar, otherwise in the menu bar; a temporary one is in amber.

Both temporary workspaces hold a `clrsig.yaml` (spec, environment, the server's port, read-only), so in that folder `clrsig conform` and `clrsig run` need no arguments; the Demo Server's `run` covers its full-coverage scenarios, which pass. If a server's usual port is taken, **Settings → Dev servers** lets you set a fixed port for each (0 picks a free one automatically); a fixed port that is already in use stops the server and says so.

To see the app wait, open **6-misc** in the Demo Server’s workspace: **Slow Request** is answered after 2 seconds, and **Timeout Request** gives up after 3 seconds of a 5 second wait, so it fails on purpose.

**Contract Validation Server:** a shop API with **no spec**, for trying Contract Validation. Its temporary workspace has scenarios for an API you **use** and one you **serve**, and two environments: `before`, selected when it opens, where everything passes, and `after`, a later release. Switch the environment and run again: a renamed field, a number sent as text, a changed status value and status code, a renamed token (the step that needs it is not sent) and a changed error body are caught. A new field is harmless and passes. A changed currency also passes, because nothing asserts it: add the assertion the last scenario describes to catch it. Reports say **Spec: none used**. Only one dev server workspace can be open at a time.

---

## 2. Working with requests

### Creating a new request

![The Requests page: the file list on the left, the request editor in the middle and the response panel on the right](../../../../docs/images/01-app-shell.png)

Click the `+` icon in the top toolbar (or press **Ctrl+N**). The editor clears and the header shows **New Request**.

### Naming a request

Click the **New Request** label (or any existing request name) in the request toolbar above the URL bar. It becomes an editable field. Type the name you want and press **Enter** or click away to confirm.

The name you type becomes the filename when you save:

| Name you type | File written |
|---|---|
| `List Users` | `list-users.yaml` |
| `POST /auth/login` | `post-auth-login.yaml` |
| `Health Check` | `health-check.yaml` |

Names are slugified: lowercased, spaces and underscores replaced with hyphens, special characters removed.

### Saving a request

**Ctrl+S**, or the **Save** button in the request editor toolbar.

- **New request (no file yet):** saved to `{workspace}/requests/{slug}.yaml`. A workspace must be open.
- **Existing request, same name:** the file is overwritten in place.
- **Existing request, name changed:** the new slug file is written, then the old file is deleted — effectively a rename.
- **Name conflict:** if a file with the same slug already exists in the folder, saving is blocked and an error message appears next to the name. Rename the request to something unique and save again.

### Loading a request from the workspace

Click any file in the **Workspace** sidebar tab. If the current request has unsaved changes, a confirmation dialog appears.

### Opening a request file from anywhere

The folder icon in the request toolbar opens a system file picker. The selected file is loaded into the editor and the workspace sidebar highlights it if it is inside the current workspace.

**Tab context menu:** right-click any tab to get additional actions: **Close**, **Close Others**, **Close to the Right**, **Close All Tabs**, **Copy Path** (copies the file path to the clipboard), and **Reveal in Explorer** (opens the file's containing folder in the system file manager).

---

## 3. Understanding dirty state and saving

### The amber dot

Whenever the editor contains changes that have not been saved to disk, a small **amber dot** appears:

- In the tab strip, next to the tab title.
- On the file row in the workspace sidebar.

The dot disappears as soon as you save (Ctrl+S) or discard.

### Navigating away with unsaved changes

If you try to open a different file, create a new request, or close a tab while the amber dot is showing, a confirmation dialog appears with three options:

| Choice | What happens |
|---|---|
| **Save & Continue** | Saves the current request using the existing name/path, then proceeds. If the save fails (e.g. a name conflict), the dialog stays open so you can fix the error. |
| **Discard** | Abandons unsaved changes and proceeds immediately. |
| **Cancel** | Closes the dialog and returns you to the current request. |

### Tabs

Clear Signal supports multiple request tabs. Each tab maintains independent state (URL, method, body, headers, response). Click the `+` icon in the tab bar or press **Ctrl+N** to open a new tab. The close button appears on hover.

When more tabs are open than fit in the tab bar, gradient fade indicators appear at the left and right edges. The active tab scrolls into view automatically whenever you switch tabs.

**Quick open / command palette (Ctrl+P):** press **Ctrl+P** to open the command palette. It lists every request file, scenario, and environment in the current workspace, plus two commands (New Request, New Scenario). Type any part of a name to filter; use the arrow keys to navigate; press **Enter** or click to open. Selecting an environment switches it immediately. Press **Escape** to dismiss.

Type **`>`** at the start of the query to enter command mode — only commands and environments are shown, so you can switch environments or trigger actions without leaving the keyboard. The footer hint at the bottom of the palette reminds you of the `>` shortcut.

---

## 4. Organising requests into folders

Folders in the workspace sidebar are real subdirectories inside `{workspace}/requests/`. To create a folder, right-click anywhere in the workspace panel and choose **New Folder**, or create a subdirectory in your file manager.

Any `.yaml`/`.json` files inside a subfolder appear as requests under that folder in the sidebar.

When you save a request that was loaded from a subfolder, it is saved back to the same directory. The folder structure is preserved.

Requests imported from an OpenAPI spec are automatically placed in a subdirectory named after the spec title:

```
requests/
└── My API v1/
    ├── list-users.yaml
    ├── create-user.yaml
    └── get-user.yaml
```

---

## 5. Environments and variables

An **environment** is a named set of key/value variables stored in `{workspace}/environments/{name}.yaml`.

### Selecting an environment

The environment selector (the globe) sits beside the button that sends: under **Send** on a request, beside **Run** on a scenario and on the Scenarios page, and in the Environment card of the Workspace page. It appears whenever a workspace has at least one environment file; without one, **Add environment** is there instead. Conformance has its own environment list beside its Run button. Switching environments takes effect on the next request you send.

### Creating or editing an environment

Click the pencil icon next to the environment selector. The environment editor opens as an overlay. Add, edit, or delete variables and click **Save**. The updated environment is selected automatically.

### Using variables in requests

Reference a variable anywhere in the URL, headers, query parameters, request body, or authentication fields using `{{variableName}}`:

```
GET {{baseUrl}}/users/{{userId}}
Authorization: Bearer {{authToken}}
```

**Autocomplete:** typing `{{` in the URL bar or in any value field triggers a dropdown that lists all variables defined in the active environment. Use the arrow keys to navigate the list and press **Enter** or click an item to insert it. The dropdown closes automatically if no environment is active or no variables are defined.

Unresolved references are left as-is and appear literally in the outbound request, making missing configuration easy to spot.

**Missing variable hint:** when a `{{variable}}` in the URL bar cannot be resolved against the active environment, an amber **⚠ varName** badge appears below the URL. Click the badge to open the environment editor with that variable name pre-filled as a new row — just enter the value and save.

### Secret variables

Variables marked `secret: true` in an environment file are redacted in the response history and CLI reports. For CI/CD, reference OS environment variables in secret fields:

```yaml
- name: apiToken
  value: "${API_TOKEN}"
  secret: true
```

The application substitutes `${VAR}` references from the process environment **when a run starts**, never when an environment file is read or saved, so the real value is never written back to disk. Write `$${VAR}` for the literal text `${VAR}`. If a referenced variable is not set on the machine, the text is left as written and `clrsig run`, `conform`, `request` and `bundle run` print one warning naming it (it is a warning, not an error, so an unused variable cannot fail a run). **A request that uses such a value is not sent**, also through a variable built from it: the step or operation fails and names the process variable. This holds in the app, `run`, `bundle run`, `conform`, `request` and `mcp`; a negative probe that would carry it is skipped. A value given with `--var`, or extracted by a step, takes its place. `$${VAR}`, and `${VAR}` written directly in a request, are plain text and are sent. A variable that is set but empty counts as set. An assertion that uses such a value does not hold the request back. Up to 0.17.0 the request was sent with the text of the reference.

Secret values are also kept out of **reports**: wherever one would appear (an assertion's actual value, an error message), it is replaced by `***`, in every format. See [Secrets in reports](#secrets-in-reports).

---

## 6. Sending requests and reading responses

**A request with a value nothing defines is not sent.** If a `{{name}}` in the address, a parameter, a header, the body or the authentication has no value, the app says `not sent: no value for {{name}}` instead of sending the braces to the server; **Run folder** does the same for each request. Add the value to the environment, or choose an environment that has it. Releases up to 0.13.5 sent it as written.

1. Set the HTTP method (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS) using the dropdown.
2. Enter the URL. Pasting a URL containing a query string (e.g. `https://api.example.com/items?page=1&limit=20`) automatically extracts the parameters into the **Query Params** tab.
3. Fill in the **Query Params**, **Headers**, **Body**, and **Auth** tabs as needed.
4. Press **Send** (or **Enter** in the URL bar). While the request is in progress, the button changes to **Cancel** — click it to abort.

### The body against the spec

From 0.33.0. When the workspace has a main spec with the operation of this request, the **Body** tab shows by itself what the spec says: the fields and their types, which are required, what in your JSON does not fit, and a name the spec does not have. **View in spec** opens the operation. Variables are filled in first; with one that has no value the body is not checked. Nothing is changed or sent, **Send** is never stopped, and a body that fits can still be refused by the server. Fields are listed for the top level only. Without a main spec, or with a Swagger 2.0 one, the tab looks as before.

### Request tabs

| Tab | Purpose |
|---|---|
| **Query Params** | Query parameters appended to the URL. Toggle rows on/off with the checkbox. |
| **Headers** | Request headers (key/value pairs). |
| **Body** | Request body — JSON, raw text, form URL-encoded, or multipart. JSON has a **Format** button that pretty-prints in place. |
| **Auth** | Authentication — Bearer token, Basic credentials, or API Key (header or query param). |

### Timeout

The per-request timeout is in the **Options** button next to Send; it overrides the global default from Settings. Leave it empty to use the global default. When a timeout or **No redirects** is set, its value is written on the button itself (for example `Options 5000 ms · no redirects`), so a closed popover never hides it.

### Response panel

The right panel shows:

![The response panel after a request: status 200 OK, time, size and the timing breakdown above the JSON body](../../../../docs/images/04-response-viewer.png)

- **Status code** — colour-coded: green (2xx), blue (3xx), amber (4xx), red (5xx). A request with no response shows why in one of three ways: **Network Error** in red (the connection or the answer failed), **Not Sent** (nothing went to the network, for example a `{{name}}` with no value or an address that cannot be used), or **Cancelled** (you stopped it). The message below says what happened. Releases up to 0.15.0 called all three Network Error. For a server name that cannot be looked up, a refused connection, a TLS or certificate problem and a timeout, a short account above the message says what happened and what to check. After a timeout, the server may still have received the request and acted on it.
- **Duration and size** — total round-trip time and response body size.
- **Timing breakdown** — a stacked bar showing DNS lookup, TCP connect, TLS handshake, time-to-first-byte, and body transfer time. Hover each segment for the exact millisecond value.
- **Body** — JSON responses are syntax-highlighted and pretty-printed. Click the toggle to switch between pretty and raw view. The search icon (Ctrl+F) opens an in-panel find bar. The copy icon copies the body to the clipboard.
- **Diff view** — after sending the same request more than once, a diff icon (⇄) appears in the toolbar. Click it to compare the current and previous response bodies side by side.
- **New scenario from request** — the list icon in the toolbar opens a dialog. If you have no existing scenarios in the workspace, it creates a new scenario file with the current request as the first step. If scenarios already exist, the dialog shows two tabs: **New** (create a new scenario file) and **Add to existing** (pick a scenario from the list to append the current request as a new step). The scenario opens immediately in an editor tab either way.
- **Headers** — full response header table with a **Copy all** button that copies every header as `name: value` lines to the clipboard.

**Collapsing the response panel:** click the chevron icon on the left of the response's first line to collapse the response panel to a narrow strip, giving the request editor more room. Click the chevron again to restore it.

### Request history

Open the **Requests** panel and switch to its **History** view (next to the request list, the same way **Run Log** sits next to the scenario list) to see your last 100 requests, grouped by date — **Today**, **Yesterday**, and older dates. Each entry shows the method badge, status code, duration, and URL. 

- **Click an entry** to restore its method, URL, headers, body, and auth into the editor. A confirmation dialog appears first if the current tab has unsaved changes. Auth is restored only when its values were `{{variable}}` references at the time the request was sent — literal tokens are never written to the history database.
- **Re-run button (↺):** hover over any entry to reveal a re-run button on the right edge. Clicking it restores the request *and* immediately sends it, so you can replay a previous call in one click.
- **Clear history…** (in the panel's **…** menu) asks in a dialog before removing all entries of this workspace. Your saved requests and the scenario run log are not touched.

For a name that cannot be looked up, a refused connection, a TLS or certificate problem and a timeout, a plain explanation with what to check is shown above the unchanged error, on the request screen, in a scenario step, and in scenario reports. Its ID (`CS-NET-001` to `CS-NET-004`) is listed in **What We Check**.

Three more explanations use what the run or the response shows: a value that was missing because an earlier step did not extract it (`CS-HINT-001`), a `429` or `503` that says how long to wait (`CS-HINT-002`), and what a `401` shows about sign-in (`CS-HINT-003`). In a scenario they appear only on a step that failed, and not about a status the step asserts and got. The last two also appear for a single request. They state what was seen and what to check, not the cause.

Network errors (DNS failure, connection refused, TLS errors, timeout) are recorded in history with a **Network Error** status and 0ms duration, so failed requests appear alongside successful ones. A request that was not sent is not recorded.

---

## 7. Importing an OpenAPI specification

1. Open or create a workspace.
2. Click the **Import OpenAPI** button (upload icon) in the workspace panel header.
3. Select a `.yaml` or `.json` OpenAPI 3.0 or 3.1 file.
4. Clear Signal generates one request file per operation, placed in `requests/{spec-title}/`.

Path parameters become `{{paramName}}` placeholders. Operations with security requirements get an `Authorization: Bearer {{token}}` header hint.

POST/PUT/PATCH operations get a JSON body template built from the request schema (the same template `clrsig conform` sends):

- Only the **required** properties are included, plus optional ones that have an `example` or a `default`. Properties marked `readOnly` are left out (the server assigns them). A schema that marks nothing as required gives `{}`.
- A property with an `example`, a `default` or an `enum` uses that value as written (the first enum value).
- Any other property becomes a `{{placeholder}}` named after it, **typed**: `"{{title}}"` for a string, and a bare `{{price}}` for a number, boolean, array or object, so that setting `price` to `9.99`, `inStock` to `true` or `tags` to `["a","b"]` in the environment produces valid JSON. Because a bare placeholder is not valid JSON until it is filled in, the **Format** button understands them.
- `allOf` schemas are merged (properties and required lists); for `oneOf` and `anyOf` the first branch is used; an array body becomes an array of the item template; nested objects and arrays stay one placeholder holding a JSON value.

**A regular expression the app cannot read** (a `pattern` with a lookbehind, a lookahead or a backreference) does not stop the spec from loading. That one rule is not checked, the Spec Report names it (CS-SPEC-011), and check and run results say how many were skipped.

**A schema keyword the app does not know** in an OpenAPI 3.1 spec (`optional: true`, for example) does not stop the spec from loading either. Nothing is compared with it, and the Spec Report names it (CS-SPEC-012): look there for misspelt keywords. A 3.0 spec may not have one, unless its name starts with `x-`.

**A documentation page is not a spec.** If you give the address of a page such as Swagger UI or ReDoc, the app says it is a web page. In **Start from a spec**, **Spec Report** and **Agent readiness** (under Agent Interoperability), press **Find the spec behind this page**: the app reads the page and the places such pages keep their spec (the page's own settings, Springdoc's settings address, and the usual addresses such as `/openapi.json`, `/v3/api-docs` and `/swagger.json`), and lists what it found, with the title, version and number of operations of each. You choose; the app never picks one. An address on **another host** is listed but not read, and Swagger's own **Petstore** example (what an untouched Swagger UI points at) is marked, because it is not your API. **Use this address** puts the spec's own address in the field; nothing is read until you press the button as before, and the project keeps that direct address. If nothing is found, the list says what was tried. The search sends plain GET requests without cookies or credentials, at most 12 of them. `clrsig` does the same for any command that takes a spec address (`conform`, `diff`, `generate`, `lint`, `agent-readiness`, `init`, the MCP tools and so on): given a page, it prints the possible specs and stops with an error, and you run the command again with the address you choose.

**A spec must be one document.** A `$ref` to another file or web address is not read, in the app or in any command; the error says so. Combine a split spec into one file first, for example with Redocly CLI: `redocly bundle openapi.yaml -o bundled.yaml`.

If a placeholder has no value when a request runs, it is not sent (see "Operations that cannot be sent" under `conform`).

After import, the workspace panel refreshes and you can open any generated request by clicking it in the tree.

### Start from a spec: a new workspace

If you have an OpenAPI spec and no workspace yet, **File > Start from a Spec…** (also on the first screen, and on the Workspace page of an empty workspace) makes one. Say whether the spec is at a **Web address** or is a **File on disk**:

1. Choose the spec: a file, or its web address. The dialog shows its title and number of operations.
2. Choose the server the requests go to. The address the spec declares is filled in.
3. Choose the folder, leave **Make read-only smoke scenarios** ticked or clear it, press **Preview**, read what will be made, then press **Create**.

For a **web address**, choose **Use the address** (the default: the spec is read again on every run, so checks are against what is published now) or **Keep a copy in `specs/`** (it changes only when you change it, works offline, and is what to commit when the spec is the agreed contract). A file is always copied. An address holding credentials is never written into the project; a copy is kept. Nothing synchronises a copy with its source, and in both cases the request files and scenarios made now do not change when the spec does.

It makes the spec entry or copy, `clrsig.yaml`, `environments/local.yaml` and `ci.yaml`, a `scenarios/` folder and one request file per operation. **A file that is already there is never changed.** Nothing is sent to the API. **Values the requests need** (a token, an id) that the spec does not give can be filled in after **Preview** (from 0.33.0). They are optional; what you give goes into `environments/local.yaml`, and **Preview** again shows which operations now get a smoke step. A credential is never typed: tick its box and set the named environment variable on your computer, and only the reference (`${NAME}`) is written. Values you leave empty are listed as comments in the environment files. **Open Conformance** goes on to a check that sends only `GET` and `HEAD`; **Open and run the smoke scenarios** runs the scenario files just made, with the workspace's active environment (the local one for a new workspace).

**Smoke scenarios** go into `scenarios/smoke/`, one file per tag. Each step is a `GET` or `HEAD` operation, and checks the status the spec declares and the response against the spec. An operation gets no step, and the dialog lists it with the reason, when it may change data, needs a request body, needs a value or a sign-in the environment does not have, declares no `2xx` response, or when its response could not be matched to it in the spec. **A pass shows only that those reads answered as the spec says.** It says nothing about writes, signing in, data handed from one request to the next, or needs of your consumers that the spec and these checks do not cover. Parameter values are the spec's examples: if your server does not have one, the step fails; change the value in the scenario. Some APIs change things on a `GET`: run them only against a server where that is acceptable.

A secured operation, or one with an id and no example, gets a step only if you give the value in the dialog, or `environments/local.yaml` in the folder already has it (that file is kept, so the dialog then offers no fields). Scenario files are never replaced: to make them again after adding a value, delete the file first. On the command line, `clrsig init --smoke --spec <file or address>` makes the same files, and takes values as `--var name=value` (a credential as `--var 'name=${VARIABLE}'`).

It needs OpenAPI 3.0 or 3.1; for Swagger 2.0 use the import above. A spec is only needed for what this does: to check that something that worked still works, write a scenario, with or without a spec.

### Importing a bundle (environments + scenarios)

A **bundle** is one document that holds environments, reusable requests and several scenarios — typically the reply from an AI assistant (see [section 14](#14-creating-files-with-ai-assistance)). To import one:

1. Open or create a workspace.
2. Choose **File → Import → Bundle (environments + scenarios)…**.
3. Paste the bundle into the box, or click **Open file…**. A surrounding code fence copied from a chat is fine.
4. Review the preview. It lists every file that will be created, plus any **problems** (these block the import) and **warnings** (these do not). Problems say exactly where they are, for example `scenarios[0] "Flow" › step 2 "Login"`.
5. Optionally enter a **Spec file** (a path or URL). It replaces the spec in every imported scenario — use it to point the schema checks at a local copy of the OpenAPI document.
6. If some files already exist, choose **Rename** (keep both, saved as `name-2.yaml`), **Skip** or **Overwrite**.
7. Click **Import**.

**Copy CLI command** copies the `clrsig bundle import` command that does the same with your choices. If you pasted the bundle, or changed it after opening the file, save its text as `bundle.yaml` first, as the note says.

The result is ordinary request, scenario and environment files under `requests/`, `scenarios/` and `environments/`. Nothing is written until you click Import, and a bundle with any problem is not imported at all. Select the new environment afterwards. The bundle format is described in the Format Spec under **Bundle File**.

### Exporting a bundle

**File → Export → Bundle (environments + requests + scenarios)…** saves everything in the open workspace as one bundle file — handy for sharing a test suite, moving it to another workspace, or giving an AI assistant your existing tests as context.

- Choose where to save it. A confirmation lists how many environments, requests and scenarios were written.
- **Values marked secret are replaced with `CHANGE_ME`.** A credential written directly in a request or scenario is not, so read the file before sharing it. The workspace is not changed, and the message tells you how many values were replaced. After importing such a bundle, put the real values in the environment files: until then those secrets have no value, and a request that uses one is not sent.
- Files that cannot be read (for example a request with a YAML error) are skipped and listed in the message.
- Import the file in another workspace with **File → Import → Bundle…**; scenarios keep working with the requests they refer to.

Unlike **Export Workspace** (a ZIP of the raw files, secrets included), a bundle is a single readable text file.

---

## 8. Scenarios and Contract Validation

A **scenario** is a YAML or JSON file that runs a sequence of HTTP requests in order, extracts values from responses, passes them to later steps via `{{variable}}` interpolation, and asserts that each response is what you rely on.

Clear Signal has two purposes. Both apply whether you **use** an API or **serve** one.

| | **Contract Validation** | **Spec Conformance** |
|---|---|---|
| The question | Is a working agreement still kept? Can I still use these endpoints as before, and will my change break a consumer? | Does the implementation behave as the spec says, with no drift? |
| Needs a spec? | **No.** A spec helps. | **Yes.** |
| Main tools | Scenarios and requests with your assertions, run again against a non-production environment | `clrsig conform` and the Conformance page; a scenario with a `specFile:` also compares its responses |

Without a spec, only what your assertions say is checked, so a change nothing asserts goes unnoticed, and only the needs of consumers that your scenarios cover are protected.

Scenarios are the main tool for **Contract Validation**. With a `specFile:` (or `--spec`) they also serve **Spec Conformance**, because each response is compared with the spec as well.

**No spec is information, not a problem.** When a scenario runs without a spec, the app and every report say so (**Spec: none used**), and the verdict and exit code do not change. When a spec **is** named or asked for and cannot be loaded, that is a problem: nothing is sent.

**A run that sends nothing is not a pass.** A scenario with no steps, or with every step disabled or skipped, is shown as **NOTHING CHECKED**, here, in **Run All** and in every report; the exit code of `clrsig run` stays `0`. It is not added to coverage; the run log shows it as **Not run**. In reports, JSON has `outcome` (`passed`, `failed`, `nothing-checked`) after `reportVersion` and `clrsigVersion`; use it to gate a script. Reports in every format also say which responses were not compared with the spec, or that no spec was used (`specUsed` in JSON).

**A spec that cannot be loaded stops the run.** When a scenario names a `specFile:` that is missing, cannot be reached or does not parse, the app sends nothing and says so under the header (**Scenario could not start**), as `clrsig run` does. **Run All** counts it as failed, shows the reason, and an exported report holds it as a failure. Releases up to 0.16.1 ran it without the check, with a separate warning, and could show it as passed.

### Scenario file format

```yaml
schemaVersion: "1"
title: User lifecycle
description: "Verifies CRUD operations for /users. Run after any changes to the users endpoint or auth middleware."

steps:
  - label: Login
    notes: "Obtain a bearer token. failPolicy stop — all subsequent steps depend on this."
    request:
      method: POST
      url: "{{baseUrl}}/auth/login"
      body:
        type: json
        content: '{"username":"admin","password":"{{adminPassword}}"}'
    extractions:
      - name: token
        source: jsonpath
        path: "$.token"
    assertions:
      - type: status
        operator: eq
        expected: 200
    failPolicy: stop   # stop | continue | skip

  - label: Create user
    notes: "POST to /users. Extracts the new user's ID for use in later steps."
    request:
      method: POST
      url: "{{baseUrl}}/users"
      headers:
        - name: Authorization
          value: "Bearer {{token}}"
      body:
        type: json
        content: '{"name":"Alice","email":"alice@example.com"}'
    extractions:
      - name: userId
        source: jsonpath
        path: "$.id"
    assertions:
      - type: status
        operator: eq
        expected: 201
      - type: jsonpath
        path: "$.name"
        operator: eq
        expected: Alice

  - label: Fetch user
    notes: "Verify the user is readable immediately after creation."
    request:
      method: GET
      url: "{{baseUrl}}/users/{{userId}}"
      headers:
        - name: Authorization
          value: "Bearer {{token}}"
    assertions:
      - type: status
        operator: eq
        expected: 200
      - type: schema
        schema: getUserById
    failPolicy: continue
```

### Scenario-level fields

| Field | Description |
|---|---|
| `title` | Display name shown in the UI and reports. |
| `description` | Optional prose describing the overall scenario purpose. |
| `variables` | Optional list of scenario variables (`name`, `value`, optional `secret`). Each is generated once per run and can use dynamic values such as `{{$randomString 10}}`. See "Dynamic values" below. |
| `specFile` | Path to an OpenAPI spec (relative to the workspace). When set, Clear Signal maps each executed request to the spec's operations and accumulates coverage data visible in the **Coverage** tab. |

### Dynamic values and scenario variables

Tests do not have to use fixed data. `{{$guid}}`, `{{$randomString 10}}`, `{{$randomInt 1 100}}`, `{{$randomBool}}` and date functions such as `{{$date +7d}}` generate a fresh value when the request is sent. They work in URLs, headers, bodies, environment values and assertion values.

To use one generated value in several places, put it in the scenario's `variables`:

```yaml
variables:
  - name: email
    value: "user-{{$randomString 10}}@example.com"
steps:
  - label: Create user
    request: {method: POST, url: "{{baseUrl}}/users", body: {type: json, content: '{"email": "{{email}}"}'}}
  - label: Fetch user
    request: {method: GET, url: "{{baseUrl}}/users?email={{email}}"}
    assertions:
      - {type: jsonpath, path: "$[0].email", operator: eq, expected: "{{email}}"}
```

`{{email}}` is the same in both steps; two inline `{{$guid}}` calls are different. A function used in an environment variable is generated once per `clrsig` command. Random values come from a seed that the report shows; `clrsig run --seed 12345` (or `CLRSIG_SEED`) replays a run exactly. `{{$calc price * quantity}}` does arithmetic, and `{{$randomEmail}}`, `{{$randomFullName}}` and similar give realistic fake data. In the desktop app, the **Variables** section of the scenario's **Setup** row (the first item in the step list) edits these (the lock marks a value as secret, so reports mask it). Typing `{{` in a URL, header, body or variable value lists your variables and every dynamic function with a one-line description; picking a function inserts a working example to adjust. After a run, Setup's **Result** tab shows the generated values and, when random values were used, the seed that replays them with `clrsig run --seed`; a scenario that cannot start (for example an unknown function) shows the reason under the header instead of running. To experiment, start the Demo Server: its workspace has a `4-dynamic-values` scenario folder (unique users, a playground that echoes every function, calculations, dates and offsets) and a `8-dynamic-values` request, all safe to edit and run repeatedly. The complete function list is in the Format Spec tab.

### Authenticating with OAuth2 (client credentials)

There is no separate OAuth2 auth type: for service-to-service APIs a scenario does the same thing in two steps. The first step asks the token endpoint for a token and extracts it; later steps use it as a bearer token.

```yaml
steps:
  - label: Get token
    request:
      method: POST
      url: "{{authUrl}}/oauth/token"
      body:
        type: form-urlencoded
        content: "grant_type=client_credentials&client_id={{clientId}}&client_secret={{clientSecret}}"
    assertions:
      - {type: status, operator: eq, expected: 200}
    extractions:
      - {name: accessToken, source: jsonpath, path: $.access_token}
  - label: Call the API
    request:
      method: GET
      url: "{{baseUrl}}/me"
      auth:
        type: bearer
        token: "{{accessToken}}"
    assertions:
      - {type: status, operator: eq, expected: 200}
```

Keep the client secret out of the file: in the environment, give `clientSecret` the value `${CLIENT_SECRET}` with `secret: true`, and set `CLIENT_SECRET` in your CI secrets. Reports mask secret environment values, and an extracted value whose name looks secret (`accessToken`) is masked too. The token is fetched once per scenario run; put the token step first in each scenario that needs it. Values that contain `&`, `=` or other special characters must be URL-encoded in a form body. Flows that need a browser (authorization code, PKCE) are not supported: paste a token into an environment variable instead. A variable name that happens to contain a secret value stays readable; the value is masked wherever it stands on its own.

### Step fields

| Field | Description |
|---|---|
| `label` | Short action phrase for the step — e.g. "Login", "Create order". Shown in the runner UI and reports. |
| `notes` | Optional prose explaining the step's purpose and dependencies — e.g. "Requires the token from the Login step". |
| `request` | Inline request definition. Alternatively, use `requestRef: path/to/file.yaml` to reference a saved request file. Use one or the other, never both. |
| `extractions` | Pull values from the response into runtime variables for subsequent steps. |
| `assertions` | Checks that must pass for the step to succeed. |
| `failPolicy` | What to do if an assertion fails: `stop` (default — skips remaining steps), `continue` (keeps going), `skip` (skips **this** step if the step before it failed). Only that step counts: after a failure and then a passing step, a `skip` step runs. It also runs when the step before it was itself skipped by `skip`. A disabled step does not count. |
| `disabled` | `true` skips the step without counting it as a failure. |
| `validateSpec` | With `specFile` set, validate this step's response against the spec. `false` opts the step out. A step sent to another server than the one `baseUrl` names (and than those the spec lists) is not compared and does not count in coverage; `validateSpec: true` compares it all the same. Without a `baseUrl` every step is compared. |
| `timeoutMs` | Timeout for this step in milliseconds; overrides the request's own `timeout` and the global default. |
| `retry.maxAttempts`, `retry.delayMs` | Re-send the step after a network error or a `5xx` response, up to `maxAttempts` attempts in total (1–10) with `delayMs` between them (at most 60000). A failed assertion or a `4xx` is never retried. Reports show the attempt count. |
| request `followRedirects: false` | Return a `3xx` response as it is instead of following it, so a redirect declared in the spec can be checked. In the app: **No redirects** under **Options** next to Send, or **Don't follow redirects** in a step's advanced options. |

### Assertion types

| Type | Description | Fields |
|---|---|---|
| `status` | HTTP status code | `expected` (integer) |
| `header` | Response header value | `path` (header name), `operator`, `expected` |
| `jsonpath` | JSON value at a JSONPath expression | `path` (JSONPath), `operator`, `expected` |
| `schema` | Validates the response body against an OpenAPI response schema | `schema` (`"#/components/schemas/Name"` or inline JSON Schema) |
| `duration` | Response time of the step in milliseconds (use `lt`; leave a margin, a busy machine is slower) | `operator` (`eq`, `ne`, `gt`, `lt`), `expected` (milliseconds) |

### Operators

| Operator | Meaning |
|---|---|
| `eq` (default) | Equal to |
| `ne` | Not equal to |
| `contains` | String contains |
| `matches` | Regular expression match |
| `gt` | Greater than (numeric) |
| `lt` | Less than (numeric) |

### Extraction sources

| Source | Description |
|---|---|
| `jsonpath` | Extracts from the response body using a JSONPath expression |
| `header` | Extracts a response header value |
| `status` | Extracts the numeric status code |

### Running a scenario

Open a scenario tab and click **Run** in the scenario header bar. While the scenario is running the button changes to **Stop** (amber square icon) — click it at any time to cancel the in-flight run. Steps that have already completed are preserved in the results view; the remaining steps are marked cancelled. When the run ends, the selected step shows its **Result**; after a failure the first failed step is selected. The verdict beside the title opens the run statistics, and the **…** menu after **Run** has **Edit YAML**, **Get CLI command** and **Spec coverage**.

![A scenario that passed, 2 of 2 steps: the steps on the left and, for the selected step, its request, assertions and extractions](../../../../docs/images/07-scenario-result.png)

After a run, select a step to see exactly what happened: a blue **Request** section shows the request as it was sent (the URL with its query parameters, the headers and the body, with variables and dynamic values filled in) and a green **Response** section shows the status, time, headers and body that came back. Credentials are masked in the request: `Authorization`, cookies, API keys, tokens and any value of a secret variable appear as `***`. In the run log, the same two sections appear only for a run whose result is still saved, which is the latest run of that scenario; other rows show a summary and say so. If the environment you chose cannot be read, nothing is sent and the result says which file and why.

**Cookies are not kept between steps** (from 0.28.6; up to 0.28.5 the app, unlike `clrsig`, sent them back by itself). For a session, add an extraction to the login step (source `header`, path `Set-Cookie`, variable `sessionCookie`) and give the later steps a header `Cookie: {{sessionCookie}}`.

#### Which run counts

The same scenario often runs against several environments, so the app keeps a current result **for each scenario in each environment**. A pass in one never replaces a failure in another.

| Latest run | What happens to the current result in that environment |
|---|---|
| A run from the first step, passed or failed | It replaces it. This is how a failure is cleared; the failure stays in the run log |
| A run from a later step, or a cancelled run, in which something failed | It becomes failed. The request that **Cancel** cut off does not count as a failure |
| A run from a later step, or a cancelled run, in which nothing failed | A failure **stays**. A scenario with only such runs is **not fully run** |
| A run that sent nothing | Nothing is cleared. The log shows **Not run** and why |

- Runs are grouped by **environment file**, not by server address. If you point one file at another system, the results stay in one group. Each run log row shows where its requests went when you expand it.
- **Notes after a run.** When a run passes, a note above the scenario can say that its current result in another environment is a failure, that a partial run left a failure standing, or that a changed scenario or spec replaced a failure. The notes state what ran; they do not say whether anything is fixed. **Run All** does not show them: read the Workspace page.
- **Runs logged by earlier releases** are shown as **Environment not recorded** until the scenario has a run from the first step in any environment. After that they are only in the run log. That run may have used another environment than the old failure.
- An environment whose file is gone keeps its line, marked **environment file not found**. Scenarios that no longer exist are not counted.
- **Coverage keeps results per environment too:** across all environments an operation is Failing if its latest run in any of them failed (see Coverage). Runs of `clrsig` are not in the run log, but their coverage is recorded when they are given `--workspace`.
- **What the log keeps:** the environment's file and name, `scheme://host:port` of the requests (`[redacted]` if it holds a known secret value), the first step, whether the run was cancelled, the seed of random values, and a keyed mark that says whether the scenario or spec changed. It keeps **no environment or variable values**, and for a run that sent nothing a fixed reason instead of the error text. The mark's key is `~/.clrsig/history.key`; it does not protect against someone who can read that folder.
- **Clearing the run log:** the **…** menu of the **Run Log** has **Clear run log…**. It removes the recorded runs of this workspace, after a dialog. The Workspace page then shows no last results, and no "changed since that run" notes, until the scenarios run again. It does **not** clear coverage, the Coverage page, Conformance results or your scenario files: those are kept separately and do not come from the run log.

### Running all scenarios (Run All)

Click **Run All** in the Scenarios sidebar or in the scenario header bar. All scenarios in the workspace execute in sequence. A dedicated **Runner** tab opens (or becomes active) and shows:

- A progress bar across the top while running.
- One row per scenario: pass/fail icon, scenario name, the reason of a failure, and total duration. When the run ends, the failed scenarios come first and the others are folded under **Passed**.
- A live counter in the header ("Running 2 / 5…").
- When finished: a summary line ("All passed" or "N failed") with totals.
- **Stop** button (amber) while running — cancels the current and remaining scenarios.
- **Run Again** and **Clear** buttons after the run completes.

Click any row in the runner table to open that scenario's full result in an editor tab.

When a run has finished, **Export report** saves its results as an HTML page (opened in your browser), JUnit XML, JSON, Markdown or plain text, built by the same code as the CLI's reports (so secrets are left out the same way). The export covers the scenarios listed in the table, using their latest results. To run only part of the workspace, use **Run folder** from a scenario folder's context menu; its results appear in the same tab.

---

## 9. Coverage — coverage tracking

The **Coverage** tab tracks which operations in an OpenAPI specification have been exercised by your scenarios, what the last test result was for each one, and surfaces quality signals that highlight what you have *not yet proven*.

### Enabling coverage tracking

Add a `specFile` field to any scenario pointing at an OpenAPI spec file (relative to the workspace root):

```yaml
schemaVersion: "1"
title: User lifecycle
specFile: requests/My API v1/openapi.yaml

steps:
  - label: Login
    ...
```

After each run, Clear Signal matches every request the scenario made against the spec's path patterns and records whether each matched operation passed or failed.

### The Coverage sidebar

Click the **Coverage** icon (bar chart) in the Activity Rail to open the sidebar. Each spec that has been exercised appears as a card showing:

- Overall coverage percentage and progress bar
- Number of operations covered out of total
- Total runs, passed runs, and failed runs

Click a spec card to view its full detail in the main area.

Coverage shows how much of an OpenAPI spec your runs cover, so a scenario without a `specFile` does not appear here. This is not a problem: Contract Validation needs no spec. See those results on the scenario itself and under **Last results** on the [Workspace page](#the-workspace-page).

A spec file is one card however its path was written, named by its path from the workspace root. A spec given as a web address has a card of its own, apart from a file of the same name, and each card says which it is.

### The Coverage tab (main area)

At the top, four equal tiles give the totals, each as a count and its share of all operations in the spec:

![The Coverage tab: totals for the spec and every operation with its last result and last run time](../../../../docs/images/10-contracts-overview.png)

- **Covered**: operations that at least one scenario calls.
- **Not covered**: operations no scenario calls (the same list as the *Not covered* section of the table).
- **Passing**: covered operations whose most recent result passed.
- **Failing**: covered operations whose most recent result failed in at least one environment.

**Environments.** Results are kept per environment file. With **All environments** (the default), an operation is Failing if its latest run in **any** environment failed, so a pass with one does not clear a failure with another; point at **✗ Fail** to see where. When more than one environment has results, an **Environment** choice above the totals shows one alone: coverage stays that of all runs, and an operation not run there has no result. Exports follow the choice and name it. Results recorded by earlier releases are listed as *Earlier runs, environment not recorded* and count until the operation is run again. If you rename or delete an environment file, its results stay until **Reset data**. Different server addresses behind one file are one environment.

They come in two pairs that add up: Covered plus Not covered make up the whole spec, and Passing plus Failing make up Covered. Being covered only says an operation was called, so a spec at 100% coverage can still show failures. Below the tiles, the **Scenario runs** line counts whole scenario runs (runs, passed, failed, last run), which is a different thing from operation results.

The detail view then shows a table with one row per operation:

| Column | Meaning |
|---|---|
| **Method** | HTTP method (GET, POST, PUT, …) |
| **Path** | URL path pattern from the spec |
| **Coverage** | ✓ Covered (called at least once) or — (never called) |
| **Last Result** | ✓ Pass or ✗ Fail from the most recent run that hit this operation |
| **Last Run** | Relative time of the most recent run |

Operations are grouped into **Covered** and **Not covered** collapsible sections, sorted by path then method.

### Quality signals

Below the operations table, Clear Signal shows four collapsible quality-signal sections that highlight gaps in what you have proven:

![The quality signals: error codes never triggered, operations where only 2xx was seen, and untested authentication](../../../../docs/images/11-contracts-quality-signals.png)

| Signal | Meaning |
|---|---|
| **Happy-path only** | Only 2xx responses have been observed although the spec declares errors. In the app these are the rows tagged **only 2xx seen** under *Error responses never triggered* |
| **Error responses never triggered** | The spec declares non-2xx status codes for this operation, but none have ever been returned |
| **Secured — never tested with auth** | The operation requires authentication (per the spec's security schemes) but has always been called without credentials |
| **Never exercised** | These operations have not been reached by any recorded run |

The signals overlap: every happy-path-only operation also has an error response never triggered. The totals therefore count **operations with at least one gap**, each once. In the app, operations never exercised are the **Not covered** rows of the table; they are counted but not listed again.

A compact summary of the same gaps also appears inline in the scenario result view after any run that has a `specFile`.

### Reset and export

- **Reset data** — clears all accumulated coverage for the selected spec.
- **Export** (dropdown button) — three formats:
  - **Export CSV** — comma-separated file with one row per operation: method, path, coverage, last result, last run time, quality flags, missing status codes, and a **Status** column (*Passing*, *Failing*, *Covered (no result)*, *Not run in this environment* or *Not covered*) so you can count the four totals in a spreadsheet, and **Environment** and **Failing In** columns.
  - **Export Markdown** — Markdown report suitable for pasting into a wiki, PR description, or README. Starts with the same four totals as the page (Covered, Not covered, Passing, Failing, each with its share of all operations), then the scenario run counts, the operations table, and all quality gap sections.
  - **Export HTML** — full HTML report opened in your default browser, ready for print-to-PDF. Includes the same content as the Markdown report with styling.

The command line produces the same reports, and its `coverage list` and `coverage quality` output (text and JSON) carries the same four totals: in JSON, `covered`, `notCovered`, `passing`, `failing` and `noResult` (covered operations whose last result was not recorded), with `total`. The per-spec CSV has the extra columns `Not Covered`, `Passing` and `Failing` after the original ones.

### Auto-refresh

The tab refreshes automatically whenever you switch to it and after any scenario run completes (individual or run-all).

### The main spec of a workspace

Optional. On the **Workspace** page, **Main spec** > **Set**, choose a spec file of the workspace (from the list, or with **Choose file…**) or a **Web address**. Conformance, Spec Report, Agent readiness and Coverage then start with it, and you can still choose another there. An address is filled in and read only when you press the page's button. A scenario is never checked against it by itself: while its spec field is empty, **Use the main spec** puts it there.

It is the `spec:` line of `clrsig.yaml`, so it travels with the project and `clrsig conform` uses it too; `clrsig run` does not. The app changes only that line and keeps your comments (a `clrsig.json` is rewritten with its keys sorted). A workspace without a project file gets one. **Remove** takes the line out and leaves the spec file alone.

### The Conformance page

Open it from **Conformance** (shield icon) in the Activity Rail. Spec Conformance without a terminal: choose a spec, a base URL (it starts as the spec's first server) and an environment, then **Run conformance check**. Every operation is called once and its response is checked against the spec. After a run, the Summary panel on the right holds **Export report**, **Record as baseline** and the four totals (Checked, Not checked, Passing, Failing). They are about this run; Coverage counts what your scenarios call. An operation whose request still has a `{{placeholder}}` with no value is not sent: it shows as **NOT SENT**, is counted under Not checked, never as Passing, the headline says "N could not be checked", and a **Missing values** box lists every name once with a button that adds them to *Variable overrides*. **After a run** the form folds into one line (spec, environment, address, and whether writes are on) with **Change what is checked**, and **Run again** repeats the run. Each failure is one line in the list: its status, the operation and the first thing wrong. Click a line to open its full explanation (expected, got, where, why, fix) beside the list; the verdict, every failing line, the counts and the warnings are always on the page.

![Conformance: four totals and every operation with its violations](../../../../docs/images/15-conformance-results.png)

The report lists the operations that break the spec first, each with what the spec expected, what the server sent, why that fails and a suggested fix (the validator's own message is under *Technical detail*), then the passing operations, then those that were not run.

By default only read requests (GET, HEAD) are sent; tick **Also send write requests** to include POST, PUT, PATCH and DELETE, and the page tells you how many writes that is first. The spec is a file of the workspace, any file you pick with **Choose file…** (also outside the workspace), or a **Web address…** (the last choice in the list): type it and press **Read spec**. An address is read again on every run; if it cannot be read, nothing is sent and no older copy is used. An address that `clrsig.yaml` names is filled in for you but not read until you press the button. No credentials are sent when a spec is fetched. The environment is a file inside the workspace. A base URL that is not on your computer needs an explicit confirmation. While it runs, a progress bar shows how many operations are done and which one is current.

Under **Options** you can limit the run to tags or path prefixes, set the request timeout, override environment variables for this run (one `name=value` per line, never saved, not part of Get CLI command), add negative probes (malformed or unauthorized requests the server should refuse; the page lists any it accepted), stop after the first failure, and add the run to Coverage (only offered when no tag or path filter is set, so a partial run cannot skew the totals). **Get CLI command** carries that choice as `--workspace .`, for a command run from the workspace folder.

**Export report** saves the latest result as HTML, JUnit XML, JSON or Markdown, made by the same code as `clrsig conform`. **Get CLI command** opens the CLI Command Builder with this page's choices already filled in (spec, base URL, environment, filters, probes, timeout, and `--read-only` unless you ticked writes), so the command it shows does what the page just did.

**Baseline** (Options): choose a baseline file in the workspace and the violations recorded in it are accepted, only new ones fail the run, and the failures can be filtered with **All**, **New**, **Known** and **Fixed**, each with its count; after a run, **Record as baseline** saves its violations (version 2, replacing a file only after you confirm; not available while tags or path prefixes limit the run, as with `--write-baseline`). A baseline from clrsig 0.8.9 or earlier still works and is flagged as old. A run in which no operation got an answer cannot be recorded.

---

### Looking at the spec

The **Spec panel** shows a spec inside the app, on the right. It is read-only.

- **View in spec**, beside a message, opens the part of the spec it is about: a failure on the Conformance page, a failed spec check of a scenario run, a finding on the Spec Report or Agent readiness page, and an operation on the Coverage page.
- On **Spec Report** and **Agent readiness**, each finding has **How to fix**: what was found, why it matters and what to do, in the same panel. **View in spec** and **How to fix** turn between the two; they are never open together. When the API is not yours, **Copy for the provider** copies the finding, its line, why it matters and the suggested change as a short message to send to whoever owns it (from 0.33.0). On Spec Report, **If you only call this API** says what a finding means for your own code; it is not part of that message.
- A part of the spec opens as **Source**, with the lines concerned marked. From a failed check, an operation or a schema can also be read as **Structured**: its parameters, request body and responses as a tree of fields, with the type of each and whether it is required. **Source** shows the lines of the spec, with field names, methods, status codes and comments coloured; values are not. A block folds with the arrow in the margin; **Outline** (when viewing a whole spec) folds it to its paths and methods, and **Unfold all** opens it again. A search, or a jump, opens the block it lands in. For a wrong or missing field in a body, both mark that field. Where the spec does not say for certain which declaration applies (for example one of several `oneOf` shapes), the nearest certain part is marked and the panel says why.
- **View spec**, beside the place where a spec is chosen (Conformance, Spec Report, Agent readiness, **Start from a spec**, and a scenario's spec file), opens the whole file. Find an operation in the box at the top and select it to jump there. Use it to check that you have the right spec before you run anything.

In **Structured**, open a referenced part with the arrow beside it. In **Source**, an underlined `$ref` can be selected to see what it refers to; **Back** returns. Drag the left edge of the panel to change its width. In a narrow window the panel lies over the page. **Esc** closes it.

**Search** with **Ctrl+F** (or the magnifier) while the panel is open. All matches are marked and counted; **Enter** and **Shift+Enter** (or **F3**) go to the next and previous one. **Cc** matches case (Alt+C), **W** whole words (Alt+W) and **.\*** a regular expression (Alt+X). It searches what **Source** shows, so open **View spec** to search the whole file. **Esc** closes the search first.

A failure shows the text of the spec that the run used. When that text is no longer held (the app was restarted since), the file is read again and the panel says the spec may have changed; a spec at an address is not fetched again, so run again to see it. On Coverage a spec at an address is read when you press the link, and the panel says so. If a spec cannot be read, **View spec** marks the line where reading stopped. References into other files are not followed.

## 10. CLI usage

This section is the short reference. For every command with examples, what you will see and what to do next, read the [detailed command-line guide](https://github.com/fuvito/api-workbench/blob/main/docs/guides/cli/README.md).

While `clrsig` waits for longer than a second (a run, a check, a request or a spec read from an address), a status line shows that it is working, how far it is and for how long. It appears only in a terminal and goes to stderr, so output files, pipes and CI logs do not change.

The CLI uses the same Go execution engine as the desktop application. Build it once and use it in any terminal or CI pipeline — no behavioural differences between interactive testing and CI.

### The CLI Command Builder

A field that takes a spec has **View spec** beside the **Workspace…** list and the browse button. With a [main spec](#the-main-spec-of-a-workspace), a command that cannot do without a spec starts with it, and the others offer **Use the main spec**.

You do not have to assemble a command by hand. The **CLI Command Builder** is a screen in the desktop app that builds the command for you, checks it, and explains every part.

![The CLI Command Builder: the clrsig run command it built from the form, and an explanation of every part](../../../../docs/images/13-cli-builder-command.png)

**Open it** from **More → CLI Command Builder** at the bottom of the Activity Rail, or from **Get CLI command** in a scenario's **…** menu, which opens it with that scenario already chosen.

1. **Pick what you want to do.** The page shows the chosen command on one line; **Change command** opens the list (the sidebar lists the same commands and chooses one in one click). The list is under headings: **Run and check** (run scenarios, check an API against its OpenAPI spec, check scenario files for mistakes without sending anything), **Changes** (detect breaking changes between two specs, find which of your scenarios a spec change breaks) **Coverage** (list coverage per spec, show what your tests have not proven about one, forget what was recorded for one) and **Files and setup** (check, run, import and export a bundle; make one request file per operation of a spec; send one saved request; set up a project with `init`; get a GitHub Actions workflow; see what a command takes from the project file with `config show`; bring in a Postman or Insomnia export with `import`). At the bottom, **Also exists** lists `mcp` (lets an AI assistant use clrsig) and `telemetry` (opt in or out of usage telemetry) with what they are for and a command to copy; they have no form because there is nothing to build or check. The heading of the command you chose is open; click another heading to see its commands. The sidebar lists the same commands under the same headings.
2. **Fill in the fields.** Each one says in plain words what it is and what is expected. Choose files from the **Workspace…** list (it shows the scenarios, environments and OpenAPI documents found in your workspace), browse for any other file, or type a path or web address. Less common options are under **More options**. Each field shows the first sentence of its explanation; **More** under it shows the rest.
3. **Read the result** on the right: the command, a list of anything to fix, and an explanation.
4. **Copy** it into your terminal or CI pipeline. **Copy** stays disabled while there is a problem to fix.

What the builder does for you:

- **Relative paths, written for where you run the command.** Paths in the command are relative to the **Run from folder** (by default your repository root, found by looking for `.git`). That is why a command copied from here works the same on your machine and on a CI runner that checks out the repository. A path outside that folder is written as an absolute path, with a warning that it will not exist on another machine.
- **The right shell.** Choose **bash**, **PowerShell** or **cmd**; the quoting and line continuation are adjusted for each. **One line** switches off the line breaks.
- **Checks with the real parsers.** The scenario, environment and spec you pick are opened the same way the CLI opens them, so you see "valid, 4 steps", the OpenAPI title and number of operations, or the exact problem, before anything runs.
- **Files or whole folders.** For **Scenario or folder**, pick one scenario, or a folder (the list starts with the workspace's scenario folders and how many scenarios each holds). The builder shows what the CLI will find — "3 scenarios found in scenarios and its sub-folders, all valid; 1 other file skipped" — and names any broken scenario, because a broken one would stop the run. **Stop at the first failing scenario** and **Do not search sub-folders** are under More options.
- **Missing pieces.** It warns when a scenario uses a `{{variable}}` that the environment does not define, and when `--coverage` or `--workspace` has no spec to work with (a `specFile:` inside the scenario counts).
- **Variables to set in CI.** If your environment file reads values such as `${API_TOKEN}`, the builder lists them under **Set these where the command runs** and marks the secret ones. Secret values are never shown or stored.
- **Report format and file name.** Choose `text`, `json`, `junit` or `html`. For a non-text format, the builder suggests a file such as `reports/run-user-lifecycle.html`; click **Use …** to take it. It tells you when a file will be overwritten or a folder created. See [Output formats](#output-formats).
- **An explanation of every part.** *Part by part* says what each piece of the command means, *What you get* says what is printed or written, and *Exit codes* says what each exit code means and what a pipeline does with it.

**Commands that delete, replace or send for real** show a warning in the list of things to check: `coverage reset` (deletes what was recorded for a spec), `generate` with the replace option and `bundle import` with `overwrite` (replace files), `bundle export` with the keep-secrets option (writes your secret values), and `bundle run` and `request` (send requests, including DELETE, to the addresses in the file). A warning does not stop you from copying the command. For `request`, **Request file** lists the files in the workspace's `requests` folder.

The builder only builds and explains; it does not run anything. In a pipeline, give each `clrsig` command its own step with its own report file, so every result keeps its own log and exit code, and upload the reports together.

### Build

Or run directly without building:

```bash
go run ./apps/cli run <scenario-file>
```

### `clrsig run`

Runs scenario files and prints the results. Give it one file, several, or a folder.

```bash
clrsig run ./scenarios/user-lifecycle.yaml
clrsig run ./scenarios/user-lifecycle.yaml --env ./environments/dev.yaml
clrsig run ./scenarios/user-lifecycle.yaml --format json
clrsig run ./scenarios/user-lifecycle.yaml --seed 12345   # replay the same random values
clrsig run ./scenarios/user-lifecycle.yaml --spec openapi.yaml --coverage --workspace .

# every scenario in a folder and its sub-folders
clrsig run ./scenarios --env ./environments/ci.yaml
```

#### Running many scenarios

- **A folder runs everything inside it**, including sub-folders. Add `--no-recursive` to look only at the folder itself.
- **Several arguments** work too (`clrsig run a.yaml b.yaml ./more`); a scenario named twice runs once. Scenarios run one after another in path order.
- **Other files are skipped, not run.** Environment, request and spec files in the same folder are not scenarios; they are listed in a note, never counted as failures. A file you name directly is always treated as a scenario.
- **Nothing runs if anything is broken.** All scenarios are read first. If one cannot be read or parsed, the command stops with exit code `2` and names the file, before a single request is sent. A folder with no scenarios is also an error.
- **One combined report and one exit code.** The text report shows each scenario and then `Run PASSED 2/3 scenarios passed …`. `junit` has one test suite per scenario, `html` one section per scenario, and `json` a `scenarios` list. With `--coverage`, coverage is combined per spec, and `--workspace` records every scenario's run.
- **`--fail-fast`** stops after the first scenario that fails; the rest are listed as not run.
- The options `--env`, `--spec`, `--coverage`, `--workspace` and `--timeout` apply to every scenario. A scenario's own `specFile:` is still relative to that scenario file.
- **One file** behaves exactly as before: the same report and the same exit codes.

| Flag | Default | Description |
|---|---|---|
| `--env`, `-e` | (none) | Path to an environment file (YAML or JSON). |
| `--format`, `-f` | `text` | Output format: `text`, `json`, `junit` or `html` — see [Output formats](#output-formats). |
| `--output`, `-o` | (stdout) | Write the report to a file; parent directories are created. |
| `--spec`, `-s` | (none) | OpenAPI spec file or URL. Overrides the scenario's `specFile`. A relative path is relative to your current directory (a `specFile:` inside the scenario is relative to the scenario file). |
| `--coverage` | off | Report which spec operations the scenario exercised (needs a spec). |
| `--workspace`, `-w` | (none) | Accumulate coverage into this workspace, so it appears on the Coverage page. |
| `--timeout` | `0` | Global step timeout in milliseconds; overrides per-step values. `0` uses the per-step value. |
| `--fail-fast` | off | With several scenarios, stop after the first one that fails. |
| `--name` | all | Run only the scenarios whose file name (without extension) or title matches, such as `"login*"`; `*` and `?` are wildcards, case is ignored, repeatable. Matching nothing fails the run (exit 2). |
| `--no-recursive` | off | With a folder, only run the scenarios directly inside it, not in its sub-folders. |
| `--var` | (none) | `name=value`, repeatable: set or override one environment variable for this run only. Put secrets in environment variables, not here (command lines are visible to other processes). |
| `--report` | (none) | `format=file`, repeatable: also write a report in another format from the same run. See [Several reports from one run](#several-reports-from-one-run). |
| `--show-extracted` | off | Show extracted values whose names look secret. See [Secrets in reports](#secrets-in-reports). |

### Client certificates (mutual TLS)

For APIs that require a client certificate, every command that sends requests (`run`, `request`, `conform`, `bundle run`, `mcp`) accepts:

```bash
clrsig run ./scenarios --client-cert client.pem --client-key client.key --ca-cert private-ca.pem
```

or the environment variables `CLRSIG_CLIENT_CERT`, `CLRSIG_CLIENT_KEY` and `CLRSIG_CA_CERT` (a flag wins). Give paths, not contents: in CI, write the certificate from your secret store to a temporary file first. A wrong or half-configured path stops the command before any request is sent (exit 2). The key must be unencrypted PEM.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | All steps passed all assertions (in every scenario, when running several). |
| `1` | One or more assertions failed (in any scenario). |
| `2` | A network, parse, or configuration error occurred. When running several scenarios this includes a scenario that cannot be read (nothing runs) and a folder with no scenarios. |

### Output formats

Report commands choose their format with `--format` (`-f`) and print to the screen unless you give `--output` (`-o`) a file, in which case the folders are created for you. Nothing is written to disk by default, and the exit code never depends on the format.

| Format | Best for | Commands |
|---|---|---|
| `text` (default) | Reading in a terminal or CI log | all report commands |
| `json` | Scripts and other tools | `run`, `conform`, `diff`, `impact`, `validate`, `generate`, `request`, `coverage list`, `coverage quality`, `bundle run` |
| `junit` | CI test dashboards and pull-request annotations (Jenkins, GitHub, GitLab, CircleCI) | `run`, `conform`, `diff`, `bundle run` |
| `html` | A report a person can open in a browser, attach to a ticket or keep as a CI artifact | `run`, `conform`, `diff`, `bundle run` |
| `markdown` | Pull-request comments and the GitHub job summary | `run`, `conform`, `diff`, `bundle run` |
| `github` | GitHub Actions workflow commands: every finding appears on the pull request and in the log, with the check ID in the title and, when the spec is a file in the repository, on the line of the operation (it prints nothing else, ends with one summary notice, and is meant for the screen: it is not accepted as a `--report` file). For `run` and `bundle run`, a failed assertion, an unsent request or a response that breaks the spec is annotated on the line of its step in the scenario or bundle file. For `diff`, each change is annotated on the operation in the new spec (a removed operation on the file): a change at or above `--fail-on` is an error | `conform`, `run`, `bundle run`, `diff` |
| `csv` | Spreadsheets (the Coverage data) | `coverage list`, `coverage quality` (which also take `markdown` and `html`) |

```bash
clrsig run scenarios/user-lifecycle.yaml --env environments/ci.yaml -f junit -o reports/run.xml
clrsig run scenarios/user-lifecycle.yaml --env environments/ci.yaml -f html  -o reports/run.html
clrsig run scenarios --env environments/ci.yaml -f junit -o reports/all.xml   # a whole folder, one report
```

The HTML report is one self-contained file (no external scripts, fonts or images), follows your light or dark system theme, and prints cleanly. It shows the same results as the text report — pass/fail per step, assertions, violations, coverage — but leaves out **extracted variable values**, so a token pulled from a login response does not end up in a file you share. 
The Markdown report uses the same content, with ✅ and ❌ marks and escaped text, so it can be pasted into a pull-request comment or appended to the GitHub job summary:

```bash
clrsig run scenarios --env environments/ci.yaml -f markdown >> "$GITHUB_STEP_SUMMARY"
```

An unknown `--format` is an error and stops the command before anything runs.

**Operation names in `conform` reports.** Every report a person reads, JUnit test names included, writes a path as the spec does (`GET /users/{id}`). In JSON, `path` is the path of the generated request (`/users/{{id}}`) and `specPath` is the spec's (`/users/{id}`), on each operation and each coverage entry; a negative probe's `path` is already the spec's. Baseline files identify an operation by the generated path, so existing baselines keep working.

#### Several reports from one run

`--report format=file` (repeatable) writes extra reports from the **same run**, so you do not send every request twice to get both a JUnit file and an HTML page:

```bash
clrsig run scenarios --env environments/ci.yaml \
  -f markdown -o reports/summary.md \
  --report junit=reports/all.xml --report html=reports/all.html
```

`--format` and `--output` still decide what goes to the screen or to one file; each `--report` adds a file (folders are created). A malformed value, an unknown format, or the same file used twice is reported before the run starts. Available on `run`, `conform`, `diff` and `bundle run`.

#### Secrets in reports

Reports are meant to be shared, so they never contain credentials:

- the value of any environment variable marked `secret: true` is replaced by `***` wherever it would appear (an assertion's actual value, an error message), when it is at least 4 characters long;
- an extracted value whose variable name looks secret (`token`, `password`, `apiKey`, `session`, `cookie`, `authorization`, …) is shown as `***`; other extracted values, such as an `id`, stay visible;
- `--show-extracted` (on `run` and `bundle run`) shows the secret-looking extracted values again, for debugging on your own machine. It never reveals the values of secret environment variables.

### Text output example

```
Scenario: User lifecycle

  PASS  Login  200  43ms
         ✓ status eq 200
         → token = "demo-token-12345"
  PASS  Create user  201  18ms
         ✓ status eq 201
         ✓ jsonpath $.name eq Alice
         → userId = "3"
  PASS  Fetch user  200  11ms
         ✓ status eq 200
         ✓ schema #/components/schemas/User

Spec: none used; responses were checked by your assertions only
PASSED  3 passed, 0 failed, 0 skipped  (5/5 assertions passed)  72ms
```

Two lines you may see under a step:

- `skipped: step 1 (Login) failed and its failPolicy is stop; set failPolicy: continue to run the steps after a failure`. A skipped step always says why: a failed step with `failPolicy: stop`, a step before the start point, a disabled step, or a failed scenario setup.
- `→ [CS-RESP-005] … Why: … Fix: …` under a failed `schema` assertion. It uses the same check IDs, why and fix text as `clrsig conform` (see What We Check), so the failure can be looked up.

### JSON output

Use `--format json` for machine-readable output suitable for CI tooling:

```json
{
  "scenario": "User lifecycle",
  "passed": true,
  "durationMs": 72,
  "steps": [
    {
      "name": "Login",
      "passed": true,
      "statusCode": 200,
      "durationMs": 43,
      "extracted": { "token": "demo-token-12345" },
      "assertions": [
        { "type": "status", "operator": "eq", "expected": "200", "actual": "200", "passed": true }
      ]
    }
  ]
}
```

### `clrsig bundle`

A **bundle** (see [section 7](#importing-a-bundle-environments--scenarios)) can be run, checked, imported and exported from the command line, with the same behaviour as the desktop app.

```bash
# Run every scenario in a bundle, straight from the file — no workspace needed
clrsig bundle run bundle.yaml --env staging

# Check a bundle without running or importing anything
clrsig bundle validate bundle.yaml

# Save its files into a workspace
clrsig bundle import bundle.yaml --workspace ./my-workspace

# Write a workspace as one bundle (secrets become CHANGE_ME)
clrsig bundle export --workspace ./my-workspace -o bundle.yaml
```

**`bundle run`** validates the bundle first; any error stops the run before a single request is sent. It then runs every scenario in order, using the requests, spec and environment from the bundle.

| Option | Meaning |
|---|---|
| `--env <name>` | Which of the bundle's environments to use. Needed only when the bundle has more than one; a single environment is used automatically. |
| `--env-file <file>` | Use an environment file instead — handy in CI, where credentials come from the pipeline rather than the bundle. |
| `--spec <path-or-url>` | Replace the spec of every scenario. |
| `--scenario <title-or-file>` | Run only this scenario. Repeat the option for several. |
| `--format text\|json\|junit\|html` | Report format. `junit` produces one document with a test suite per scenario; `html` one page covering every scenario. |
| `--output <file>` | Write the report to a file. |

Exit codes: `0` every scenario passed, `1` at least one failed, `2` the bundle is invalid or could not be read, or a spec it names cannot be loaded (nothing is sent).

**`bundle validate`** prints errors and warnings with their location and exits `1` if there are errors. **`bundle import`** accepts `--on-conflict rename|skip|overwrite` (default `rename`), `--spec-file` and `--dry-run` to preview the files without writing them.

`bundle export` also accepts `--keep-secrets` to write secret values as they are instead of `CHANGE_ME` — only use it for files that will not be shared.

`clrsig run` also loads the request files that a scenario's `requestRef` points at — looked up next to the scenario, in the `requests/` folder beside its `scenarios/` folder, and in `<workspace>/requests` when `--workspace` is given.

### `clrsig conform`

Runs **every operation declared in an OpenAPI spec** against a live server and validates each response against the spec — no scenario file needed.

```bash
clrsig conform openapi.yaml --base-url http://localhost:8080
clrsig conform openapi.yaml --base-url http://localhost:8080 --env environments/local.yaml --coverage
clrsig conform openapi.yaml --base-url http://localhost:8080 --negative --format junit -o conform.xml
```

| Flag | Description |
|---|---|
| `--base-url`, `-b` | Server to send requests to (overrides the spec's `servers[0]`). |
| `--env`, `-e` | Environment file for variable resolution (for example an auth token). |
| `--tags`, `--paths` | Only run operations with these comma-separated tags, or whose path (as the spec writes it) starts with one of these prefixes, so `/latency/` also selects `/latency/{ms}`. A parameter can be written as in the spec (`/latency/{ms}`) or as in a generated request (`/latency/{{ms}}`); the same applies to `--max-response-time-for`. A filter that matches no operation is an error (exit code 2), not a pass. On Windows Git Bash set `MSYS_NO_PATHCONV=1`, or the shell rewrites an argument that starts with `/`. |
| `--negative` | Also send negative probes: dropped required fields, wrong types, missing auth, missing parameters. A refusal with another `4xx` than expected is a warning, and a `429` leaves the probe not checked. |
| `--explain` | Under each failing operation, say in plain language what the spec expected, what the server sent, why that fails and what to change. Off by default, so existing logs do not change; the JSON (`findings`), HTML, Markdown and JUnit reports always include it. |
| `--list` | **Send nothing to the API.** List every operation with the values its request needs and the ones nothing provides. See "What will a run need?" below. |
| `--read-only` | Send only GET and HEAD requests. POST, PUT, PATCH and DELETE operations (and their negative probes) are skipped and never sent, so the check cannot create, change or delete data. Off by default: without it `conform` sends every operation. |
| `--setup <scenario>` | Run a scenario before the check, usually a login. What its steps extract (a token, an id) is available to the generated requests as `{{name}}`, so secured operations are sent instead of being reported as not sent. It runs against the same environment (a `--base-url` fills `{{baseUrl}}` for it when the environment has none), a `--var` of the same name wins over an extracted value, and if the scenario fails the check does not start (exit code `2`, with the setup's own report). Extracted values are never printed; one named like a credential (`token`, `password`, `apiKey`...) is masked in every report. In the desktop, **Run a scenario first** in Conformance → Options. Extracted values are used exactly as the server sent them: `${NAME}` and `{{name}}` in them are not read. |
| `--changed-against <git-ref>` | Check only the operations that are **new or changed** compared with the spec at that git ref, for pull requests (`origin/main`). It needs git and a local spec file, and in CI a checkout with full history. The comparison is the one `clrsig diff` makes, so a change to a schema several operations share counts for each of them. A pull request that does not touch the API passes with `NOTHING CHECKED`. It follows the spec only: a server fault with no spec change is not seen, so keep a full run on your main branch. With `--baseline`, entries of operations that were not checked are neither known nor fixed, and `--write-baseline` is refused on a run limited by this flag, `--tags` or `--paths`. |
| `--fail-on <level>` | `failure` (the default) or `warning`. Every finding has a severity: a **failure** fails the run (exit code 1), a **warning** is shown (`WARN`, `PASSED with 2 warnings`, a `severity` field in JSON) but does not fail it, a **note** is information. With `--fail-on warning` warnings fail the run too. Today every check is a failure; warning-level checks arrive in later releases. In the desktop, the Conformance page has **Fail on warnings** in Options. |
| `--coverage` | Append a coverage summary. |
| `--fail-fast` | Stop after the first violation or execution error. |
| `--request-timeout` | Per-request timeout in milliseconds (default `10000`). |
| `--max-response-time` | Fail an operation whose response takes longer than this many milliseconds (default: no limit). The response is still compared with the spec, so a slow response with a wrong body reports both. Limits are wall-clock: leave a margin. |
| `--max-response-time-for` | A different limit for some operations, repeatable: `/prefix=ms` for the paths under a prefix, `tag:name=ms` for the operations with a tag, or `"GET /reports/{id}=ms"` for one operation (the whole path). If several match, the operation rule wins, then the longest path prefix, then the strictest of the matching tags. Each wins over `--max-response-time`; `0` turns the limit off. A rule that matches no operation changes nothing, so check its spelling with `--list`. |
| `--format`, `-f` / `--output`, `-o` | `text`, `json`, `junit`, `html` or `markdown`; write the report to a file. |
| `--report` | `format=file`, repeatable: also write a report in another format from the same run. |
| `--var` | `name=value`, repeatable: set or override an environment variable for this run. |
| `--write-baseline` | Record today's violations in a file (YAML, or JSON for a `.json` name) and exit `0`. When no operation got an answer, nothing is written, a file that is there is unchanged, and the exit code is `2`. When only some got none, a warning names them and the file's earlier entries for them are kept. |
| `--baseline` | Accept the violations recorded in that file: only **new** ones fail the run, and fixed ones are reported. |

Exit codes: `0` all operations conformed, `1` violations or execution failures, `2` spec parse or configuration error, or a `--tags` / `--paths` filter that matches no operation. A run that checked nothing (an empty spec, or every operation skipped) is `NOTHING CHECKED` in every report format and in the app, never `PASSED` (releases up to 0.15.0 said so only in the text report). Each report also names the filters that limited the run. In the JSON report, read `outcome` (`passed`, `failed`, `nothing-checked`, `nothing-changed`). With `--baseline`, a run whose only failures are known ones prints `PASSED with N known violations`.

**What a response is checked against.** For every operation the response must match what the spec declares for the status the server answered: the **status** itself (a status the spec does not declare, other than through a `default` response, is a violation), the **Content-Type** (a type the spec does not declare is a violation, and the body is then not compared), every **header** the spec declares (a required header that was not sent, or a header whose value does not fit its type) and the **body** against its schema. Each violation says what is wrong, where it is (the part of the response, such as the header name, the status or the body field, and the matching place in the spec), why it counts as a failure and how to fix it; the screen output shows that explanation with `--explain`, the JSON, HTML, Markdown and JUnit reports always include it. The first problem found is reported: a response with both a header problem and a body problem shows the header problem first, so fix it and run again to see the next. The complete list of what is checked, with an ID, an example and the known gaps for each, is in the **What We Check** tab of this Help panel (menu Help, What We Check). The tab opens on a table of every row: **search** by an ID from a report or by any words (a row must hold them all), pick a **section** such as the known gaps, and open a row to read all of it. **Full document** shows the same list as one text, which Copy and Download give. Versions before this release did not look at declared headers at all, and a response whose operation declared any header could pass with a broken body; if a previously green run now fails, record the current state with `--write-baseline` and let `--baseline` fail only on new violations while you fix them.

**What will a run need?** Before the first run, ask:

```bash
clrsig conform openapi.yaml --list --env environments/local.yaml
```

```
  READY  GET     /health  needs nothing
  MISS   GET     /users/{id}  needs {{id}}  (not sent: no value for {{id}})
  SKIP   DELETE  /users/{id}  needs {{id}}

3 operations  ·  1 ready  ·  1 would not be sent  ·  1 skipped
Values used: id
Missing: id. Add them to the environment, or pass them as overrides (name=value).
```

`READY` would be sent, `MISS` would not (a value is missing, or a `{{$function}}` fails), `SKIP` is left out by `--tags`, `--paths`, `--changed-against` or `--read-only` (its values are shown but not counted as missing). Values are never printed. It uses the same rules as a run, so what it calls `MISS` is what a run reports as not sent. It takes the spec, `--env`, `--var`, `--base-url`, the filters, `--read-only`, `--changed-against`, `--output` and `-f text` or `json` (`json` lists each operation's `needs` and `missing`, and each value with whether it is a credential). Flags that only matter when requests are sent (`--negative`, `--setup`, `--report`, the baseline flags and the like) are refused; when they come from `clrsig.yaml` they are ignored, and a setup scenario is not run, so what it would extract shows as missing. It exits `0` once the spec has been read, whatever is missing, and `2` for a usage error or a filter that matches nothing. Nothing is sent to the API; a spec given as a URL is still downloaded.

**Operations that cannot be sent.** `conform` builds each request from the spec and fills `{{placeholders}}` (path parameters such as `{{id}}`, `{{token}}` for secured operations, body fields such as `{{name}}`) from the environment and `--var`. **For GET and HEAD, a path parameter that neither gives takes the spec's own value** (its example, default or first enum value; from 0.33.0). If the server answers 404 or 410 to that value, the operation is **not checked**: give an id the server has. It still fails the run, as a missing value does. Other methods never use the spec's value, because it could name a real record. If a request still has a placeholder nothing provides, it is **not sent**: sending `/items/{{id}}` would only test how the server handles that literal text, and a declared `404` would then count as a match. The operation is marked `FAIL` with `not sent: no value for {{id}}` and the run exits `1`. The counts line of the text, HTML, Markdown and GitHub output shows such operations as **not sent**, apart from `failed` (the operations that were sent and broke the spec); the part appears only when there is at least one. One line under the report lists every missing name once (add them to the environment, or pass `--var name=value`). A variable that is defined but never used is not an error and is not reported. A value that is defined but **empty** (`value: ""`, or a `${NAME}` whose process variable is set to nothing) also counts as missing **in the path and in credentials** (bearer token, API key, basic user name): `/items/` or an unauthenticated request would not test the operation, so it is not sent, its probes are skipped, and the message says which value is empty. Elsewhere (a query, header, cookie or body value, and a basic password) empty can be meant, so the request is sent with it. This applies to `conform` and the Conformance page; in a scenario every defined value is used as it is. A dynamic value that fails (an unknown `{{$function}}`) blocks the operation the same way.

#### Adopting `conform` on an API that already has violations

Pointing `conform` at a long-lived API often reports many violations at once. Record them, commit the file, and let CI fail only on **new** ones:

```bash
clrsig conform openapi.yaml -b http://localhost:8080 --write-baseline conform-baseline.yaml   # once
clrsig conform openapi.yaml -b http://localhost:8080 --baseline conform-baseline.yaml         # in CI
```

**Formats.** A response (or generated request) value is checked against `format` for `date`, `date-time`, `email`, `uuid`, `ipv4`, `ipv6`, `uri` and `hostname` (base64 `byte` as before); a mismatch is a constraint failure (CS-RESP-007) that names the format and the field. Other formats are accepted as the OpenAPI specification allows. A `uri` needs a scheme, such as `https://`; declare a relative link as `uri-reference`, which is not checked. A spec whose own `example` breaks `email`, `uuid`, `ipv4`, `ipv6`, `uri` or `hostname` still loads (its examples are then not checked).

**`clrsig init`.** In a project folder, `clrsig init --spec specs/openapi.yaml --base-url http://localhost:8080` creates `clrsig.yaml`, `environments/local.yaml`, `environments/ci.yaml` (its token is a `${API_TOKEN}` reference, never a value) and empty `scenarios/`, `requests/` and `specs/` folders, then `clrsig conform` needs no flags. It only creates what is missing: an existing file or folder is kept, so running it again changes nothing, and `--dry-run` writes nothing. It does not fetch a URL given as `--spec` and never touches `.github/`. `clrsig init github-actions` prints a ready workflow (using the spec and environment from `clrsig.yaml`, read-only unless the file says otherwise); `--write` saves it to `.github/workflows/clrsig.yml` and refuses to replace a file that exists. With `--spec` pointing at a local file, the new environment files also list the values the spec's requests take, **as comments** with the operations that use each: remove the `#` from the ones you need and fill them in (credentials are marked `secret: true`, and in `ci.yaml` read from a process variable such as `${API_KEY}`). Until then those operations are reported as not sent. An environment file that already exists is never changed, and a spec given as a URL is not fetched: use `clrsig conform --list` in both cases.

**Project file.** A `clrsig.yaml` at the project root supplies the defaults of the flags that repeat, so `clrsig conform`, `clrsig run` and `clrsig validate` can be run with no arguments. A flag or argument always wins over the file, paths in it are relative to its folder, it never holds secrets, and a command that used it says so on stderr. `--no-config` ignores it and `--config <file>` chooses another. In the desktop app the **Workspace page** has a Project file card (what the file gives, or a suggestion to run `clrsig init` when there is none, and a warning in Needs attention when the file cannot be used), and **Conformance** starts from the file's spec, environment, base URL and options. Only a `clrsig.yaml` in the workspace folder is read, a path outside the workspace is not used, and the page stays read-only until you tick Allow writes whatever `conform.readOnly` says. The keys are listed in the Format Spec. `clrsig config show [conform|run|validate]` lists every setting the file can supply for a command, its value and whether it comes from the file or is the built-in default, so you can see what a command will do when you leave a value out. The CLI Command Builder always writes a command in full and tells you when a project file applies where you run it.

A violation is recorded by the **check** that found it (for example `CS-RESP-005`), the operation and the field, not by the wording of the message, so upgrading clrsig does not turn recorded violations into new ones. A baseline written by clrsig 0.8.9 or earlier (`schemaVersion: "1"`) still works and is flagged as old; run `--write-baseline` once to upgrade it. A baseline in the new format cannot be read by an older clrsig.

The baseline summary (`Baseline: 12 known, 1 new, 3 fixed`, with each new and fixed violation) is printed to stderr, so `--format json` on stdout stays machine-readable. When violations are fixed, run `--write-baseline` again to remove them, so quality can only improve; a regression of a fixed one then fails. A violation is identified by its operation (`GET /users/{id}`), its kind (`request`, `response`, `error`, `probe`) and the field and rule that broke, not by ids or timestamps, so the file does not change between runs. The JUnit/HTML/JSON reports still list every violation; only the exit code follows the baseline. Secrets never appear in the file. An operation that got no answer was not checked, so its recorded violations are counted neither as known nor as fixed.

If some operations or probes get no answer while you record, the baseline is still written (an endpoint may be meant not to answer), the missing answers are recorded as such, **the earlier entries for them are kept**, and a warning in the terminal, or under **Record as baseline** in the app, names them. Record again once everything answers.

### `clrsig diff` and `clrsig impact`

```bash
clrsig diff openapi-v1.yaml openapi-v2.yaml --breaking-only
clrsig diff openapi-v1.yaml openapi-v2.yaml --fail-on warning
clrsig diff openapi.yaml --against origin/main
clrsig impact openapi-v1.yaml openapi-v2.yaml scenarios
```

`diff` classifies every change between two specs as breaking (`ERR`), potentially breaking (`WARN`) or informational (`INFO`); `--format text|json|junit|html|markdown`, `--output` and `--report` are supported.

- **`--fail-on breaking|warning|info`** (default `breaking`) sets how serious a change must be to fail the command: `warning` also fails on potentially breaking changes, `info` on any change at all. The exit code, the JUnit failures and the HTML and Markdown verdict all follow it. It cannot be combined with `--breaking-only`, which hides the changes a stricter level would fail on.
- **`--against <git-ref>`** takes **one** spec file and compares it with its committed version at that ref (for example `origin/main`), read through git. It needs the `git` executable and a repository, and explains what is wrong when git is missing, the file is not in a repository, the ref is unknown (in CI, a shallow clone may need `fetch-depth: 0`), or the file does not exist at that ref.

`impact` goes one step further: it reports which of your **scenario steps** match a breaking change, so you know what will stop passing before the new spec ships. Scenario arguments can be files or folders. It exits `1` when any scenario is affected, and `2` when none is found but a named path, a scenario file or a referenced request could not be read. All three commands exit `2` on a parse error.

### `clrsig generate`, `request` and `validate`

```bash
clrsig generate openapi.yaml --output requests/ [--base-url https://api.example.com] [--dry-run] [--force]
clrsig request requests/health-check.yaml --env environments/local.yaml [--timeout 5000]
clrsig validate scenarios
```

`generate` writes one request file per spec operation. A request body holds the required fields and those the spec gives a value for; when that leaves it empty, every field is listed as `{{name}}` instead (from 0.33.0; Import OpenAPI and Start from a spec do the same), so fill in or delete them before you send. It does not replace a file that exists with other content: nothing is written and it exits `2`; `--force` replaces such files (releases up to 0.13.3 replaced them without asking). The desktop **Import OpenAPI** button never replaces a file either; it gives the new one another name. `request` executes one saved request file and prints the response; one with a `{{name}}` that nothing defines is not sent (exit `1`). `validate` checks scenario files for errors without sending anything (exit `1` for errors, `2` for a file that cannot be read); like `run`, it accepts files and folders (sub-folders included unless `--no-recursive`), skipping files that are not scenarios. All three accept `--format text|json`.

`validate --spec <openapi-file>` checks the spec document itself (scenarios are then optional): an operation without an `operationId` (CS-SPEC-001), a schema whose `required` lists a property it does not declare (CS-SPEC-002) an example or default that does not fit its schema (CS-SPEC-003), and two paths that differ only in a parameter name (CS-SPEC-005). A published spec with these two faults still loads and can be checked against. Errors fail the check, warnings print as notes and fail it only with `--strict`. These are problems in the spec, not the server, so fix them before reading conformance violations; Conformance shows them as **Spec health** as soon as you choose a spec.

**The Spec Report page (from 0.28.5).** **Spec Report** in the left bar, tells what is wrong, doubtful or worth a look in an OpenAPI document; nothing is sent to the API it describes. Say where the spec is: **In this workspace** (also in the page’s sidebar), **Web address** to paste an `https` address, or **File on disk** to pick one with **Choose file…**; then press **Show report** (once the report shows, the form folds into one line with **Show report again** and **Change spec**) (up to 64 MB; no workspace needed). Choosing a spec reads nothing until you press the button (from 0.29.0; before, a chosen spec was read at once). From 0.28.6 the app’s spec lists and **Start from a Spec** take the same size (before: 4 MB and 10 MB), and a list names a spec it leaves out. **Spec report** under the spec on **Conformance**, and beside **Details in Setup** when a scenario that names a spec could not start, open the same page. It shows 100 findings of each check; **Download HTML** or **Download Markdown** holds all. In 0.28.3 and 0.28.4 the report was a window opened by those links.

**Agent Interoperability (experimental).** **Agent Interoperability** in the left bar is about one other agent or service: how it communicates, and whether it does so as expected. It is separate from Contract Validation and Spec Conformance. Its sidebar lists the screens: **Overview** first, then under **Protocols**, which talk to a running server, **REST**, **MCP**, **WebSocket**, **gRPC** and **A2A** (the most common first), then under **Results**, which only show what your last checks found, **Discovery & Capability**, **Schema & Data**, **Identity & Security** and **Lifecycle & Resilience**, then **Invocation & Execution**, which makes calls, and **Agent readiness**, which only reads an OpenAPI spec. Switching keeps what you typed.

**What interoperability covers.** Agent Interoperability is the ability of independent agents and agent-enabled systems to discover one another, establish compatible communication, exchange and interpret information, invoke capabilities, coordinate work, and complete interactions correctly, securely and reliably within agreed technical and policy boundaries. Speaking the same protocol is only the start. Clear Signal tests part of this, and says which part. **A check that passed proves its own statement, under the conditions of the report, and nothing more.**

Agent Interoperability in Clear Signal evaluates an agent through protocol, contract, capability, security and behaviour checks. It helps an engineering team find out whether agents can discover one another, communicate, exchange compatible information and invoke capabilities, and it says what was not tested.

| Domain | Today |
|---|---|
| Protocol | Tested for REST, MCP, WebSocket, gRPC and A2A, not every mode of each |
| Discovery and identity | Partly: discovery; which agent is answering is not verified |
| Capability | Partly: claims are tried; negotiation and fallback are not |
| Contract and schema | Tested, with limits |
| Data and meaning | Partly: shape and format; meaning only as far as your expected results say |
| Authentication and authorization | Authentication partly; authorization is not tested |
| Invocation and execution | Tested for the calls you name |
| Lifecycle and state | Partly: sessions, tasks, ping and close, broken messages |
| Workflows of several agents | Not tested |
| Reliability and resilience | A small part: repeated calls, time limits, broken messages, and whether a limit answer that arrives says when to try again |
| Observability and diagnostics | Not tested |
| Trust, policy and governance | Not tested |

What is tested for each protocol is in the table **Coverage of Agent Interoperability** in What We Check. Each report starts with a **Scope** line: the versions that answered, the headers and certificate sent (names only), and when.

**gRPC.** Give the **Address** as `host:port`. TLS is used unless you tick **No TLS**; your own CA and a client certificate are under **Certificates**. **Check** then looks, one layer after the other, at the host name, the TCP connection, TLS, HTTP/2, whether the address answers as gRPC, and what it offers. It runs nothing of the server's own services. The one exception is a standard question: when the server lists the health service (`grpc.health.v1.Health`), **Check** asks it whether the server is serving. A step that fails says why and how to fix it, and later steps are marked not checked. **Contract (optional):** with `.proto` files or a descriptor set the server is compared with them; without, its own description (reflection) is used when it gives one. A **Token** and any **Other metadata** go to reflection and to a call; they are not saved and not written into a report. Files are read only when you choose them with **Browse…** or they are in the workspace.

**Calling a method** is a button of its own, **Call method**: give `package.Service/Method` (or press **Use** beside a method in the result) and the request as JSON. The method is run for real, and its name does not say whether it changes data. Only methods without streaming can be called. The reply is shown only when you tick **Show the reply**; likely credentials are masked, but it may hold personal data, and a downloaded report then holds it too. **Download Markdown** and **Download JSON** save the report on screen. The same check is `clrsig grpc`; every check is in What We Check.

**Try it on a test server.** `grpcb.in:443` is a public server made for trying gRPC (grpcbin). It is not ours and may be unavailable; do not send it real tokens or data. On the gRPC screen, **Try it on a test server** fills in the examples. By hand: enter `grpcb.in:443`, leave **No TLS** unticked and press **Check**; it answers as gRPC and lists services such as `grpcbin.GRPCBin`. Then call `grpcbin.GRPCBin/DummyUnary` with `{"f_string": "hello"}` (the reply holds `hello`, under the name `fString`, the JSON spelling gRPC uses), or `grpcbin.GRPCBin/SpecificError` with `{"code": 16, "reason": "test"}` to see a call fail with `UNAUTHENTICATED`. Methods that stream are listed but cannot be called yet.

**Overview.** Give the agent once: its **Address** (`https://host/path` or `host:port`), a **Token** if it needs one, and, if you have it, its **OpenAPI spec**. **Run all checks** tries REST, MCP, WebSocket, gRPC and A2A and, with a spec, Agent readiness. Any web server answers HTTP, so **REST** is counted when an OpenAPI spec is found, when JSON is all that answers, or when you tick it under **Must answer**. No tool and no method is called and no message is sent, apart from a gRPC server's standard health question. The answer comes first: a verdict, then the findings with their fixes, then a table with one column for each protocol that is there and one row for each question it answers (can the host be reached, is it encrypted, does it speak the protocol, which versions, access and safety, what it offers, health, does it match what you gave). **Note** marks something worth knowing that is neither a fault nor all well, such as an agent anyone can use. A protocol that does not answer gets no column: it is named under the table after **Not found**, and counts only when you ticked it under **Must answer**. While a check runs, the app says what it is waiting for. **Try it on a test agent** fills in one of three public demo agents, chosen under **Server**; they are not ours, so do not send them real tokens or data. **Open** takes a protocol to its own screen with your address, token and **Headers from environment variables** filled in, where you can call a tool or method; a value typed there stands in for its variable. A client certificate is shown only to the scheme and host you gave, not to another that an agent names. The same check is `clrsig interop`.

**Without TLS (all protocols).** A connection that is not encrypted is a warning, unless the address is on your own computer (`localhost`, `127.0.0.1`), where nothing travels over a network.

**REST (experimental).** Give an `http` or `https` address. The check says whether it is reachable and encrypted, what happens without a token, how the error for a missing path looks, whether it tells how it is built, and whether an OpenAPI spec can be found. Only `GET` and `OPTIONS` are sent. Comparing the server with its spec is **Conformance**, not this. The same check is `clrsig rest check`.

**WebSocket (experimental).** Give a `ws` or `wss` address. The check opens the connection, tries it from a foreign web page, pings it and closes it; **Subprotocol** is offered and has to be agreed. No message is sent until you press **Send message**. The same check is `clrsig ws check`.

**Discovery & Capability (experimental).** Are an agent's claims true? The MCP and A2A checks try them, on any screen that runs those checks; this page shows the answers from your last checks and has no form of its own. **Run again** repeats those checks with what you gave, still calling no tool and sending no message, and the screen that made a result (Overview or a protocol) shows the new one too; **Clear** empties the page. The table says for each capability whether the agent **claims** it and whether it **actually answers**: *No: the claim is false* is a failure (an A2A card claims streaming, push notifications or an extended card, and the agent says it has no such thing), *Yes, though not declared* is something an MCP server offers without saying so, and *Not checked* means the answer did not settle it. Below it are the tools and skills, and what another agent is missing to use them, such as an argument without a type or description. No tool is run and no message is sent: A2A claims are tried by asking about a task that does not exist, or for the agent's own extended card. Whether a tool does what its description says is not checked. **Overview** shows the same as the row **Claims hold**.

**Schema & Data (experimental).** Can another agent build data this one accepts, and read what it sends back? Like Discovery & Capability, the page shows what your last checks found, with **Run again** and **Clear**. It reads the schemas of MCP tools and of the operations in the OpenAPI spec a REST check finds, and lists each field with its type and format. It names schemas that contradict themselves or point nowhere (failures), inputs with several shapes, dates and times with no format or time zone (warnings; judged from the name, so it may be wrong) and whole-number identifiers (note). For A2A, which declares media types only, it names skills that take or give neither plain text nor JSON. gRPC is typed by its contract and is not listed. No tool is run, so whether the data really sent fits the schema is not checked. **Overview** shows the same as the row **Data can be exchanged**, and a saved agent's baseline records the input types, so a changed type or a lost `enum` value is a failure later.

**Identity & Security (experimental).** Can another agent prove who it is, and is everyone else kept out? The page shows, for each protocol you checked, whether the connection is encrypted, whether a credential is needed, what a foreign web page gets, and these:

- **A made-up token.** When a server refuses a caller without a credential, the check sends `Bearer clearsignal-invalid-token` (and the same value in any header you gave). If that gets in, it is a failure. Only `401` or `403` counts as a refusal; any other answer is reported as not checked. The server may log it as a failed sign-in.
- **Sign-in information** that a server points to (`resource_metadata`) is read, and a warning says when another agent cannot use it or PKCE is missing. A URL without HTTPS is read only for a server on your computer.
- **Your own token** is read on your computer only: unsigned and expired are failures; no expiry, a life over a day or no audience are notes. Nothing it says is written to a report.

gRPC is asked only for what reads (reflection and health), so its methods are not tried. This is not a security scan: signatures are not verified, and one identity is not compared with another. **Overview** shows the result as the row **Identity and access**.

**Lifecycle & Resilience (experimental).** Does an agent still behave when a conversation is more than one request and one reply? The page shows what the MCP, WebSocket, gRPC and A2A checks found, and nothing is called to find it:

- **Sessions** (MCP servers that give session IDs): a made-up ID and a session that was closed should both be refused.
- **Tasks** (A2A): cancelling a task that does not exist should say "task not found".
- **A broken message** that nobody can read is sent once; it should be clearly refused, and a normal request afterwards still answered. For gRPC it goes to the health or reflection service only.
- **Ping and close** of a WebSocket.

A server may log the broken message as an attack. Whether an agent really stops working on a cancelled request cannot be seen from outside. **Overview** shows the result as the row **Lifecycle**.

**Invocation & Execution (experimental).** Can another agent call this one and get what it expects? Choose a saved agent and a protocol (MCP, REST, gRPC or A2A), press **List tools** (operations, methods), add a call, give its input as JSON and say what should happen: success (optionally with text the reply must contain) or refusal. An A2A call is a message. **Run calls** makes these calls and no others; **Save calls** keeps them in the agent file (choosing another agent first asks about calls you have not saved), and `clrsig interop --agent agents/orders.yaml --calls` runs them again. Replies are checked against the MCP `outputSchema`, the gRPC contract and the REST spec. A REST path is added to the base path of the OpenAPI spec's first server (to the agent's address when there is no spec), always on the agent's host; a call other than `GET` or `HEAD` needs **This call changes data, and I mean to run it** (and `--allow-writes` on the command line). For MCP and REST, calls that only read, and calls where you tick **also try wrong input**, are repeated with a required argument missing or of the wrong type, which should be refused with a message that names it. An A2A task still at work is followed until the time for a step is up. A server fault (a crash, an internal error) is never a refusal. A check you asked for that cannot be made, such as a field the reply does not have, makes the call **Not checked** rather than **Passed**, and `--calls` then exits 1. **Send it again** repeats a call that succeeded, as a client would after a lost reply, so the agent may do the work twice: name the field that must stay the same (such as `order_id`) to find that out, and tick **Send one Idempotency-Key with both** if the agent should know the two are one. A failure on the second send, or a changed field, is a failure; a refusal of the second send is not. **Cancel its task while it runs** (A2A) asks the agent to answer before the task is done and cancels it: a task that still completes is a failure, and a task that finished first is only asked whether the cancel is refused. Replies are shown and not stored. **Overview** shows the last results for the same address as the row **Calls work**.

**Saved agents (experimental).** With a workspace open, give the agent a name and press **Save agent**: it is written to `agents/<name>.yaml`, the same file `clrsig interop --agent` runs. A typed token is never saved; to keep one out of your hands, add it under **Headers from environment variables** (header `Authorization`, and the name of a variable that holds `Bearer …`). Choose it under **Saved agent** to fill the form; nothing is sent until you press **Run all checks**. After a run, **Save as baseline** records what was found, and later runs list **Changes since the baseline**: a protocol that stopped answering, a dropped version, a tool, skill or method that is gone or asks for more, and access that became open are failures; additions and fixed findings are notes. The baseline changes only when you record it. A file from someone else names which variables are sent and to which address: read it before you run it.

**MCP.** Give the **Address** of the endpoint, such as `https://example.com/mcp`. **Check** looks at the host name, the connection and TLS, whether it speaks MCP and which version, how it treats a request without your credential and one from a foreign web page, and lists its tools, resources and prompts. It calls nothing. Put a token into **Token**; any **Other headers** go below it. Neither is saved or written into a report. **Has it changed?** takes a tool list saved earlier with **Save tool list** and reports tools that are gone or changed. **Call tool** is a button of its own: give the tool's name (or press **Use** beside it) and the arguments as JSON. The tool is run for real, and what a server says about a tool is not proof of what it does. The reply is shown only when you tick **Show the reply**; likely credentials are masked, but it may hold personal data, and a downloaded report then holds it too. Signing in with OAuth is not supported: give a token. The same check is `clrsig mcp check`.

**Try MCP on a test server.** On the MCP screen, **Try it on a test server** lets you choose a **Server** (`https://app.mockmcp.com/servers/fpFnWsRviXla/mcp` or `https://proceptio.com/api/demo/mcp`), fills in calls to it and shows the `clrsig` commands; click a command to copy it. These servers are not ours and may be unavailable; do not send them real tokens or data.

**A2A.** Give the agent’s **Address**: its host, such as `https://agent.example.com`, or the address of its card. **Check** looks at the host name, the connection and TLS, reads the agent card, says which versions it declares and whether the address it names answers as A2A, how access is protected, and lists its skills. It sends no message. Your **Token** and **Other headers** go only to the host you gave, not to another host the card names. **Send message** is a button of its own: a message can make an agent act. The reply is shown only when you tick **Show the reply**. **Try it on a test agent** fills in a test agent that you start yourself from the `api-workbench-sandbox` project. The same check is `clrsig a2a check`.

**Versions.** MCP and A2A have versions that do not work with each other, so a report says which the agent speaks. For MCP each published version is tried, and the report says which clients cannot connect; for A2A the list is what the card declares.

**Test agents on your own computer.** The **Try it** lists on Overview, gRPC, MCP and A2A also offer agents of the `api-workbench-sandbox` project. Start them first (`uv run --group agents python -m agents` there); they listen on your computer only, and the token some ask for is public.

**Agent readiness (experimental, from 0.29.0).** **Agent readiness** under Agent Interoperability says whether an OpenAPI spec is described well enough to offer its operations to AI agents as tools, for MCP and other tool-calling. It is separate from Contract Validation and Spec Conformance: it only reads the spec, sends nothing to the API it describes and uses no language model, so the same spec always gives the same answer. Say where the spec is: **In this workspace**, **Web address** to paste an `https` address, or **File on disk** to pick one with **Choose file…**; then press **Check readiness**: choosing a spec reads nothing until you press it. The verdict is **not ready** with a failure, **needs work** with a warning and **ready as far as a spec can show** with notes only; a spec shows how well an API is *described*, not that the server behaves as described or that an adapter built from it is correct. The findings are grouped by question: can an agent tell the operations apart (Discoverability), build a valid request (Input), read the result and an error (Output), and what can a call change (Safety). A note marked *heuristic* is a judgement from names and shapes and may be wrong. The Safety box gives each operation a class from its method and the words of its path (read-only, changes data, destructive, cannot tell) and lists the operations **a person should confirm** before an agent may call them. The page shows 100 findings of each check; **Download HTML** or **Download Markdown** holds all. A spec that does not load cannot be read: the Spec Report says why. The same report is `clrsig agent-readiness`; every check is in What We Check.

The picture shows the page after **Check readiness** on `specs/shop.yaml`: the verdict, the Safety box, and the first finding opened with why it matters and how to fix it.

![Agent readiness: the verdict, the safety classes and the first finding opened](../../../../docs/images/21-agent-readiness.png)

**Spec report (from 0.28.3).** On the command line, `clrsig validate --spec <spec> --format html` (or `markdown`) writes that page; it takes no scenario files. The result says whether the spec loads and counts the errors and warnings (above the findings for a refused spec, below them otherwise). A spec that is **refused** lists every fault found in one pass (CS-SPEC-006), and each wrong example or default is named, not only the first. Each finding gives the line where the operation, path or component starts, which is not always the line of the faulty field. "In one pass" is not a promise of every fault: a document that cannot be read, or with a `$ref` that cannot be followed, stops at the first, so run it again after correcting. Text output lists 20 findings of each check and counts the rest; `--format json` holds them all, with `check`, `severity`, `where`, `line`, `why` and `fix`, and `loads` for the spec. Exit codes are unchanged. **Possible problems (from 0.28.3):** a component nothing refers to (CS-SPEC-007), a success response without a schema (CS-SPEC-008) and a secured operation without a `401` or `403` (CS-SPEC-009). They **may or may not be errors**, are listed apart (`possible` in JSON), and change neither the verdict nor an exit code, also with `--strict`.

`validate --strict` also reports scenarios that are valid but weak, as warnings that fail the check (exit `1`): a step with no assertions that extracts nothing (it passes whenever the request is answered), and a value a step extracts that no later step uses. With `--env <file>` (or `environment:` in `clrsig.yaml`) it also names a `{{name}}` that nothing defines: not a scenario variable, not extracted by an earlier step and not in the environment. Without `--strict` the command is unchanged. `--format json` gives each file a `warnings` list, and `valid` is false when there are any. It also warns when a scenario's `specFile` does not exist and, with `--env`, about a `${NAME}` in the environment that no process variable sets. The **Workspace page** lists the same findings (without the environment check, which it reports separately) as an information item per weak scenario under Needs attention, with the open-scenario button.

### `clrsig import`

```bash
clrsig import postman collection.json --output requests/
clrsig import insomnia export.json --output requests/ --dry-run
```

Converts a Postman collection (v2.1) or an Insomnia export (v4) into request files, in the same layout the desktop app's **Import** menu uses: `<output>/<collection>/<folders>/<request>.yaml` (default output folder: `requests`). Scripts are not converted: `clrsig import` and the desktop import warn for each request that had a Postman test or pre-request script. It never overwrites: a name that is taken gets `-2`, `-3` … `--dry-run` lists the files that would be written. `--format json` gives the list for scripts. Exit codes: `0` converted, `1` some requests could not be written, `2` the file is unreadable or not a supported export.

### `clrsig coverage`

Reads the same accumulated data the **Coverage** tab shows.

```bash
clrsig coverage list    --workspace .
clrsig coverage quality openapi.yaml --workspace .
clrsig coverage quality openapi.yaml --workspace . -f html -o reports/contracts.html
clrsig coverage reset   openapi.yaml --workspace .
```

`quality` prints the four quality signals from [section 9](#9-coverage--coverage-tracking). Gaps are only reported (exit `0`); with `--fail-on-gaps` it exits `1` when there is a gap **or nothing was recorded** for the spec. A workspace folder that does not exist is an error (exit `2`) in every `coverage` command. Both `list` and `quality` also write `--format csv|markdown|html` (with `--output`); these are the same reports the desktop Coverage **Export** menu produces, because both use the same code.

### `clrsig mcp`

```bash
clrsig mcp
```

Starts a Model Context Protocol server on stdin/stdout, exposing the tools `conform`, `run_scenario`, `diff` and `coverage` so AI agents such as Claude Desktop or Cursor can run Clear Signal for you. It opens no network port.

The `run_scenario` tool checks responses against its `specFile` argument, otherwise the scenario’s own `specFile:`. A spec that cannot be read or parsed is an error and nothing is sent. **Releases up to 0.15.0 could report such a run as passed without checking the spec.**

It serves MCP `2026-07-28` and the older `initialize` handshake (releases up to 0.33.0: only the older one). From 0.26.0 the server has three limits, closed until you open them: files are read only inside one folder (the folder the server started in, or `--root`; a server started in a home folder refuses to start without it); connections go only to this machine and the hosts named with `--allow-host`; `${NAME}` reads only the process variables named with `--allow-env`. (From 0.27.0, replies also start with a notice that quoted values come from the tested server and are data, not instructions, and very long lines and replies are shortened.) **If an agent tests a server on another machine, or uses a token from a variable, add those two flags when you upgrade.** The `conform` tool is **read-only**: only `GET` and `HEAD` are sent, and the other operations show as `SKIP`, not checked. To let it send writes, start the server with `clrsig mcp --allow-writes`; the agent must then also set `allowWrites: true` on the call, and a project file with `conform.readOnly: true` (the one of the folder the server runs in, or beside the spec) still forbids them. `run_scenario` follows the same rule, for a whole scenario: when an enabled step is not `GET` or `HEAD` (a sign-in `POST` too, also through `requestRef`) and writes are not allowed, **nothing is run**, and the reply names those steps. It also looks for the project file beside the scenario. A scenario that only reads runs; asking for writes where they are not allowed is refused. This does not limit `clrsig run` or the app, and it does not make an agent safe: a `GET` can change data, or carry a secret to any address. Through `mcp`, a multipart `file` field attaches a file only from the folder the server started in or the folder of `--config`, never when that folder is as broad as your home folder (up to 0.20.0: any file); a file in those folders can still be sent anywhere. Up to 0.19.0 `run_scenario` sent whatever the scenario said. Releases up to 0.13.4 sent every operation through `conform`, writes included.

### `clrsig telemetry`

```bash
clrsig telemetry status
clrsig telemetry enable
clrsig telemetry disable
```

Usage telemetry is **off by default**. When on, `run`, `conform` and `bundle run` send the command name, result, duration and the number of steps and assertions, with a random identifier of the installation, the `clrsig` version, operating system, processor type and time. No request URLs, headers or bodies are sent; your IP address reaches the server, as with any request. The desktop app has the same switch in Settings; the app itself sends nothing.

---

## 11. CI/CD integration

The CLI is the natural integration point for pipelines. Build it as part of your workflow, run your scenarios, and act on the exit code.

### The Clear Signal GitHub Action

The quickest route needs no Go toolchain — use the published Action:

```yaml
- uses: fuvito/api-workbench@v0.33.0
  with:
    command: conform
    spec: openapi.yaml
    base-url: http://localhost:8080
    format: junit
    output: test-results/conform.xml
```

### Building the CLI yourself

```yaml
name: Spec Conformance

on:
  push:
    branches: [main]
  pull_request:

jobs:
  api-checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7

      - uses: actions/setup-go@v7
        with:
          go-version: "1.26"

      - name: Build Clear Signal CLI
        run: go build -o clrsig ./apps/cli

      - name: Run the scenarios
        env:
          API_BASE_URL: ${{ secrets.API_BASE_URL }}
          API_TOKEN: ${{ secrets.API_TOKEN }}
        run: |
          ./clrsig run ./scenarios/user-lifecycle.yaml \
            --env ./environments/ci.yaml \
            --format json > results.json

      - name: Upload results
        if: always()
        uses: actions/upload-artifact@v7
        with:
          name: scenario-results
          path: results.json
```

### CI environment file

Create `environments/ci.yaml` (committed — no secrets):

```yaml
schemaVersion: "1"
name: ci

variables:
  - name: baseUrl
    value: "${API_BASE_URL}"

  - name: apiToken
    value: "${API_TOKEN}"
    secret: true
```

Secrets are injected from environment variables at runtime. No secrets appear in committed files.

---

## 12. Settings

Open via **Settings** at the bottom of the Activity Rail (the icon bar on the far left of the window), or **View → Settings…**. It is a page in its own tab, so you can switch to a request and back while you edit; **Cancel** discards what you changed and undoes the preview; closing the tab or the workspace with unsaved changes asks first.

![The Settings page](../../../../docs/images/09-settings.png)

The settings are in five groups, listed in the side panel: **Appearance**, **Left bar**, **Network**, **Dev servers** and **Privacy**. Choose a group to see its settings; the page opens on the group you used last, and a small dot beside a group (or a setting) means it differs from the default (a group's dot follows the saved settings; a setting's dot follows what you are editing). **Save** saves every group and **Cancel** discards every group; moving between groups changes nothing by itself. If Save finds a problem (a proxy address that is not an address, a port that is out of range or in use), it opens the group that has it. The table below follows the groups.

| Setting | Description |
|---|---|
| **Theme** | Light or dark. Light the first time the app runs. Applied immediately; reverts if you cancel. |
| **Font size** | Scales all text in the editor and response viewer (10–20 px; the default is 14). |
| **Show on the left bar** | Which of Requests, Scenarios, Conformance, Coverage, Spec Report, Agent Interoperability and CLI Command Builder are on the Activity Rail itself; the others are in its **More** (⋯) menu, so every page stays one menu away. By default all but the CLI Command Builder are on the bar. Four buttons tick the boxes for you: **Default**, **Requests only**, **Contract Validation** (Requests, Scenarios, Coverage) and **Spec Conformance** (Requests, Conformance, Coverage). Workspace, Settings and Help are always shown. |
| **Default timeout** | Request timeout in milliseconds (applies when the per-request timeout is 0). |
| **Proxy URL** | HTTP/HTTPS proxy for all outbound requests (e.g. `http://proxy:8080`). Leave empty to use the system proxy. |
| **TLS skip verify** | Disable certificate verification. Use only for local development with self-signed certificates. |
| **Client certificate file**, **Client key file** | Mutual TLS: the PEM certificate and private key sent to servers that require a client certificate. Only the file *paths* are stored (a `${NAME}` reference is expanded when a request is sent); the key must not be password-protected. Both are needed together. |
| **CA certificate file** | A PEM file of extra certificate authorities to trust (added to the system ones), for servers signed by a private CA. |
| **Usage telemetry** | Off by default. Same switch as `clrsig telemetry enable`; see [`clrsig telemetry`](#clrsig-telemetry) for what is sent. |

Changes preview immediately. Click **Save** to persist; **Cancel** reverts to the last saved values.

Settings are stored in `~/.clrsig/settings.json`.

---

## 13. File format reference

All project files are human-readable YAML (or JSON equivalents). Every file carries a `schemaVersion` field — the current version is `"1"`.

### Request file

```yaml
schemaVersion: "1"
title: Get user by ID

method: GET
url: "{{baseUrl}}/users/{{userId}}"

headers:
  - name: Accept
    value: application/json

queryParams:
  - name: include
    value: orders

auth:
  type: bearer
  token: "{{apiToken}}"

timeout: 10s   # omit to use the global default
```

### Environment file

```yaml
schemaVersion: "1"
name: local

variables:
  - name: baseUrl
    value: http://localhost:8080

  - name: userId
    value: "1"

  - name: apiToken
    value: "${API_TOKEN}"
    secret: true
```

### Authentication types

```yaml
# Bearer token
auth:
  type: bearer
  token: "{{apiToken}}"

# Basic authentication
auth:
  type: basic
  username: admin
  password: "{{adminPassword}}"

# API key — in a header
auth:
  type: apikey
  key: X-API-Key
  value: "{{apiKey}}"
  location: header

# API key — as a query parameter
auth:
  type: apikey
  key: api_key
  value: "{{apiKey}}"
  location: query
```

### Scenario file

See [Section 8](#8-scenarios-and-contract-validation) for the full scenario format.

---

## 14. Creating files with AI assistance

The Help panel (the `?` icon at the bottom of the Activity Rail, or the **Help** menu) has five tabs:

| Tab | What it is |
|---|---|
| **User Guide** | This guide. |
| **Format Spec** | The complete file format specification, including the bundle format. **Copy Format Spec** and **Download** put it on your clipboard or save it as a Markdown file. |
| **Example Scenario** | A complete, runnable scenario that uses every feature of the format, with its environment and a reusable request. It runs against the built-in Demo Server. **Copy scenario** and **Download** give you just the scenario YAML. |
| **AI Prompt** | Instructions for an AI assistant that turns an OpenAPI or Swagger document into a ready-to-import bundle. **Copy AI Prompt** gives you the instructions, starting with links to this release’s format spec and example scenario on GitHub. **Download** saves one file with the instructions and both documents, for an assistant that cannot open web pages. |
| **What We Check** | Every failure, warning and "not checked" outcome Clear Signal reports, and the failures it cannot catch. Search the table by ID or by any word, or read it as a document. **Copy** and **Download** give you the list. |

### Generating tests from an OpenAPI document

1. Open the **AI Prompt** tab.
2. Click **Copy AI Prompt** and paste it into a new conversation in ChatGPT, Claude, Gemini or any other assistant. The assistant opens the two linked documents first. If it cannot (no web access), it is told to ask you for them: click **Download** and attach the saved file to the chat.
3. Give the assistant your API: paste the OpenAPI/Swagger document, or give it a URL to the document. (If the assistant cannot open web pages it will ask you to paste the document.)
4. Answer its few questions — which environments you want, how authentication works, whether tests may create and delete data, and what to focus on. It then proposes a list of scenarios; reply `go` to generate them.
5. The assistant replies with **one code block**: a bundle containing an environment, optional reusable requests and several scenarios, followed by notes on what to fill in.
6. Copy the code block and import it with **File → Import → Bundle (environments + scenarios)…** ([section 7](#importing-a-bundle-environments--scenarios)).
7. Select the new environment and fill in its placeholder values (base URL, credentials, and so on), then run the scenarios.

### What the assistant is told to do

- Read the spec and summarise it, then ask at most five questions with sensible defaults.
- Write scenarios only from what the document defines — it must not invent endpoints, fields or operation IDs.
- Derive assertions from the spec: declared status codes, required response fields, and `schema` checks by `operationId`.
- Chain steps with extracted values (for example a login token or a created ID), and clean up any data a scenario creates.
- Keep real secrets out of the file: credentials are placeholders marked `secret: true`.
- Check its own output against a checklist before sending it.

### Tips

- If the OpenAPI document is OpenAPI 3.x and you gave a URL, the bundle binds scenarios to it, and every response is also validated against the spec. If you pasted the document instead, save it to a file and enter its path in the **Spec file** box of the import dialog.
- Swagger 2.0 documents work for generating requests and assertions, but cannot be bound for schema validation.
- Import problems are reported with their location. Paste them back to the assistant and ask it to fix exactly those.
- Run the generated scenarios against a test environment first; they create and delete data.
- For several environments (dev, staging, production), tell the assistant up front. It generates one environment per target with identical variable names so the same scenarios run against each.

---

## 15. Keyboard shortcuts

| Shortcut | Action |
|---|---|
| **Enter** (URL field focused) | Send the current request |
| **Ctrl+Enter** | Send the current request (works from the URL bar and most input fields; blocked only inside multiline text areas so you can type newlines in the body) |
| **Ctrl+N** | New request tab |
| **Ctrl+W** | Close the current tab |
| **Ctrl+S** | Save the current request or scenario |
| **Ctrl+Shift+S** | Save all dirty tabs |
| **Ctrl+Tab** | Switch to the next tab |
| **Ctrl+Shift+Tab** | Switch to the previous tab |
| **Ctrl+1** – **Ctrl+9** | Switch directly to tab N |
| **← / →** (tab bar focused) | Navigate between tabs with the arrow keys |
| **Delete / Backspace** (tab bar focused) | Close the focused tab |
| **Ctrl+B** | Toggle sidebar open/closed |
| **Ctrl+P** | Quick open — fuzzy-search all requests and scenarios |
| **Ctrl+F** | Search in the response body (when response panel is focused) |

---

## 16. Troubleshooting

**Examples to try:** in the Demo Server’s workspace, `scenarios/5-troubleshooting/` and `requests/9-troubleshooting/` fail on purpose to show each explanation of a failed request. For a timeout on the request screen, use `6-misc/Timeout Request`.

### Upgrading to 0.21.0

No project file format, report format or exit code changed, and `clrsig` commands are unchanged. The app adds columns to its run history in `~/.clrsig/` and creates a key file there, `history.key`.

| If | Now | What to do |
|---|---|---|
| You read **Last results** on the Workspace page | There is one line for each environment, and a pass in one does not replace a failure in another ([which run counts](#which-run-counts)) | Run a scenario again from the first step in the environment where it failed |
| You have runs from an earlier release | They show as **Environment not recorded** until the scenario has a run from the first step in any environment; then they are only in the run log. That run may use another environment than an old failure | Check the run log for old failures you still care about, and run those scenarios in the same environment as before |
| A run sends nothing | The run log now shows it as **Not run** | Nothing |
| You go back to 0.20.2 or earlier | It shows **Not run** entries as failed runs | Nothing is lost; upgrade again to read them correctly |

### Upgrading to 0.20.2

No file format version, report format or exit code changed. `clrsig run` is unchanged.

| If | Now | What to do |
|---|---|---|
| In the app, the environment you choose for a scenario **cannot be parsed** | **Nothing is sent.** Before, the run used the workspace’s active environment without saying so | Fix the file or choose another environment. Run again any scenario that passed while the file was broken: it may have run against another system |
| You open an **older row** in the Run Log | It shows a summary. Before, it could show a newer run’s steps | Nothing. Rows of results saved by earlier versions show a summary too |

### Upgrading to 0.20.1

No file format version, report format or exit code changed. This affects only **`clrsig mcp`**; `clrsig run` and the app attach files as before.

| If | Now | What to do |
|---|---|---|
| An agent runs a step that attaches a file from **outside** the folder the server started in (and outside the folder of `--config`) | The request is **not sent** and the step fails | Move the file into the project, or start the server with `--config /path/to/project/clrsig.yaml` |
| Your agent app starts the server in your **home folder**, a folder that contains it or the top of a drive | **No file** is attached from it | Add `--config` with the project’s `clrsig.yaml` to the server’s `args` |
| You ran an agent through an earlier release with access to files you cannot afford to lose | It could have sent them | Replace the secrets in files that account could read, if you did not trust what the agent was given |

### Upgrading to 0.20.0

No file format version, report format or exit code changed. This affects only AI agents that use **`clrsig mcp`**; `clrsig run`, `bundle run` and the app run scenarios as before.

| If | Now | What to do |
|---|---|---|
| An agent runs a scenario with a step that is **not `GET` or `HEAD`**, a sign-in `POST` included | **Nothing is sent**, and the reply names those steps | If the agent may change that server’s data, add `--allow-writes` to the server’s `args`. The agent must also set `allowWrites: true` |
| Such a scenario belongs to a project with **`conform.readOnly: true`** | It cannot run through MCP | Run it with `clrsig run`, or remove the setting if writes are acceptable |
| Your server **already starts with `--allow-writes`** | The flag now covers `run_scenario` too: an agent that asks can run scenarios that write | Remove the flag if you meant it for neither |

### Upgrading to 0.19.0

No file format version and no exit code of `run`, `bundle run` or `conform` changed.

| If | Now | What to do |
|---|---|---|
| You run **`clrsig validate`** on a scenario whose `specFile:` is a file that does not exist | It is **not valid** and the command exits `1`, also without `--strict`. `run` already refused such a scenario | Fix the path or remove `specFile:` |
| A tool reads the **JUnit** report of a run without a spec | The suite has a `spec` property that says no spec was used. No test case changed | Allow for the property |
| A tool reads the **JSON** report of a run | It has a new field, `specUsed` | Nothing, unless it refuses unknown fields |
| You compare **text, Markdown, HTML or GitHub** output | A run without a spec has a line or count that says so | Nothing |

### Upgrading to 0.18.0

No file format version and no report format changed. Runs that passed can now fail.

| If | Now | What to do |
|---|---|---|
| A request uses a value built on a `${NAME}` that is **not set** | It is **not sent**. The step, operation or request fails and names the variable, and the exit code is `1` | Set the variable (in CI, check the secret’s name) or give the value with `--var`. If you want the text itself, write `$${NAME}` in the environment value |
| You used **`conform --setup`**, or **Run a scenario first** in the app | What the setup scenario extracts is used exactly as the server sent it: `${NAME}` and `{{name}}` in it are not read | **Security:** in 0.9.1 to 0.17.0 a server you checked this way could be sent your process variables and environment values. If you ran it against a server you do not fully trust, replace the secrets that were in that process environment and in the selected environment |

### Upgrading to 0.17.0

No file format version changed, and no exit code changed.

| If | Now | What to do |
|---|---|---|
| A CI step reads the **JUnit** report of `run` or `bundle run`, and a scenario sends nothing | The report has a case `nothing checked` with an **error**, although the command still exits `0`. A pipeline that fails on JUnit errors now fails | Enable a step, or remove the scenario from the run |
| A script reads the **JSON** report of `run` or `bundle run` | `passed` is `false` when nothing was checked. New fields: `reportVersion`, `clrsigVersion`, `outcome`, `counts`, and per step `spec` and `explanation`. With several scenarios, those that checked nothing are not counted as passed | Gate on `outcome` (`passed`, `failed`, `nothing-checked`) |
| You use the **desktop app** with a scenario whose spec cannot be loaded | It is not run | Fix the `specFile:`, or remove it |
| A script reads the text of **`coverage quality`** | The closing line counts operations with gaps, each once | Prefer `--format json`, whose fields did not change |

### Upgrading to 0.16.1

These fix false passes, so runs that passed can now fail.

**The command line:** `clrsig run` and `clrsig bundle run` now stop, **before sending anything**, with exit code `2` when a spec they are told to use cannot be loaded (`--spec` or `specFile:`; a missing file, an address that does not answer, or a document that does not parse, such as a spec split across files). Until now they printed a warning, ran without the check and could pass. Fix the path or the spec, or remove it if you do not want responses checked. In 0.16.1 the desktop app still ran such a scenario and showed the spec error beside the result; later releases do not run it.

**The GitHub Action.** You get its fix only by moving to the `v0.16.1` tag or a later one.

| If your step | Now | What to do |
|---|---|---|
| has `command: run` and a `spec:` input | Every response is compared with that spec, which **replaces** the `specFile:` of each scenario. Until now the input was ignored, so a step that passed can fail | Check the new failures: earlier passes did not compare with this spec. To keep each scenario’s own spec, remove `spec:` |
| has `command: conform` and `max-response-time-for:` | The limits are applied, so a slow operation can fail | Adjust the limits |
| has `command: run` and `max-response-time-for:` | The step no longer fails with `unknown flag`. The input does nothing with `run` | Use a `duration` assertion in the scenario |


### Upgrading to 0.16.0

No file format version changed. These fix results that looked better than they were, so check them first:

| If | Now | What to do |
|---|---|---|
| A CI step reads the **JUnit** report, and a `conform` run checks nothing (`--read-only` on a spec with only writes, or a spec with no operations) | The report has a case `nothing checked` with an **error**, although the command still exits `0`. A pipeline that fails on JUnit errors now fails | Fix the filters or the spec, or drop the step. A pull request that changed no operation (`--changed-against`) is not failed |
| A script reads the `conform` **JSON** report | `passed` is `false` when nothing was checked. New fields come first: `reportVersion`, `clrsigVersion`, `outcome`, `filters`, `counts` | Read `outcome` (`passed`, `failed`, `nothing-checked`, `nothing-changed`). For `nothing-changed`, `passed` stays `true` |
| You publish the **HTML or Markdown** report | A run that checked nothing says `NOTHING CHECKED`. An unanswered negative probe is a failure, and a run whose violations are all in the baseline says `PASSED with N known violations` | Nothing, unless something reads the verdict text |
| An AI agent runs scenarios with **`clrsig mcp`** | `run_scenario` checks the scenario’s own `specFile:` and loads `requestRef` requests, so a run that passed can fail. A spec that cannot be read is an error | **Do not trust earlier passes from this tool:** run those scenarios again |


No file format version changed. Some runs that passed can now fail, so check these first:

| If | Now | What to do |
|---|---|---|
| A request, scenario or environment file has a key the format does not have, such as a misspelling | The file is refused, with the spelling probably meant | Correct the key. Start a key of your own with `x-`. |
| A response or example declared as `format: uri` or `hostname` does not fit it, such as a relative link declared `uri` | It is a violation | Fix the value, or declare `uri-reference` in the spec. |
| You use `conform --negative --fail-on warning` | A refusal that may be for another reason, and a rate-limited probe, fail the run | See CS-PROBE-007 and CS-PROBE-008 in What We Check. |

A `clrsig.yaml` that uses a response-time rule for a tag or an operation is refused by releases before this one.

**If you saved a scenario from the visual editor in 0.14.1 or earlier**, compare it with your version control: the save could drop `x-` keys, an assertion’s `name`, and a step request’s `title` and `timeout`, and could write a list or object under `expected` as text.

### Upgrading to 0.14.0 or later

**Use 0.14.1, not 0.14.0.** When a scenario named its spec with a `../` path and another file existed at that path as read from the workspace folder, 0.14.0 could move older coverage to that other spec. 0.14.1 does not move it back. If `clrsig coverage list` shows the full path of a file outside your workspace that your tests did not mean: put back your copy of `.clrsig-coverage` from before the upgrade, before running 0.14.1 on it; or, without a copy, run `clrsig coverage reset <that full path> --workspace <folder>`, which removes that entry with its older results.

No file format changed, and you do not have to convert anything. Some things that used to pass now stop, so check these after you upgrade, in your pipelines first:

| If | Now | What to do |
|---|---|---|
| A step runs `coverage quality --fail-on-gaps` before anything was recorded | It fails | Record coverage in the same job, or keep the workspace folder between jobs. |
| A `coverage` command names a workspace folder that does not exist | Exit `2` | Correct the name, or create the folder. |
| A request, scenario or environment file says a `schemaVersion` other than `"1"` | It is refused | Correct it to `"1"`. A file with no version is still read. |
| A request uses a `{{name}}` that nothing defines (`clrsig request`, the request editor, Run folder) | Not sent | Give the value. Text that must go out with `{{` `}}` can no longer be sent this way. |
| A secret still holds the `CHANGE_ME` of a bundle export | It has no value, and a request that uses it is not sent | Put the real value in the environment, or use `--var`. |
| A scenario uses an HTTP method that does not exist, or `validate` cannot read a file | `validate` reports it; an unreadable file is exit `2` | Correct the file or the path. |
| A job counted on `coverage quality -f csv`, `markdown` or `html` failing on gaps | It exits `0` | Add `--fail-on-gaps`. |

**Coverage you have recorded.** Spec files are now named by their path from the workspace root. Each older entry is renamed the first time it is read, when its spec can be told for certain; otherwise it is kept under its old name. **Do not go back to 0.13.5 or earlier on the same workspace:** it does not find renamed entries and starts new ones. If a CI system caches the workspace, pin one version for that cache. To be able to go back, copy the workspace's `.clrsig-coverage` folder before you upgrade.

### The app on Linux

The Linux downloads are a `.deb` package (Ubuntu 22.04 or newer, Debian), a `.tar.gz` for other distributions, and the plain executable named `clrsig`. They need the GTK 3 and WebKitGTK 4.1 libraries; the `.deb` installs them for you.

- **`.deb`:** `sudo apt install ./clear-signal_<version>_amd64.deb` (keep the `./`). The app is **Clear Signal** in the application launcher, or `clear-signal` in a terminal; `clrsig` is the command-line program. `sudo apt remove clear-signal` removes both.
- **`.tar.gz`:** unpack it and run `sh install.sh`. It installs for you only, under `~/.local`, without `sudo`; `sh uninstall.sh` removes exactly that. It tells you if a library is missing (on Ubuntu or Debian: `sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0`) and if `~/.local/bin` is not on your `PATH`.
- **Plain executable:** `chmod +x clrsig`, then run it; install the libraries above first.
- **Check the download** against the `.sha256` file next to it: `echo "$(cat FILE.sha256)  FILE" | sha256sum -c -`. From v0.28.9 each file also has a `.sigstore.json` signature next to it: `cosign verify-blob --bundle FILE.sigstore.json --certificate-identity-regexp '^https://github.com/fuvito/api-workbench/\.github/workflows/release\.yml@refs/tags/v' --certificate-oidc-issuer https://token.actions.githubusercontent.com FILE` prints `Verified OK` when this project's release workflow built the file. There is no APT repository, so `apt upgrade` does not update the app: download each new `.deb`.
- Ubuntu 20.04 and older cannot install the `.deb`: they have no WebKitGTK 4.1.

### The app does not open after `wails dev`

- Ensure a C compiler (`gcc`) is installed and on your PATH.
- On Windows, confirm WebView2 is installed (it ships with Windows 10 and 11; on older systems it may need a separate install from the Microsoft website).
- Check the terminal for Go compilation errors — a syntax error in any Go file prevents the app from starting.

### TypeScript binding errors after editing Go types

The `wailsjs/` directory is generated by Wails (`models.ts` and `runtime/` are gitignored; the per-service `go/main/*.js` and `*.d.ts` files are committed). If you change a Go struct that is bound to Wails, stale TypeScript types may cause compilation errors. Restart `wails dev` to regenerate the bindings.

### `wails build` fails with "no matching versions for query"

This happens when the Wails binding generator runs outside the Go workspace context. The `replace` directive in `apps/desktop/wails/go.mod` normally handles this. If you see the error, verify the directive is present:

```
replace github.com/fuvito/api-workbench/packages/core => ../../../packages/core
```

### `wails dev` shows a blank screen

The frontend may have failed to compile. Check the terminal for Vite or TypeScript errors. The most common cause is a stale `wailsjs/` directory — restart `wails dev`.

### `Dev server request rejected: Host "wails.localhost" is not an allowed host`

The Wails devserver (port 34115) allows only `localhost`, IP literals, and its own bind host; the WebView requests `wails.localhost`. Set `WAILS_DEV_ALLOWED_HOSTS=wails.localhost` in the shell before `wails dev` (or persist it with `setx WAILS_DEV_ALLOWED_HOSTS wails.localhost` on Windows, then open a new terminal).

### Go tests fail in CI but pass locally

The executor tests use `httptest.NewServer` and require a free port. No external network access is required; all tests run against `localhost`. If the CI runner restricts networking, the tests will fail — ensure the runner allows loopback connections.

### `not sent: no value for {{variable}}`

The variable is not defined in the active environment. Check that an environment is chosen beside **Send** or **Run**, then open the environment editor (pencil icon) and confirm the name matches exactly, including case. A secret that still holds `CHANGE_ME` after a bundle import counts as not defined.

### The workspace sidebar is empty after opening a workspace

The workspace root must contain a `requests/` directory. If you opened a folder that has request files at the top level (not in `requests/`), create a `requests/` subdirectory and move the files there.
