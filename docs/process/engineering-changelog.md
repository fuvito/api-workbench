# Engineering changelog

Dated entries for every significant change to Clear Signal, oldest first; add new entries at the end. Each says what changed and why, and names the tests that guard it. Entries up to 2026-11-24 were kept in section 10 of `CLAUDE.md`, which now only points here so the file every working session loads stays about the rules.

User-facing release notes are in the About dialog (`AboutDialog.tsx`) and on the GitHub Releases; design decisions are in `docs/enhancements/`.

### 2026-11-03
- CLAUDE.md created from `docs/product/Project.md` and `docs/product/Product Requirements, Architecture & Implementation Roadmap.md`.
- Project is at pre-implementation stage; no code exists yet.
- Engineering foundation (Phase 0) is the active work target.
- Clarified primary product identity: API contract validation and spec conformance testing platform first; full workbench second.
- Moved cross-platform OS credential store (Keychain / Windows Credential Manager / libsecret) to post-MVP scope. MVP uses env-var references for secrets.
- Locked canonical terminology: use "API Contract Validation" and "Spec Conformance Testing" throughout. Never use "contract testing" alone (Pact connotations).

### 2026-11-03 — Task 1: Monorepo + Go Workspace (Phase 0)
- Created full monorepo directory structure under `apps/`, `packages/core/`, `examples/`, `scripts/`.
- Initialized Go modules: `packages/core`, `apps/cli`, `apps/desktop/wails` (all `go 1.26`).
- Created `go.work` workspace tying all three modules together; `go.work.sum` excluded from git.
- Created root `package.json` and `pnpm-workspace.yaml` (workspace: `apps/desktop/frontend`).
- Installed Wails CLI v2.17.1 (ready for Task 2).
- Added `packages/core/doc.go` and `packages/core/core_test.go` smoke test (`TestCoreSanity` passes).
- Added `apps/cli/main.go` stub.
- Created `.github/workflows/ci.yml`: core tests → CLI build → desktop build on push/PR to main.
- Updated `.gitignore`: removed `go.work` exclusion (committed); added `node_modules/`, `dist/`, `build/bin/`.
- All modules build clean; core test passes.

### 2026-11-03 — Task 2: Wails + React application (Phase 0)
- Installed Wails v2.17.1 CLI; added Wails v2 as Go dependency to `apps/desktop/wails`.
- Created `apps/desktop/wails/main.go` (Wails app entry, `//go:embed all:frontend/dist`) and `app.go` (App struct + startup hook).
- Created `apps/desktop/wails/wails.json` with `frontend:dir: "../frontend"` pointing to the pnpm workspace frontend.
- Created Vite 8 + React 19 + TypeScript 7 app in `apps/desktop/frontend` via `create-vite --template react-ts`.
- Installed Tailwind CSS v4 (`@tailwindcss/vite` plugin — no config file needed).
- Installed `clsx`, `tailwind-merge`, `lucide-react`; wrote `components.json` for shadcn/ui.
- Wrote `src/lib/utils.ts` (cn utility), `src/index.css` (Tailwind + dark theme tokens), `src/App.tsx` (3-panel shell: sidebar / request editor / response viewer).
- Configured `vite.config.ts`: `outDir: '../wails/frontend/dist'` so Go embed works; `@` path alias.
- Added `apps/desktop/wails/frontend/dist/` to `.gitignore` (build artifact).
- Updated CI: desktop job now builds frontend first, then `go build` the Wails module.
- Frontend builds clean (177ms); `go build ./...` on desktop module succeeds.

### 2026-11-03 — Task 3: Domain models (Phase 0)
- Created `packages/core/domain/` with 8 files covering the full domain model.
- `request.go` — `HTTPMethod` (7 consts + `IsValid()`), `Header`, `QueryParam`, `BodyType` (5 consts), `RequestBody`, `Request` (with `Validate()`).
- `auth.go` — `AuthType` (none/bearer/basic/apikey), `APIKeyLocation`, `BearerAuth`, `BasicAuth`, `APIKeyAuth`, `Auth`.
- `response.go` — `Response` with `IsSuccess()` and `BodyString()`.
- `assertion.go` — `AssertionType` (status/header/jsonpath/**schema**), `Operator` (6 ops), `Assertion`, `AssertionResult`. Schema assertion type is first-class for API Contract Validation.
- `variable.go` — `Variable`, `ExtractionSource` (jsonpath/header/status), `Extraction`.
- `environment.go` — `Environment` + `EnvironmentVariable` (with `Secret` flag for redaction), `NewEnvironment()`, `Lookup()`. Defines `CurrentSchemaVersion = "1"`.
- `collection.go` — `Collection`, `CollectionItem`, `Folder`.
- `scenario.go` — `Scenario`, `ScenarioStep`, `FailPolicy` (stop/continue/skip), `RetryPolicy`.
- `workspace.go` — `Workspace` marker type, `NewWorkspace()`.
- `domain_test.go` — 6 tests; all pass.

### 2026-11-03 — Task 4: HTTP executor + variable resolver (Phase 0)
- `packages/core/executor/executor.go` — `Executor` struct; `Execute(ctx, req)` → `(*Response, error)`. Per-request timeout via `context.WithTimeout`; falls back to `Options.DefaultTimeout` (30s). Response body capped at 50 MB. `applyAuth` handles Bearer, Basic, APIKey (header + query). Content-Type set automatically from `BodyType` when not explicitly provided.
- `packages/core/executor/executor_test.go` — 13 tests against `httptest.NewServer`: all methods, JSON body, query params, all 3 auth types, timeout, context cancellation, response size, invalid request. All pass against real local HTTP servers (no mocks).
- `packages/core/variables/resolver.go` — `Resolver` with `Interpolate(string)` and `InterpolateRequest(*Request) *Request`. Env variables loaded at construction; runtime variables (`Set`) override. Unresolved `{{refs}}` left unchanged. Original request never mutated.
- `packages/core/variables/resolver_test.go` — 4 tests including whitespace trimming, runtime override, full request interpolation (URL, headers, query params, Bearer token), nil env. All pass.
- Total: 27 tests passing across core, domain, executor, variables.

### 2026-11-03 — Phase 3: Scenario engine + CLI

- **`packages/core/assertions/evaluator.go`** — `Evaluator` with `Evaluate(Assertion, Response) AssertionResult` and `EvaluateAll`. Supports: status (eq/ne/gt/lt with numeric coercion), header (case-insensitive, all 6 operators), jsonpath (PaesslerAG/jsonpath, value-to-string comparison). Schema assertions return "requires Phase 4" message. 13 tests; all pass.
- **`packages/core/scenario/runner.go`** — `Runner` executes all steps sequentially. `StepResult` captures request, response, assertion results, extracted variables, pass/skip/error state. `FailPolicy` semantics: `stop`/`""` (default) skips remaining steps; `continue` keeps going; `skip` skips this step if prev failed. Variable extraction feeds `resolver.Set()` so subsequent steps see extracted values. `Result.Counts()` and `AssertionCounts()` for reporting. 6 tests; all pass.
- **`packages/core/serialization/scenario.go`** — `ScenarioFile`, `StepFile`, `AssertionFile`, `ExtractionFile` DTOs with YAML/JSON tags. `ParseScenario` / `ParseScenarioFile` / `WriteScenario`. Handles inline requests and `requestRef` paths. 3 new tests added to `serialization_test.go` (parse YAML, round-trip, requestRef); all pass.
- **`packages/core/reporting/report.go`** — `Text(result)` (plain ASCII, CI-safe) and `JSON(result) ([]byte, error)`. `assertionLabel` formats human-readable assertion descriptions (`status eq 200`, `header Content-Type contains json`, `jsonpath $.name eq Alice`). `JSONReport` / `JSONStep` / `JSONAssertion` structs for machine-readable output.
- **`apps/cli/main.go`** — Cobra CLI. `clrsig run <scenario-file> [--env <env-file>] [--format text|json]`. Exit code 0 = all pass, 1 = assertion failures, 2 = execution/parse error. Reads scenario and env files, runs via `scenario.Runner`, outputs `reporting.Text` or `reporting.JSON`.
- **`apps/cli/go.mod`** — added `replace github.com/fuvito/api-workbench/packages/core => ../../packages/core`; added `PaesslerAG/jsonpath`, `yaml.v3` as indirect deps.
- **UI: URL param extraction on paste** — pasting a URL containing `?` (e.g. `https://api.example.com/items?page=1&limit=20`) automatically strips the query string from the URL field and merges the extracted params into the Params tab. Same-named existing params are replaced; new ones are appended. No change to typing behavior.
- **Phase 3 acceptance criteria met**: multi-step scenarios run end-to-end; variable extraction propagates between steps; assertions evaluated with 6 operators; scenarios saved/loaded as YAML or JSON; `clrsig run` CLI command with text/JSON output and proper exit codes; 44+ Go tests all pass.

### 2026-11-03 — Phase 2: Workspace + API client

- **`packages/core/serialization`** — new package. `ParseRequest` / `ParseRequestFile` / `WriteRequest` for domain.Request; `ParseEnvironment` / `WriteEnvironment` for domain.Environment. Format detected from file extension (`.yaml`/`.yml`/`.json`). Full round-trip fidelity. 6 tests (YAML parse, JSON parse, file extension detect, request round-trip, environment parse, environment round-trip).
- **`packages/core/go.mod`** — added `gopkg.in/yaml.v3 v3.0.1` and `modernc.org/sqlite v1.61.1`.
- **`apps/desktop/wails/workspace_service.go`** — new Wails-bound service. Methods: `OpenWorkspace` (dialog → sets path), `NewWorkspace` (dialog + creates example structure if empty), `GetWorkspacePath`, `ListRequests` (file tree, skips `environments/` dir), `ListEnvironments` (scans `workspacePath/environments/`), `SelectEnvironment` (loads env, sets active), `GetActiveEnvironment`, `LoadRequest` (parse file → `RequestFileIO`), `SaveRequest` (Wails save dialog → atomic write), `OpenRequest` (Wails open dialog → `RequestFileIO`).
- **Config persistence** — `~/.clrsig/config.json` persists workspace path and active environment path across restarts (atomic write). Loaded on `NewWorkspaceService()` startup; active environment re-loaded from file at startup.
- **Variable interpolation** — `RequestService.Execute` now reads `WorkspaceService.ActiveEnvironment()` and passes it to `variables.NewResolver(env)`. Switching environments in the UI immediately affects variable resolution in the next request.
- **Example workspace** — `NewWorkspace` on an empty directory auto-creates `environments/local.yaml` and `requests/health-check.yaml` as a starting point.
- **UI: sidebar tabs** — `Workspace` and `History` tabs; Workspace tab shows the `WorkspacePanel` component; History tab shows the existing history list.
- **UI: WorkspacePanel** — recursive file tree (`TreeNode` component, expand/collapse directories), Open Workspace and New Workspace buttons when no workspace is set.
- **UI: environment selector** — `<select>` in the top bar; hidden when no workspace has environments; `No environment` option; selecting an env calls `selectEnvironment` on Go side.
- **UI: toolbar buttons** — Open (folder icon, opens file dialog), Save (saves current request via dialog), New (clears editor).
- **`bridge.ts`** — 10 new bridge functions wrapping the workspace service Wails bindings.
- All 37 Go tests pass. Full `wails build` succeeds producing `clrsig.exe`.
- **Phase 2 acceptance criteria met**: collections (file-based), environments (selectable, active env drives variable resolution), request history (Phase 1), restart-safe (config.json persists workspace + env between sessions).

### 2026-11-03 — Phase 1: HTTP execution engine + request editor fully wired

- **UI: Params tab** — `KeyValueEditor` component with checkbox-toggle rows, add/remove, header labels. Enabled params flow into `queryParams` on the outbound request; disabled or nameless rows are skipped.
- **UI: Headers tab** — same `KeyValueEditor` component, bound to `headers`. Passes custom headers to the Go executor.
- **UI: Body tab** — `BodyEditor` component: type selector (none/JSON/raw/form-urlencoded), textarea with per-type placeholder, Format button for JSON that pretty-prints in-place.
- **UI: Auth tab** — `AuthEditor` component: type selector (none/Bearer/Basic/APIKey) with conditional fields for each type. APIKey lets the user choose header vs. query-param injection location.
- Tab badges — tabs show a count badge (Params, Headers) or a dot (Body, Auth) when active, so the user can see at a glance what is configured.
- **History sidebar** — left sidebar now shows the last 100 requests (most recent first) with method badge, URL, status code, and duration. Clicking an entry pre-fills the method and URL in the request editor.
- **History state management** — `App` loads history on mount via `useEffect` and refreshes after every request via `useCallback`+`refreshHistory`.
- **`packages/core/history`** — new package. `Store` wraps a SQLite database (`modernc.org/sqlite` v1.61.1, pure Go). `Open(path)` → `migrate()` → `Record(...)` → `Recent(limit)` → `Close()`. Auth tokens and request bodies are **never written** to protect secrets. 4 tests: record + recent, limit, empty store, `DefaultPath` directory creation.
- **`history.DefaultPath()`** — resolves to `~/.clrsig/history.db`; creates the directory if absent.
- **`RequestService.GetHistory()`** — new Wails-bound method returning `[]HistoryEntryIO`; maps `history.Entry` to JSON-serializable struct.
- **`RequestService.recordHistory()`** — private helper called on every successful execution; silently skips on error so a broken history DB never blocks requests.
- **`app.shutdown`** hook added → calls `requestService.close()` → closes SQLite connection cleanly.
- **`bridge.ts`** — `AuthPayload` exported as a named type; `getHistory()` added, wraps `WailsGetHistory`.
- **`src/types.ts`** — new file: `KVPair`, `BodyState`/`BodyType`, `AuthState`/`AuthType` discriminated union.
- Wails build regenerates bindings with `GetHistory` and produces clean `clrsig.exe`.
- All 31 Go tests pass (`core`, `domain`, `executor`, `history`, `variables`).
- **Phase 1 acceptance criteria met**: all 7 HTTP methods work, custom params/headers/body/auth flow end-to-end through the UI, response status and duration displayed, executor tested against local mock servers (13 tests).

### 2026-11-03 — Task 5: React ↔ Go executor wired (Phase 0 complete)
- `apps/desktop/wails/request_service.go` — `RequestService` struct with `Execute(RequestInput) ResponseOutput`. Input/output types use JSON tags and are Wails-serializable. Maps domain types in both directions; network errors returned in `ResponseOutput.Error` (not Go error) so the UI always receives a consistent type.
- Updated `app.go` — `App` holds `RequestService`; app context propagated to service on `startup`.
- Updated `main.go` — `app.requestService` bound to Wails alongside `app`.
- Added `replace github.com/fuvito/api-workbench/packages/core => ../../../packages/core` to `apps/desktop/wails/go.mod` — required because Wails's binding generator runs in a temp directory outside the Go workspace and cannot see `go.work`.
- `wails build` runs successfully: generates TypeScript bindings → builds React → compiles Go → produces `build/bin/clrsig.exe`.
- Generated `wailsjs/` added to `.gitignore` (regenerated by `wails build` / `wails dev`).
- `src/lib/bridge.ts` — typed wrapper around Wails-generated bindings using plain interfaces (`RequestPayload`, `ResponseData`). Isolates the `as any` cast in one place; avoids Wails class types at call sites.
- Updated `tsconfig.app.json` — `erasableSyntaxOnly: false` (Wails-generated `models.ts` uses `namespace`, which TypeScript 7 otherwise rejects). Added `@wailsjs` path alias.
- Updated `vite.config.ts` — `@wailsjs` resolve alias pointing to `wailsjs/` directory.
- `src/App.tsx` — fully wired: method selector, URL input (Enter key submits), Send button → `executeRequest` → response panel (status badge, duration, size, pretty-printed JSON body, headers table, error state, loading state).
- **Phase 0 acceptance criteria met**: desktop app builds and launches; Go core callable from UI through Wails IPC; CI workflow validates core tests, CLI build, and desktop build. Run `wails dev` from `apps/desktop/wails/` to launch the full app.

### 2026-11-03 — Phase 4: OpenAPI integration

- **`packages/core/openapi/parser.go`** — `Spec` wraps `openapi3.T` from `github.com/getkin/kin-openapi v0.152.0`. `ParseBytes(data, format)` and `ParseFile(path)` for YAML/JSON input. `Info()` returns title + version. `GeneratedRequest` carries `domain.Request` plus `OperationID`, `Summary`, `Tags`. `GenerateRequests(s, baseURL)` iterates all paths/operations, substitutes `{{paramName}}` path placeholders, adds query params, sets `Authorization: Bearer {{token}}` hint for secured operations, and generates a JSON body stub for POST/PUT/PATCH with a schema body.
- **`packages/core/openapi/validator.go`** — `ValidateResponse(s, operationID, resp)` and `ValidateResponseByPath(s, method, path, statusCode, resp)` return `[]ValidationError`. Uses `kin-openapi` `ResponseValidationInput` pipeline. Schema assertions in `assertions/evaluator.go` now call this directly.
- **`packages/core/openapi/openapi_test.go`** — 9 tests all passing: parse valid/invalid spec, generate count, baseURL injection, path params, JSON body stub, response pass, response fail (missing field), unknown operation.
- **`packages/core/assertions/evaluator.go`** — schema assertion case now fully implemented via `openapi.ParseBytes` + `openapi.ValidateResponse`.
- **`examples/server/main.go`** — standalone Go HTTP server (users CRUD, login, protected, health). Pre-seeded with Alice (id=1) and Bob (id=2); `nextID=3`. Auth: POST `/auth/login` with `admin`/`secret` returns `demo-token-12345`. `examples/server/go.mod` created; `go.work` updated.
- **`examples/server/openapi.yaml`** — OpenAPI 3.0.3 spec with 8 operations and full response schemas.
- **`examples/scenarios/user-lifecycle.yaml`** — 4-step scenario (Login → Create user → Fetch user → Delete user); all 9 assertions verified against the example server.
- **`apps/desktop/wails/openapi_service.go`** — `OpenAPIService` with `ImportOpenAPISpec(baseURL)` (file dialog) and `ImportOpenAPISpecFromPath(path, baseURL)`. Saves one YAML request file per operation under `workspace/requests/<spec-title>/`. Sanitises directory and file names.
- **`apps/desktop/wails/helpers.go`** — shared `atomicWrite(path, data)` helper used by workspace, settings, and OpenAPI services.
- **UI: Import OpenAPI button** — `WorkspacePanel` gains an ⇡ button (shown when workspace is open); calls `importOpenAPISpec`; shows spinner while importing; reloads workspace tree on completion.
- **`bridge.ts`** — `ImportedRequest`, `ImportResult` types; `importOpenAPISpec` and `importOpenAPISpecFromPath` functions.
- All Go tests pass. `wails build` succeeds.
- **Phase 4 acceptance criteria met**: import OpenAPI spec from file, generate request files for all operations with path-param placeholders and body stubs, validate responses against schema, schema assertions wired into the assertion evaluator.

### 2026-11-03 — Phase 5: Public MVP

- **API timing breakdown** — `domain.Timing` struct (`DNSMs`, `ConnectMs`, `TLSMs`, `TTFBMs`, `TransferMs`, `TotalMs()`). `executor.go` attaches `net/http/httptrace.ClientTrace` to the request context; timestamps captured at DNS start/done, connect done, TLS done, first-byte, body read complete. `TimingIO` added to `ResponseOutput` in Wails service. `TimingBar` React component renders a 5-segment stacked bar (DNS=purple, Connect=blue, TLS=yellow, TTFB=emerald, Transfer=cyan) in the response panel.
- **TLS skip-verify and proxy support** — `executor.Options` gains `ProxyURL string` and `TLSSkipVerify bool`. `New()` builds an `http.Transport` with `crypto/tls.Config{InsecureSkipVerify: ...}` and `http.ProxyFromEnvironment` / `url.Parse` proxy. `RebuildExecutor()` on `RequestService` re-creates the transport when settings change.
- **Settings** — `domain.Settings` (`Theme`, `FontSize`, `DefaultTimeoutMs`, `ProxyURL`, `TLSSkipVerify`), `DefaultSettings()`. `SettingsService` persists to `~/.clrsig/settings.json` via `atomicWrite`; `load()` fills zero values with defaults; `onSave func()` callback triggers executor rebuild. `GetSettings`, `SaveSettings`, `ResetSettings` Wails-bound methods. `app.go` wires `ss.onSave = rs.RebuildExecutor`.
- **Settings UI** — `SettingsPanel` React component: modal overlay, Appearance section (theme select, font-size range), Network section (timeout, proxy URL, TLS skip checkbox). Gear icon in top bar → `setShowSettings(true)`. Settings loaded on mount via `getSettings()`.
- **Theme + font-size** — `applySettings(s)` sets `--font-size-code` CSS variable and toggles `document.documentElement.classList` between `dark` and `light`. `:root.light` block in `index.css` overrides all colour tokens for the light theme.
- **CI** — `.github/workflows/ci.yml` updated to `go test -v`.
- **Release workflow** — `.github/workflows/release.yml` triggers on `v*` tags. Four jobs: `release-windows` (windows-latest, `wails build -platform windows/amd64`), `release-macos` (macos-latest, arm64 + amd64), `release-linux` (ubuntu-latest, installs `libgtk-3-dev libwebkit2gtk-4.0-dev`), `cli-binaries` (matrix: win/mac/linux × amd64 + darwin/arm64). Final `publish` job downloads all artifacts and creates a GitHub Release via `softprops/action-gh-release@v2`; pre-release flag set automatically for tags containing `-`.
- **Phase 5 / MVP acceptance criteria met**: developer can import an OpenAPI spec, execute generated requests with timing breakdown, configure app settings (theme, font size, timeout, proxy, TLS), create and run multi-step scenarios through the desktop app and CLI, and ship cross-platform binaries via GitHub Actions on tag push.

### 2026-11-14 — Format spec + AI prompt (Help menu)

- **`apps/desktop/wails/help/format-spec.md`** — new canonical YAML format specification covering request, scenario, and environment file formats; assertion and extraction references; variable syntax; file naming conventions.
- **`help_service.go`** — added `GetFormatSpec()` and `GetAIPrompt()`. `GetAIPrompt()` returns a complete system prompt (4-step workflow: discovery survey → generate → self-verify → deliver; 8 best-practice rules; a 15-point verification checklist) followed by the full spec.
- **`HelpPanel.tsx`** — refactored to tabbed layout: **User Guide** | **Format Spec**. Format Spec tab has a "Copy AI Prompt" button (clipboard, 2 s flash) and a one-line hint explaining the AI workflow.
- **`CLAUDE.md` Section 8** — added rule: any serialization field change must update `format-spec.md` in the same commit.

### 2026-11-14 — Scenario narrative layer (label + notes)

- **Domain**: `ScenarioStep.Title` → `Label`, `ScenarioStep.Description` → `Notes`. Scenario-level `Title`/`Description` unchanged.
- **Serialization**: YAML/JSON step fields renamed `title`→`label`, `description`→`notes`. Existing files using `title:` on steps must be migrated.
- **Reporting + runner + validate**: all references updated; validation error messages updated to "step label is required" / "duplicate step label".
- **Wails service**: `StepDetailIO` and `StepResultIO` updated (`label`/`notes` JSON tags); new scenario starter YAML uses `label:`.
- **Frontend**: `StepDetail.label`/`notes`, `StepResult.label`; `ScenarioStepList` shows `notes` as a secondary italic line under the label; step editor uses "Step label" / "Notes (optional)" placeholders; `scenario-yaml.ts` serializes `label:`/`notes:`.
- **Templates + examples**: all 11 scenario template files and `examples/scenarios/user-lifecycle.yaml` migrated to `label:`/`notes:` with example notes added.

### 2026-11-16 — Bundle import (single-file AI output)

- **Format:** a *bundle* is one YAML/JSON document with `environments`, `requests` and `scenarios`, each item using the existing file format plus a `file` name; optional top-level `specFile` default. Decoded strictly (unknown fields are errors). Documented in `format-spec.md` ("Bundle File").
- **Core:** `serialization.ParseBundle` (strict decode) and the new `packages/core/bundle` package (`ParseText` tolerates ``` fences/BOM, `Validate` with located errors and warnings, `Prepare` resolves skip/overwrite/rename conflicts and rewrites `requestRef`s, `Plan.Write` writes atomically).
- **Desktop:** `BundleService` (`PickBundleFile`, `PreviewBundle`, `ImportBundle`) and `BundleImportDialog` under File → Import → Bundle.
- **Export:** File → Export → Bundle writes the whole workspace as one bundle (`bundle.Export`, `serialization.WriteBundle`): requestRefs become bundle names, a spec shared by all scenarios is hoisted, secret values are redacted to `CHANGE_ME`. Round-trip tested (export → import into a fresh workspace).
- **CLI:** `clrsig bundle run|validate|import|export`. `run` executes every scenario straight from the file (`bundle.Materialize` inlines bundle requests; `--env`, `--env-file`, `--spec`, `--scenario`, text/json/junit output; exit 0/1/2), `import`/`export` mirror the desktop dialogs. Shared helpers: `scenario.ResolveRequestRefs` (also fixes `clrsig run` ignoring `requestRef`), `reporting.JUnitMulti`, CLI `specLoader`.
- **Backlog:** a "copy CLI command" button in the desktop dialogs; honour step `retry`/`timeoutMs` in the runner; `bundle run --workspace` coverage accumulation.
- **Help:** the Help panel (wider) has four tabs — User Guide, Format Spec, Example Scenario, AI Prompt — each with Copy and Download (native save dialog) buttons. The Example Scenario is a runnable sample verified against the demo server by a Go test.
- **AI prompt:** `help/ai-prompt.md` holds the instructions (phased workflow, bundle-writing rules, self-check, sample bundle). `HelpService.GetAIPrompt()` assembles instructions + format spec + example scenario at copy time; the old hard-coded Go prompt is removed. A Go test imports and runs the prompt's sample bundle against the demo server.
- **Docs:** format spec corrected to match the code (request `timeout` not `timeoutMs`, `multipart`, `validateSpec`, `retry`/step `timeoutMs` noted as not applied, assertion `name`); user guide sections 7 and 14 updated.

### 2026-11-17 — README: Contracts page

- **README:** new "The Contracts page" section (per-spec cards, operation table, four quality signals, export, how to enable, `clrsig coverage` CLI) and Contracts images in the Screenshots gallery.
- **Screenshots:** `docs/images/10-12-contracts-*.png` (dark) and `*-light.png`, generated by `apps/desktop/e2e/tests/frontend/screenshots-contracts.spec.ts` (`pnpm test -- --grep @screenshot-contracts`). The e2e mock bridge now serves `ListAccumulatedCoverage` / `GetAccumulatedCoverage` / `ResetAccumulatedCoverage`.

### 2026-11-17 — HTML report format

- **Core:** `reporting.HTML`, `HTMLMulti`, `ConformHTML` (optional coverage and negative-probe sections) and `DiffHTML` in `packages/core/reporting/html.go`. One shared document model rendered with `html/template` (all untrusted text escaped); output is a single self-contained file with inline CSS, light/dark theme and print styles. Extracted variable values are deliberately omitted.
- **CLI:** `--format html` for `run`, `conform`, `diff` and `bundle run`; opt-in like `junit`, exit codes unchanged. The Action's `format` input description lists it.
- **Docs:** new "Output formats" section in the user guide (CLI usage); format table in `README-DEVELOPER.md`; one-line mention in `README.md`.
- **Fix:** `--spec` on `run`, `bundle run` and `bundle validate` is now resolved relative to the current directory (it was resolved against the scenario/bundle folder, so `--spec openapi.yaml` silently skipped schema validation and coverage with only a warning). A `specFile:` written inside a scenario or bundle is still relative to that file. The coverage key is unchanged: it stays the path as typed on the command line.

### 2026-11-17 — CLI Command Builder, phase 1 (design: `docs/enhancements/2026-11-17-cli-command-builder.md`)

- **Core:** `packages/core/clispec` (catalog of `run`, `conform`, `diff`: typed inputs, plain-language help, requirements, outputs, exit codes) and `packages/core/clibuild` (`Build` → argv, bash/PowerShell/cmd renderings, messages, needed environment variables, suggested report names, explanation; `DefaultRunFrom`, `SuggestOutput`, `Slug`). Paths are written relative to a run-from folder (default: repository root); files are opened with the same parsers as the CLI. Nothing is executed.
- **Anti-drift:** `TestCatalogMatchesCobra` compares the catalog with the cobra tree in both directions; `TestBuilderCommandsRun` runs builder output through the real command tree for every report format.
- **Desktop:** `CliBuilderService` (catalog, workspace file discovery, build, pickers), `CliBuilderTab` page (singleton `cli` page tab; Activity Rail terminal button; "Get CLI command" button on the scenario header), `isPageTab` helper for page-tab kinds.
- **Formats:** `format` and `output` are offered (text, json, junit, html) with a suggested `reports/<command>-<name>.<ext>`, overwrite/new-folder notes and a warning when html/junit would be printed to the screen.
- **Docs/images:** user guide section "The CLI Command Builder"; `docs/images/13-cli-builder-command*.png` and `14-cli-builder-problems*.png` (generated by `screenshots-cli-builder.spec.ts`).
- **Test debt cleared:** the four Playwright "Run All" tests (stale since Run All results moved from the sidebar to the Runner tab) now assert on the Run Results tab; the whole frontend e2e project passes (135 tests).
- **Not yet (later phases):** "Test it here" (run the command from the desktop), shipping the CLI with the app, `bundle run`/`impact`/`coverage`/`generate`/`request`/`validate`, Docker and GitHub Action targets, multi-step pipeline snippets.

### 2026-11-17 — Run scenarios from folders (design: `docs/enhancements/2026-11-17-run-scenarios-from-folders.md`)

- **CLI:** `clrsig run <file-or-folder>...` runs one or many scenarios. A folder is searched recursively (`--no-recursive` to opt out); `--fail-fast` stops after the first failing scenario. All scenarios are parsed before any request is sent (unreadable file or empty folder → exit 2); one combined report and one exit code for several scenarios; a single file is unchanged. `run` moved to `apps/cli/run.go` (load → execute → report).
- **Core:** `scenario.Discover` (files taken as given; scanned files need a top-level `steps` key, others are skipped and listed; hidden folders and `node_modules` skipped; de-duplicated, sorted). `reporting.MergeCoverage`, `CoverageText`, `TextMulti`, `JSONMulti`; `HTMLMulti` accepts coverage. `TextWithCoverage` and `JSONWithCoverage` now share those helpers (output unchanged).
- **Builder:** `run`'s input is "Scenario or folder" (`clispec.KindPath`) with `--fail-fast` and `--no-recursive`; `clibuild` previews what the CLI will find (count, skipped files, each broken scenario), the service lists workspace scenario folders, the page has separate "browse file" and "browse folder" buttons.
- **Docs:** user guide (CLI usage "Running many scenarios", builder, output formats), `README-DEVELOPER.md`, Action input description.

### 2026-11-17 — CI and parity batch (design: `docs/enhancements/2026-11-17-ci-and-parity-batch.md`)

- **Fix — `${NAME}` in environment files was never expanded** (documented in the guide and `CLAUDE.md` §7, absent in code). `variables.NewResolver` now expands it from the process environment when a run starts (never at parse/save time, so secrets are not written to disk); `$${NAME}` is literal; unset references are left as written and `run`, `conform`, `request` and `bundle run` warn once per variable.
- **Redaction (behaviour change):** secret environment values are replaced by `***` in every report (text, json, junit, html, markdown); extracted values whose names look secret (`token`, `password`, `apiKey`, `session`, …) are masked; `--show-extracted` (run, bundle run) shows those again but never secret environment values. Extracted values are now listed in name order. `scenario.Result` gains `Secrets` and `RevealExtracted`.
- **CLI:** `--report format=file` (repeatable) on run, conform, diff, bundle run; `--var name=value` (repeatable) on run, conform, bundle run; `--format markdown`; unknown `--format` is an error before anything runs; `diff --fail-on breaking|warning|info` and `diff --against <git-ref>`; `validate` and `impact` accept folders (`--no-recursive`); `clrsig import postman|insomnia`; `coverage list|quality --format csv|markdown|html --output`. `diff` moved to `diff.go`; shared report planning in `reports.go`.
- **Core:** `reporting.Markdown*`, `Contracts*` renderers (CSV, Markdown, HTML; HTML escapes all text), `openapi.FailOn`, `importer.Save` (shared by the CLI and the desktop import), `clispec.Input.Repeatable`.
- **Desktop:** the Contracts export builds nothing in the frontend any more (`ScenarioService.ExportCoverageReport` renders with the same Go code as the CLI); Run Results tab gets **Export report** (`ExportRunReport`: html, junit, json, markdown, text). "Run folder" already existed.
- **Catalog:** `fail-on` is offered in the builder; `report`, `var` and `against` are in the catalog as deferred (repeatable or single-positional modes the builder cannot express yet).


### 2026-11-17 — Dynamic values and scenario variables, phase 1 (design: `docs/enhancements/2026-11-17-dynamic-values.md`)

- **Syntax:** `{{$function arg key=value}}` next to `{{variable}}`. Functions: `$guid`/`$uuid`, `$randomString/Alpha/Hex/Choice`, `$randomInt/Float/Bool`, `$timestamp/$timestampMs/$isoTimestamp`, `$date/$datetime/$time` (offsets, `format=`, `tz=`). Evaluated by the Go core (`packages/core/variables`: `Engine`, `Check`, `ResolveEnvironment`).
- **Scenario `variables:`** (additive optional field, `schemaVersion` stays "1"; older clrsig rejects bundles containing it): generated once per scenario run, in order, may use functions, environment values and earlier variables; `secret: true` masks in reports.
- **Scopes:** extracted > scenario variables > environment. Environment values with functions are generated once per command (CLI) and shared by all scenarios; inline calls are generated at every occurrence.
- **Assertions:** `expected` (strings), `path` and `name` are now interpolated (previously never were).
- **Seed:** `clrsig run|bundle run --seed N` or `CLRSIG_SEED`; each scenario gets its own stream derived from the seed and its path, so values do not depend on run order. Reports show the seed (text, json, junit property, html, markdown) only when random values were used, plus generated scenario variables.
- **Validation:** unknown function, bad arguments/offsets/time zones, duplicate, self-referencing or out-of-order variables are errors in `clrsig validate`, bundle import and before `clrsig run` sends anything; a scenario that fails to start reports a setup error.
- **Importer:** Postman `$randomUUID`, `$randomBoolean`, `$randomAlphaNumeric` etc. are mapped; unsupported names are left as written and reported as warnings (stderr).
- **Desktop:** scenario `variables` survive visual-editor saves; editing UI, autocomplete and showing the seed in run results are phase 3. The desktop generates environment functions per scenario run.
- **Docs:** format spec, user guide. **Not yet:** `--seed` for `conform`, builder UI for `seed` beyond the catalog entry.

### 2026-11-17 — Dynamic values, phase 2

- **`$calc <expression>`:** own evaluator in `variables/calc.go` (numbers, bare variable names, `+ - * / %`, parentheses, `round floor ceil abs min max`); integers stay integers, floats trimmed, errors for division by zero, unknown or non-numeric variables; `validate` checks syntax without values. No dependency, cannot call anything else.
- **Fake data:** `$randomEmail`, `$randomFirstName`, `$randomLastName`, `$randomFullName`, `$randomPhone`, `$randomWord` from a small embedded set, following the seed. Postman names are mapped by the importer.

### 2026-11-17 — Dynamic values, phase 3 (desktop) and AI prompt

- **Function catalog from the core:** `variables.Functions()` (name, usage, description, example; a test checks every function is documented and its example validates) served by `ScenarioService.ListDynamicFunctions`; the frontend loads it once at startup (`lib/dynamicFunctions.ts`).
- **Autocomplete:** the existing `{{` suggestions (URL field, key/value editors, variable values) now also list `$` functions with their description and insert a working example.
- **Variables section** in the scenario editor (name, value with autocomplete, secret lock, add/remove); saved through the existing YAML serializer.
- **Run result:** `ScenarioResultIO` carries `seed` (only when random values were used), generated `variables` (secret values masked) and the setup error; the scenario view shows them with the `clrsig run --seed N` replay command.
- **AI prompt** now teaches scenario variables, dynamic functions and interpolated assertions (guard test updated).
- Playwright: 2 new tests; the 5 `smoke` tests still need a live `wails dev` server.


### 2026-11-17 — Postman gap review items A–E (design: `docs/enhancements/2026-11-17-postman-gap-review.md`)

- **B — redirect control:** request `followRedirects: false` returns a 3xx as it is (default unchanged); request files, scenario step requests, bundles, desktop request editor ("No redirects") and step editor. Finding (not changed): the response validator treats an undeclared status code as "nothing to validate".
- **A — `retry` and `timeoutMs` are real:** the runner applies step `timeoutMs` (overrides the request timeout) and `retry` (total attempts; re-sent after a network error or 5xx only, never after a failed assertion; max 10 attempts, delay up to 60 s, validated). `StepResult.Attempts` is shown in text, JSON, HTML, Markdown and the desktop; the "not applied" warnings and docs are gone.
- **D — OAuth2:** the client-credentials scenario pattern is documented (user guide, AI prompt) and covered by an end-to-end CLI test; no dedicated auth type.
- **E — client certificates (mTLS):** `executor.TLSFiles` (cert, key, extra CA; paths only, `${NAME}` expanded at run time); Settings panel fields; `--client-cert`, `--client-key`, `--ca-cert` (and `CLRSIG_CLIENT_CERT`, `CLRSIG_CLIENT_KEY`, `CLRSIG_CA_CERT`) on every CLI command that sends requests, validated before anything is sent. Encrypted private keys are not supported.
- **C — conform baseline (backlog 11):** `conform --write-baseline <file>` records violations, `--baseline <file>` fails only on new ones and reports fixed ones. New versioned file format (`schemaVersion: "1"`, documented in `format-spec.md`); violation identity = operation + kind + detail; no timestamps (stable diffs); secrets redacted; summary on stderr so machine formats stay pure.

### 2026-11-17 — Demo workspace: dynamic values

- `demo_workspace/scenarios/4-dynamic-values/` (unique-users, function-playground, calculations, dates-and-offsets), `requests/8-dynamic-values/echo-dynamic.yaml`, and a `runId` environment function in `environments/local.yaml`. A Go test runs every scenario five times (each run generates different values) and sends the request twice to check the values differ.

### 2026-11-17 — Scenario steps show the request and the response

- `StepResultIO` carries the request as sent (`requestMethod`, `requestUrl` with query parameters, `requestHeaders`, `requestBody`), built by `exchangeRequest` with credentials masked (sensitive header/parameter names, the auth block, and every secret value). New `StepExchange` component: blue Request and green Response sections (collapsible; response headers closed by default), shown for the selected step in the scenario editor and for each step in the run log.

### 2026-11-18 — Scenarios screen declutter, phase 1 (design: `docs/enhancements/2026-11-18-scenarios-screen-ux.md`)

- **Setup row:** a pinned item at the top of the step list (UI only; not an entry in `steps:`, no format change). **Definition** tab holds description, spec file and variables; **Result** tab holds the specFile warning, seed, generated variables, setup error and full coverage. The scenario bands that used to sit above the step list are gone, and so is the post-run pass/fail bar.
- **Header:** a compact coverage chip (`Coverage 5/8 · 62%`) next to the PASSED/FAILED badge opens Setup's Result tab; a setup error shows as one alert line under the header.
- **Empty scenarios:** a dashed "Start here" row replaces the "No steps yet" text and creates a real first step on click; the bottom "Add step" button shows only when steps exist; Run is disabled with "Add a step to run" (`scenario.Validate` is unchanged). Empty or last-step-removed scenarios select Setup.
- **Selection:** `ScenarioViewer` selection is `'setup' | number | null`; the Setup row is outside the `role="option"` set so arrow keys, scroll-into-view and Alt+Arrow reorder keep working on step indices; ArrowUp from step 1 selects Setup.
- **Tests:** viewer, step-list and Playwright tests updated, new tests for Setup, Start here, Run disabled and the keyboard path. Not yet: the "Add your first request" prompt (template / saved-request shortcuts) and focusing the new step's label, and regenerated scenario screenshots.

### 2026-11-18 — Scenarios screen declutter, phase 2

- **Step pane:** a `Definition | Result` toggle replaces the "Step Editor" label. Result is disabled until the step has a result and shows a status dot and code. After a run that ends on a failed step the pane switches to Result once; starting a run switches back to Definition.
- **Definition** shows a one-line "Last run: FAILED 404 92 ms 1 assertion failed" above the editor, with View result and Run from here. **Result** shows the result strip and `StepExchange` (request headers now start closed, like response headers).
- **Stale results:** editing a step after a run marks its result stale (tab badge, dimmed Result view, note) until the next run or save.
- **Calmer editor:** Headers, Query Params and Extractions are collapsible sections with a count badge; empty ones start closed and offer their add button in the header. The editor card is keyed by step index so each step opens the sections that have content.
- Tests updated and added (pane toggle, auto-switch, stale, editor sections); Playwright adjusted.

### 2026-11-18 — Scenarios screen declutter, phase 3 (partial)

- `RequestSummary` (in `StepExchange.tsx`) is the read-only "request as sent" view with neutral props (`method`, `url`, `headers`, `body`); `StepExchange` uses it for the step Result tab and the run log.
- **Request screen:** `RequestService.Execute` now returns the request as sent in `ResponseOutput` (`requestMethod`, `requestUrl`, `requestHeaders`, `requestBody`), built by the same `exchangeRequest` that masks scenario steps (sensitive header/parameter names, the auth block and every secret environment value). The response viewer gets a **Request** tab (and shows the request under a network error). It is returned to the UI only: history stores no bodies and the response cache writes its own fields, so the sent request is never persisted. Go tests cover masking and the error path.

### 2026-11-18 — Scenarios screen declutter, phase 4

- **Run-from-here warning:** `lib/runFrom.ts` (`missingOnRunFrom`) finds values extracted by steps before the start point and used by a step that still runs (URL, headers, params, body, assertions, extraction paths); scenario variables and names re-extracted before use are excluded. The step pane shows "Starting here skips earlier steps, so {{token}} is not set." next to Run from here (Definition and Result views). Frontend only.
- Scenario screenshots (`06`, `07` dark and light, `08`) regenerated for the new layout. Fixed a stray `0` after "Advanced" in the step editor (a falsy number rendered by `hasNonDefaultOptions &&`).

### 2026-11-18 — Request and scenario step editors made consistent

- **URL field:** the highlighted, autocompleting URL input is now one shared component (`HighlightedInput`) used by the request screen and the step editor. In a step, `{{` completes scenario variables, values extracted by earlier steps and the selected environment's variables (and `$` functions). Under the URL a line says where each `{{name}}` comes from (`= value`, `← extracted in step 1`) and flags unknown names or names that only a later step extracts (`lib/stepVars.ts`; secrets show `••••`). The environment is the one chosen for the run, read with `getEnvironment`.
- **Step rows:** header and param rows use the same value autocomplete, HTTP header-name suggestions and `Header` / `Parameter` / `Value` placeholders as the request screen.
- **Small alignments:** the step's method selector is coloured like the request screen; one shared `BODY_TYPES` (with labels such as "Form URL Encoded"; multipart stays out of step editors unless a step already uses it); the request tab is now **Query Params**, matching the `queryParams` field and the step editor.
- **Left as is, by design:** timeout placement (URL bar on the request screen, Advanced in a step); no per-row enable checkbox in steps. **Open:** step authentication (a step-level `auth` field is a file-format change; the alternative is default headers in Setup) needs a decision.
- **Step authentication (decided: the editor, not the format):** an inline step `request:` already accepted `auth:` (the file format and runner are unchanged; `schemaVersion` stays "1"), but the visual editor neither showed nor kept it, so saving a scenario in the desktop app silently dropped a step's auth. `StepDetailIO` now carries `auth` (shared `authDomainToIO`), `scenario-yaml.ts` writes it, and the step editor has an **Auth** section using the request screen's `AuthEditor`, with a hint to use `{{variables}}`. Not offered for `requestRef` steps (the referenced request owns its auth). `format-spec.md` now says an inline step request takes every request field including `auth`. Default headers in Setup were considered and left out: that is a new field with merge rules, and per-step auth covers the case without one.
- **Requests and History:** the rail tab **Explorer** is now **Requests**, and **History** left the rail. Both areas now have the same in-panel strip: **Requests | History** and **Scenarios | Run Log** (the choice is remembered in `ui.requestsView`; an old saved `history` rail tab opens Requests). The OS "Open in Explorer" actions are unchanged.
- **Scenarios list without a root node:** the `scenarios` root folder row is gone from the Scenarios panel, matching the Requests panel. Its actions (run all, refresh, template, new folder, new scenario) are a toolbar row at the top, always visible; top-level scenarios and folders start at the left edge. The empty space below the items is the root: dropping a scenario there moves it out of its folder, and right-clicking it opens the root menu (new scenario/folder, paste, run all).
- **Sidebar icon sizes (root cause):** `index.css` sizes every icon inside a `button` or `a` from the font-size setting (`button svg`, ~14px), overriding the `size` attribute. The Requests tree wraps its icons in buttons, so they rendered at 14px; the Scenarios tree uses div rows, so its icons kept their literal 10-12px and the earlier number changes had no visible effect. The rule now also covers `.ui-icon`, which the Scenarios tree puts on its chevron, folder and scenario icons: both trees render every icon at the same scaled size, rows are the same height (22px) and the same glyphs are used for "new folder" (`FolderPlus`) and "new item" (`FilePlus`). Measured in the browser, not read from the code.

### 2026-11-18 — Contracts page totals: four equal tiles

- **Why:** the header was one big coverage percentage with a full-width bar, so a spec at 100% looked healthy even when operations were failing; coverage only says an operation was called.
- **Now:** four equal tiles, each a count with its share of all operations: **Coverage** (called by a scenario), **Passing** (last result passed), **Failing** (last result failed), **Not covered** (no scenario calls them). Passing + Failing = Coverage, and Coverage + Not covered = all operations. Coverage is neutral (no green/amber/red judgement); Passing is green, Failing red and Not covered amber only when above zero, otherwise muted. Scenario run totals (runs, passed, failed, last run) moved to a "Scenario runs" line under the tiles so they are not confused with operation results. Covered operations without a recorded result (older data) get a note. Logic in `operationOutcomes` / `share` (`lib/coverage-report.ts`).
- Contracts screenshots (`10`-`12`, dark and light) regenerated. **Not changed:** the per-spec cards in the Contracts sidebar still show a coloured coverage bar.
- The fourth tile is called **Not covered**, not "Never tested": that wording clashed with the quality signal "Secured — never tested with auth" (an operation can be called, so covered, and still never have been tested with credentials).
- **Order and names of the tiles:** **Covered | Not covered | Passing | Failing**, grouped as two pairs with a gap between them. Covered + Not covered = all operations, Passing + Failing = Covered. "Coverage" became **Covered** so it reads as a count beside "Not covered" and matches the table's sections. Each tile still shows its share of all operations.

### 2026-11-18 — Contracts exports and CLI carry the same four totals

- **One definition:** `coverage.Report.Outcomes()` and `coverage.Share` (`packages/core/coverage/outcomes.go`) classify the operations (Covered + Not covered = Total; Passing + Failing = Covered; `NoResult` for covered operations with no recorded result). The Contracts page (`operationOutcomes`, which now also uses the report's own `covered` count), every export and the CLI use it, so they agree.
- **Exports (`reporting/contracts.go`, shared by the desktop Export menu and `clrsig coverage ... --format csv|markdown|html`):** the single-spec Markdown and HTML open with the four totals (the HTML as four equal tiles in the same two pairs, muted at zero; the big percentage and bar are gone) and a separate "Scenario runs" section; the per-operation CSV gets a trailing `Status` column (existing columns and their values unchanged); the per-spec list CSV gets trailing `Not Covered,Passing,Failing` columns; the per-spec Markdown and HTML tables show all four with their shares.
- **CLI:** `coverage list` and `coverage quality` text show one line `Covered 10 (71%) · Not covered 4 (29%) · Passing 9 (64%) · Failing 1 (7%) · of 14 operations` (`reporting.OutcomesLine`, plus `No result` when present) instead of the ASCII bar, which is removed; JSON gains additive fields (`notCovered`, `passing`, `failing`, `noResult` per spec in `list`; a `totals` object in `quality`); the MCP `coverage` tool prints the same line.
- **Left as is:** the single-run coverage in run reports and the scenario coverage banner (that is one run, not the accumulated tiles), `printCumulativeCoverage` (conform history), and the Contracts sidebar cards.

### 2026-11-18 — Requests and Scenarios trees made alike

- **Compared in the browser, not by eye:** folder names are weight 400, 13px and the same colour in both trees (the scenario folder names had `font-medium`, which made them look bold); the gap between a folder's chevron, icon and name is the same (`gap-1.5`); folder hover actions are in the same order (new item, new subfolder, then delete; scenarios keep their extra "run folder" first).
- **Scenarios gained what requests already had:** the scenario open in the active tab is highlighted (muted background and an accent left border, like the active request file) and a scenario with unsaved edits shows the amber dot. `Sidebar` takes `activeScenarioPath` and `dirtyScenarioPaths`, computed in `App` from the tabs.
- **Requests gained what scenarios already had:** a request folder row now toggles when you click anywhere on it (name or empty space), not only the chevron and folder icon.
- **Not changed:** requests show a method badge and scenarios a step count and play icon (different data); the Delete folder button shows only for empty request folders but always for scenario folders; scenario folder rows are 22px tall and request folder rows 21px.

### 2026-11-19 — Next-steps snapshots

- Created `docs/planning/next_steps/` for point-in-time planning documents (separate from `docs/enhancements/`, which holds feature design proposals). Convention in `docs/planning/next_steps/README.md`: `YYYY-MM-DD-next-steps.md`, new file per snapshot — do not edit old ones.
- First snapshot `2026-11-19-next-steps.md` orders post-MVP work: (1) code signing + notarization (Azure Trusted Signing, Apple Developer Program — release.yml currently produces unsigned binaries), (2) hosted demo server + everything workspace (`examples/server` exists locally; needs hosting and a kitchen-sink workspace wired into release checks), (3) `clrsig conform` spec-conformance command (per `docs/archive/contract-testing-roadmap.md`; needs an enhancements proposal), (4) NotebookLM video guides kept as regenerable script + screenshot artifacts, (5) traction (posts, shorts, forums), (6) backlog: failure-catalog repo, community scaffolding, JUnit output.

### 2026-11-19 — Conformance Server and Dev Servers menu (phase 1.6 of `docs/enhancements/2026-11-19-desktop-conformance.md`)

- **Conformance Server:** `conformance_server.go`, `ConformanceServerService` (Start, Stop, IsRunning, GetPort, OpenSpecInBrowser), embedded `help/conformance-openapi.yaml`. Four operations conform, three break the spec (`getProduct`, `listCategories`, `listOrders`); `TestConformanceServerViolationsAreExactlyTheKnownOnes` pins the set. No workspace is opened; port from 8120; stopped on app shutdown.
- **Menu:** Help → **Dev Servers** holds the Demo Server and Conformance Server entries; status bar shows a `Conformance :port` chip.
- **Finding (not changed):** the response validator ignores a wrong `Content-Type` and missing response headers.
- **Not yet:** the Conformance page itself (phase 2) and the `conform` extraction (phase 1.5).

### 2026-11-19 — Spec conformance signal on scenario runs (phase 1 of `docs/enhancements/2026-11-19-desktop-conformance.md`)

- **Core:** `scenario.StepResult.Spec` (`SpecCheck`: `matched`, `violations` or `not-checked` with a reason: validation turned off, no matching operation in the spec, step did not complete) and `openapi.Spec.HasOperation`. Failed-assertion behaviour is unchanged. Tests cover every state and the no-spec case.
- **Desktop:** `StepResultIO` gains `specState`, `specReason`, `specViolations` (additive); the Setup row's Result tab shows `N of M responses match <spec>`, violations per step and the not-checked steps (`SpecConformance` component). No file format change.
- **Not yet:** the conformance line in the scenario header chip, user guide text and screenshots.

### 2026-11-19 — `conform` orchestration extracted (phase 1.5 of `docs/enhancements/2026-11-19-desktop-conformance.md`)

- **`packages/core/application`:** `RunConformance(ctx, ConformInput) ConformOutput` runs the conformance runner, optional negative probes and coverage, collects the violations and compares them with a baseline (`Failed` already accounts for it); `SplitList`; `DefaultConformRequestTimeoutMs` (10000). The CLI `conform` command and the MCP `conform` tool both call it; reading the spec and environment, the executor, history, rendering, `--write-baseline` and telemetry stay with the caller.
- **One behaviour change:** the MCP `conform` tool used the executor default timeout (30 s); it now uses the shared 10 s default like the CLI. A CLI `--request-timeout 0` now means the shared default instead of the executor default.
- Tests: new `application` tests (violation fails, tag filter, negative probes, baseline known and new); all existing CLI tests pass unchanged.

### 2026-11-19 — Check Conformance page (phase 2a of `docs/enhancements/2026-11-19-desktop-conformance.md`)

- **Core:** `conformance.Options.ReadOnly` and `conformance.IsReadOnlyMethod` (GET/HEAD only; other operations and negative probes are skipped and never sent); `application.ConformInput.ReadOnly`; `openapi.Spec.FirstServerURL`.
- **Desktop:** `ConformanceService` (`GetConformContext`, `InspectConformSpec`, `RunConformance`, `CancelConformance`), a thin wrapper over `application.RunConformance`. Read-only unless `AllowWrites`; a non-local base URL (including one taken from the spec's servers) is refused unless `ConfirmedRemote`, checked in Go as well as in the page. Singleton page tab `conformance` (`ConformanceTab`, Activity Rail shield button) with spec, environment, base URL, write opt-in with the write count, run/cancel, four totals (Covered + Not covered = all operations; Passing + Failing = Covered; skipped and unreachable operations are Not covered), per-operation results with violations, and Get CLI command.
- **Not yet (phase 2b):** options (tags, path prefixes, negative probes, fail fast, timeout), export, coverage accumulation into the Contracts store, progress events, screenshots and README line.

### 2026-11-19 — Check Conformance page, phase 2b

- **Options:** tags, path prefixes, request timeout (empty = shared 10 s default), negative probes (probe list with rejected / accepted / error / skipped), stop after the first failure. Read-only still applies to probes.
- **Export:** `ConformanceService.ExportConformReport` renders the latest run with `reporting.ConformHTML/JUnit/JSON/Markdown`, the CLI's renderers; the page saves or opens it like the Run Results export.
- **Coverage recording (opt-in, off by default):** adds the run to the Contracts store only when no tag or path filter is set (also enforced in Go); the spec is recorded under its workspace-relative path and the page says so. Scenario and conformance runs share `accumulateCoverage` (`coverage_store.go`). Operations skipped or without a response are not counted. If scenarios name the same spec with a different path string, Contracts shows a separate card for it (the store is keyed by that string).
- **Not done:** progress events during long runs, environment `{{$function}}` generation for these runs (CLI parity), screenshots and a README line, Playwright test for the page, phase 3 baselines (deferred in the proposal).

### 2026-11-19 — Conformance coverage uses the scenarios' spec name

- Scenarios write `specFile` as a path relative to their folder (or a URL), and the Contracts store is keyed by that exact string. Recording from the Check Conformance page now looks through the workspace's scenarios for one whose file-path `specFile` resolves to the chosen spec and reuses its spelling, so both feed one Contracts card; with no match it falls back to the workspace-relative path. URL specs (such as the demo's) cannot be matched from a file chosen in the page; the page names the entry it wrote. Test: `TestScenarioSpecRef_ReusesTheNameAScenarioUses`.

### 2026-11-19 — Conformance Server verified live; path-level parameters; configurable Dev Server ports

- **Live check:** `clrsig conform` against the running Conformance Server with its environment reports exactly three failures, each for its intended reason (`/categories` missing `name`, `/orders` `id` as a string, `/products/{id}` `price` as a string). The first live run showed 5 failures and exposed two problems, below.
- **Fix — path-level parameters were ignored:** `openapi.GenerateRequests` and the negative probes read only operation-level `parameters`, so a parameter declared once on the path item (the usual place for `{id}`) was never turned into a `{{id}}` placeholder: the request went out with a literal `{id}`. `withPathParameters` merges them (an operation's own parameter replaces a shared one with the same name and location). This also changes generated and imported requests for specs written that way (they now carry the placeholder). Reports show such operations with the placeholder path, so a conformance baseline recorded before this fix for such a spec will list them under the old path.
- **Conformance Server:** the spec's POST body now requires only `name` (the generated body stub makes every field a string placeholder, which cannot satisfy a numeric field); DELETE declares 404; `help/conformance-environment.yaml` (`id`, `name`) is shipped, and the server serves `/openapi.yaml` and `/environment.yaml`. The service test now asserts the cause of each violation, not only which operations fail (it had passed partly by accident).
- **Ports:** Settings → **Dev servers** sets a fixed port for the Demo Server and the Conformance Server (`demoServerPort`, `conformanceServerPort`; 0 = first free port from 8090 / 8120, valid range 1024-65535, the two must differ). A fixed port that is in use is an error shown in the app, never silently replaced. `choosePort`, `sanitizePort`; the Demo Server start error is now shown too.
- **Not done:** the Check Conformance page cannot pick the Conformance Server's spec until the user saves it into the workspace (the guide says how); a one-click "open it in a workspace" like the Demo Server's is not built.

### 2026-11-19 — Open Conformance Workspace

- **Help → Dev Servers → Open Conformance Workspace** (`ConformanceServerService.OpenWorkspace`) starts the server and opens a temporary workspace (`clrsig-conformance-*`) with `specs/conformance-openapi.yaml` and an active `environments/local.yaml` (`id`, `name`, `baseUrl`), so the Check Conformance page runs with no setup; the Go test runs the page's service inside it and gets exactly the three known violations. Stopping the server (menu or status chip) removes the workspace, reopens the previous one and closes the tabs that belonged to it.
- **Guard:** only one temporary workspace at a time; each of the two Dev Servers refuses to open its workspace while the other's is open (the swap and restore are not nestable). The plain Start/Stop of the Conformance Server still opens no workspace.
- `lib/tabState.withoutTabsIn` is the shared "close the tabs of a temporary workspace" helper, now used by the Demo Server stop as well.

### 2026-11-19 — Check Conformance: unset `${NAME}` warnings

- **Correction:** the earlier note that the page lacked CLI parity for environment functions was wrong for `conform`: the CLI does not pre-generate environment functions for it (only scenario runs do, via `ResolveEnvironment`); `conform` applies `--var` overrides and warns about unset `${NAME}` references. The page already behaves the same for functions (the resolver generates them at each use).
- **The real gap, now closed:** the page left an unset `${NAME}` as written without saying so, so requests failed for the wrong reason. `variables.EnvRef.Message()` (shared with the CLI's warning text, unchanged) feeds `ConformRunOutputIO.Warnings`, shown above the results. Test: `TestConformanceService_WarnsAboutUnsetEnvironmentReferences`; the CLI warning tests pass unchanged.
- **Still not offered on the page:** `--var` overrides.

### 2026-11-19 — Conformance test gaps closed

- **Parity:** `TestConformanceParity_ServiceMatchesTheCLI` builds the real CLI and compares `clrsig conform --format json` with `ConformanceService` operation by operation (method, path, outcome, status), each against its own fresh server (the Conformance Server keeps state: its DELETE removes product 1). It also pins the CLI-level claim: exactly `listCategories`, `listOrders`, `getProduct` fail and the exit code is 1. Skipped with `go test -short`.
- **Cancel:** `TestConformanceService_CancelStopsARunInProgress` (a run waiting on a slow server stops at once on `CancelConformance`, counts nothing as covered, and the service runs again afterwards).
- **Playwright (170 tests, all pass):** `conformance.spec.ts` (read-only run with totals and violations; write opt-in and write count; remote base URL confirmation; negative probes; Get CLI command) and two scenario tests (the spec conformance summary with violations; no section without a spec). The mock bridge's `ConformanceService` now behaves like the real one (read-only skips writes, remote needs confirmation) and its CLI catalog has `conform`. The negative probe list is now a labelled `region`.
- **Still untested:** the UI in a running desktop app (`wails dev`), and the 5 `smoke` tests need that server.

### 2026-11-19 — README and screenshots for conformance

- **README:** a "Check conformance from the desktop" section (safe-by-default reads, the four totals, options and export, scenario spec conformance, the Conformance Server), a feature bullet and two gallery entries. Product pitch only; developer detail stays in the guide and this file.
- **Screenshots:** `15-conformance-results` and `16-scenario-spec-conformance` (dark and light), generated by `screenshots-conformance.spec.ts` (`pnpm test -- --grep @screenshot-conformance`) from data that mirrors the Conformance Server. The other existing screenshots were not regenerated, so they do not show the new shield button in the rail.

### 2026-11-19 — Check Conformance: summary panel and failure-first report (desktop page only)

- **Layout:** two columns. The right-hand **Summary** panel holds **Export report** (disabled until a run) and the four totals as a 2×2 grid; the left holds the form and the report.
- **Report:** a headline (`3 of 7 operations break the spec`) with chips for why they fail, then **Problems** (a card per failing operation: expected, got, why, fix, and the validator's message under *Technical detail*), **Passing** (open) and **Not run** (collapsed, with the reason). Without findings (older data) a card falls back to the raw messages.
- **Core:** `conformance.Diagnose(OperationResult) []Finding` classifies the validator's free-text messages (missing field, wrong type, invalid generated request, no answer, other; JSON pointers shown as `[0].id`). Unrecognised messages become `other` with the raw text, so a validator wording change degrades to less explanation, not to a failure. `ConformanceService` exposes them as `findings` on each operation.
- **Scope:** only the desktop page uses `Diagnose`. The CLI text output and the exported HTML, JUnit, JSON and Markdown reports are unchanged.
- **Known gap:** the page's **Get CLI command** opens the builder with `conform` selected but does not carry the page's choices over, and `clrsig conform` has no read-only option, so a read-only page run cannot be reproduced by a command today.

### 2026-11-19 — `clrsig conform --read-only`; Get CLI command carries the page's choices

- **CLI:** `clrsig conform --read-only` sends only GET and HEAD (other operations and their negative probes are skipped and never sent). Default off, so existing commands and CI behave as before. It is in the command catalog (`clispec`, Essential group), so the CLI Command Builder offers it; `TestCatalogMatchesCobra` guards the pairing. Same `ReadOnly` option the desktop page already used.
- **Desktop:** **Get CLI command** on the Check Conformance page now opens the builder with the page's choices filled in (`cliValues`: spec, base URL, environment, tags, paths, negative probes, fail fast, timeout, and `read-only` unless writes were ticked). "Active environment" is expressed as its file (`ConformContext.activeEnvironment`). Not carried over: "Add to Contracts coverage" (no flag; `conform` always records to history) and the page's own coverage option.
- **Tests:** `TestConformReadOnlySendsNoWrites`, `TestBuilderReadOnlyConformCommand` (the command the builder produces for a read-only choice runs and sends no writes), `cliValues` and button tests, two Playwright tests.

### 2026-11-19 — Project backlog

- **`docs/planning/backlog.md`** is the one living list of open work (checkbox, ID `B-###`, size, what it needs, source). It links to `docs/planning/next_steps/` (point-in-time plans, never edited to stay current) and `docs/enhancements/` (one proposal per major feature) instead of copying them. Tick items there when they ship and add new ones with the next free ID.

### 2026-11-19 — Backlog items B-001, B-004, B-005, B-011 (conformance)

- **B-001 explanations everywhere:** `reporting` redacts and renders `conformance.Diagnose` findings: `ConformJSON` gains an additive `findings` array per operation, `ConformHTML`/`ConformMarkdown` and `ConformJUnit` add one `→ … Why: … Fix: …` line per failure (JUnit's failure `message` still counts violations). The screen output stays as it was unless `clrsig conform --explain` (new, opt-in, in the command catalog) is given: scripts and CI logs rely on it. `reporting.ConformTextExplained`; `ConformText` is unchanged.
- **B-004 progress:** `conformance.Options.OnOperation` / `application.ConformInput.Progress` / Wails event `conformance:progress` (`ConformProgressEvent`), shown on the page as a progress bar and the current operation. Negative probes report no progress yet.
- **B-005 variable overrides:** `variables.WithOverrides` (moved out of the CLI, which keeps `applyVars` as a wrapper with the same `--var …` error text); `ConformRunInput.Vars`; a "Variable overrides" box in the page's Options (this run only, never saved, not in Get CLI command).
- **B-011 sample workspace content:** the Conformance workspace now has `scenarios/product-lifecycle.yaml` and four requests.
- **Finding, not changed (B-009):** a URL with an unresolved `{{placeholder}}` is still sent and a declared 404 passes, so such an operation shows as Passing without being compared. Recorded in the backlog for a decision.

### 2026-11-20 — Conformance Server starts like the Demo Server

- Help → Dev Servers → **Start Conformance Server** is now the single entry: it starts the server and opens its temporary workspace (spec, local environment, sample scenario and requests), exactly as **Start Demo Server** does; the same item becomes **Stop Conformance Server** (the status-bar chip stops it too), and stopping closes the workspace and reopens the previous one. The separate "Open Conformance Workspace" item is gone; there was never a product reason for two (it was added after a plain start-only item). It is disabled, with the reason, while the Demo Server's workspace is open, and `requestWorkspaceSwitch` asks about unsaved tabs first, as for the demo.
- `ConformanceServerService.Start` (server only) is still there for tests and API users but the app no longer calls it; `startConformanceServer` was removed from `bridge.ts`.
- Test: a Playwright test drives Help → Dev Servers → Start Conformance Server (page opens, status chip, Stop entry).

### 2026-11-20 — B-009: operations with a missing placeholder value are not sent

- **Behaviour change (CLI and desktop):** `conformance.Runner` no longer sends a request that still contains a `{{placeholder}}` after variables were filled in (URL, query, headers, auth, body), or whose dynamic value failed. The operation gets `Blocked` (reason, `not sent: no value for {{id}}`) and `Missing` (names); `Passed()` is false and `Counts()` counts it as failed, so the run exits 1 and it can never show as passing; coverage treats it as not covered. Before, `/items/{{id}}` was sent literally and a declared 404 counted as a match.
- **Unused variables:** a variable that is defined but never used is ignored and not reported (environments are shared by many operations; the existing warning for an unset `${NAME}` reference stays). Only a *used and missing* value blocks.
- **Reporting:** one aggregated line under the report names every missing value once (`conformance.MissingValuesAdvice`, `ConformResult.BlockedSummary`); JSON gains `blocked`/`missing` per operation and `missingValues`; `Diagnose` gives a `missing-value` finding. The desktop page shows NOT SENT cards, a headline that separates "break the spec" from "could not be checked", and a **Missing values** box whose button adds the names to Variable overrides.
- **Risk:** CI that ran `conform` without supplying every value now fails (the repo's own `examples/environments/demo-conform.yaml` supplies them all, and the example-server CI step still passes). Secured operations need `token`; generated bodies need a value per property (see backlog B-003).

### 2026-11-20 — B-019: Run folder (requests) can be stopped

- Every run in the desktop can now be stopped: a request (Cancel), a scenario (Cancel), Run All / Run folder for scenarios (Stop on the Run Results tab), the Check Conformance page (Cancel) and now **Run all requests in a folder**: `ScenarioService.CancelFolderRun` cancels the context of `RunFolder`, the request in flight is dropped (it is not a result), later requests never start, and the finished results are returned; the folder results show **Stop** while running and "stopped" after. `FolderRunState.stopped`; `cancelFolderRun` in `bridge.ts`.

### 2026-11-20 — Conformance accuracy, part A (B-002; `docs/enhancements/2026-11-20-conformance-accuracy.md`)

- **Bug fixed (behaviour change, CLI, scenarios and desktop):** `openapi.ValidateResponseByPath` forwarded only `Content-Type` to kin-openapi and dropped `ResponseError.Reason` when `Err` was nil. So a response whose operation declared *any* response header never had its body checked, and an undeclared status, a wrong Content-Type or a missing required header passed silently. Now every real response header is forwarded and every `Reason` is reported. New violation kinds on `openapi.ValidationError.Kind` (`undeclared-status`, `wrong-content-type`, `missing-header`, `bad-header`, plus `body`), with `Subject` (status, content type or header name). A `default` response counts as declared; `validateSpec: false` per step still skips. Only the first problem is reported (header problems come before body problems). The `type: schema` assertion by operationId (`ValidateResponse`) is unchanged.
- **What / why / where / how to fix (owner rule, saved as a memory note):** every message names the operation, status and thing that is wrong (`GET /a 200: the response header "X-Total-Count" is required by the spec but was not sent`), and `conformance.Finding` gained `Part` (response body, response status, response header, request, network), `Where` (field path, header name, status) and `Spec` (the place in the spec, for example `GET /a → response 200 → headers → X-Total-Count`) next to summary, expected, got, why, fix and the raw detail. `OperationResult.SpecPath` carries the spec's own path template. The explanation line in the text (`--explain`), HTML, Markdown and JUnit reports now reads `Summary. Why: … Where: … (spec: …). Fix: …`; JSON findings gain `part` and `spec`; the page shows Where and In the spec rows.
- **Conformance Server:** three more deliberate defects, six in all (`GET /widgets` text/plain, `GET /inventory` missing `X-Total-Count`, `GET /status` answers 503), ten operations (8 reads, 2 writes). Tests, the CLI parity test, docs and the screenshot data (captured from a real run) updated.
- **Risk:** CI that was silently green because of the bug can turn red. Adopt gradually with `clrsig conform --write-baseline` / `--baseline`. The repo's own CI steps (`conform` and `run` against the example server, with and without `--spec`) still pass.
- **Part B (generated request bodies, B-003) is accepted but not built.**

### 2026-11-20 — Conformance accuracy, part B (B-003; `docs/enhancements/2026-11-20-conformance-accuracy.md`)

- **One shared request body generator** (`packages/core/openapi/bodystub.go`, replacing the OpenAPI 3.x and Swagger 2.0 ones): only **required** properties (plus optional ones with an `example` or `default`), `readOnly` properties left out, a property with an example, default or enum uses that value, any other property is a **typed** placeholder (`"{{title}}"` for a string, bare `{{price}}` for number, boolean, array and object so a filled-in value is valid JSON), `allOf` merged (also through `$ref` in Swagger 2.0), first `oneOf`/`anyOf` branch, array bodies as an array of the item template, nested structures one placeholder. Negative probes are unchanged (they build their own typed bodies).
- **Consequence for imports:** imported request files now contain fewer fields (a schema with nothing required imports as `{}`); the optional fields are no longer visible as a scaffold. Backlog B-047 tracks offering a full scaffold at import time.
- **Request-side validator fixed like the response side:** `ValidateRequest` dropped the parameter name, the "request body" context and the `Reason` (and reported nothing for a `RequestError` without an inner error). New kinds `request-parameter` (with `Subject` and `In`) and `request-body`; messages name the operation, the parameter and where. `conformance.Diagnose` explains request problems with what / expected / got / where / spec location / why / fix and names the environment value to set.
- **Format JSON** (request body editor and scenario step editor) understands bare `{{placeholders}}` (`lib/jsonFormat.ts`) and now says when the body is not JSON instead of silently doing nothing.
- **Tests:** the generator (each type, required-only, literals, allOf, oneOf, arrays, Swagger 2.0), "a filled-in generated request passes `ValidateRequest`", request findings end to end, a CLI end-to-end test where the server decodes real numbers, booleans and arrays, and the Format JSON helper. Three older stub tests were updated to the new rules.

### 2026-11-20 — Catalog of what we check (B-048; `docs/what-we-check.md`)

- **`docs/what-we-check.md`** lists every failure, warning and "not checked" outcome with a provisional ID (`CS-RESP`, `CS-REQ`, `CS-RUN`, `CS-PROBE`, `CS-COV`, `CS-DIFF`, `CS-IMP`, `CS-NC`, `CS-GAP`), title, description, example, state (caught / partly / not caught / not checked), severity today and evidence, and the known gaps with the reason. The response checks are listed for the two checkers separately (A: step spec check and `conform`; B: the `schema` assertion, which only compares the body). Terms: API Contract Validation (section 1) and Spec Conformance Testing (section 2).
- **Evidence is enforced:** `packages/core/openapi/what_we_check_test.go` pins current behaviour including gaps (`KnownGap`), and `packages/core/conformance/what_we_check_doc_test.go` fails if the catalog cites a test that does not exist, defines an ID twice, or if the docs or any test comment mention a `CS-` ID the catalog does not define.
- **Rule (owner):** every new failure, gap, false pass or false failure we learn about is added to the catalog in the same change; fixing a gap moves its row and flips its `KnownGap` test.
- **Found while measuring (now in the backlog):** `impact` never matches a step whose URL path contains a placeholder (B-051, a bug); a declared `application/xml` response is reported as a violation (B-052); `format: email` / `uuid` are not validated (B-053); the `schema` assertion ignores status, Content-Type, headers and `writeOnly`, and does not check an empty body.
- `docs/archive/contract-testing-roadmap.md` is retired with a pointer (B-030); the README and the user guide link the catalog.

### 2026-11-20 — The catalog is shown in the app (Help, What We Check)

- The catalog moved from `docs/what-we-check.md` to **`apps/desktop/wails/help/what-we-check.md`** (embedded files must live under the Go package, and `help/` is where every document the app serves already lives: user guide, format spec, example scenario, AI prompt). It is still the file the README links to and the one the guard tests (`what_we_check_doc_test.go`) read; the 2026-11-20 entry above that says `docs/what-we-check.md` is history.
- **Help panel:** a fifth tab, **What We Check** (menu Help, What We Check…), loaded on demand through `HelpService.GetWhatWeCheck`, with Download and Copy; the panel is wider on that tab for the seven-column tables, and a check ID (`CS-RESP-008`) never wraps so it can be quoted.
- Tests: Go guard tests on the new path, component tests for the tab (lazy load, table, copy and download, load failure, ID not wrapping), a Playwright flow through the Help menu.
- Next step for B-049: turn the tab into a searchable table by ID when the catalog becomes data in Go; today it renders the Markdown.
- **Help panel width:** the panel is now 90% of the window wide (capped at 1800 px) on every tab, instead of a fixed width, so guides, specs and the catalog's wide tables use the room there is (`help-panel.spec.ts` measures it at several window sizes).

### 2026-11-20 — `docs/` reorganized (backlog B-054; map in `docs/README.md`)

- **Two places.** Documents the **app serves** stay in `apps/desktop/wails/help/` (the Go embed requires it): user guide, format spec, example scenario, AI prompt, `what-we-check.md`, the sample specs. **Developer documents** live in `docs/`: `enhancements/` (design proposals, path unchanged), `planning/` (`backlog.md`, `next_steps/`, product requirement documents), `reports/` (`check-YYYY-MM-DD.md` audits, comparisons), `guides/` (CI/CD integration, authenticated conformance runs), `process/` (release process, manual steps), `product/` (founding notes, requirements and roadmap, presentation), `archive/` (retired). `docs/images/`, `docs/demo.gif` and `docs/demo.tape` stay where they are: the README, the demo workflow and the screenshot tests use those paths.
- **Rules now:** the backlog is `docs/planning/backlog.md`; next-step snapshots go in `docs/planning/next_steps/`; audit files are `docs/reports/check-YYYY-MM-DD.md` (a new file per date, old ones kept); a user-facing reference the app should show goes in `help/` with a Help tab; `docs/README.md` says where a new document goes.
- **Moves:** 19 files with `git mv`, the dead `docs/UserGuide.md` stub deleted, `ci-integration.md` and `cicd-integration.md` merged into one rewritten `docs/guides/ci-integration.md` (it fixes advice that was wrong: environment files use `${NAME}`, not `{{NAME}}`, for process variables; it adds the current flags, the Action's inputs, and a section on running conformance in CI). Relative links and plain-text mentions were rewritten; a link check over every markdown file finds none broken. Older changelog entries above still name the old paths; they are history.

### 2026-11-20 — Always start on the landing page

- **Behaviour change (owner request):** the app no longer reopens the last workspace or active environment on start or restart; it opens on the landing page. The last workspaces stay in the Recent list only.
- **No residue:** at startup stale `clrsig-demo-*` and `clrsig-conformance-*` temp workspaces (left by a crash or kill) are deleted; temp workspaces are never added to the Recent list, and Recent entries for folders that no longer exist are dropped. Tests: `TestWorkspaceConfig_StartsOnLandingPage`, `TestWorkspaceConfig_TempWorkspacesLeaveNoResidue`.

### 2026-11-20 — Environment remembered per workspace

- The selected environment is stored per workspace (`workspaceEnvs` in `~/.clrsig/config.json`, path relative to the workspace, including "no environment") and restored when that workspace is opened (`enterWorkspace`); a workspace no longer inherits the previous one's environment. Temporary demo and conformance workspaces are not remembered. File → Close Workspace (already present) returns to the landing page. Test: `TestWorkspaceEnvironment_RememberedPerWorkspace`. Dashboard and open/close reminders: backlog B-055.

### 2026-11-21 — 0.6.0 release batch (from `docs/reports/check-2026-11-20.md`)

- **Fixed:** `clrsig impact` matches steps whose URL path contains a placeholder (B-051); required query and header parameters are generated as the spec's example/default/first enum value or a `{{name}}` placeholder, so a missing value is "not sent" (B-056, OpenAPI 3.x and Swagger 2.0); a declared media type with no decoder (XML, CSV, ...) is "not checked" (CS-NC-009) instead of a violation, in both response checkers (B-052); the Check Conformance page carries the run verdict (`failed`), its headline separates break the spec / got no answer / could not be checked and says when nothing was reached, and skipped operations get their own line (B-057, B-066); the CLI conform text report prints the spec path (B-060) and one "No operation got an answer" block for a dead server; a second `RunConformance` is refused while one is active (B-062); `gofmt -w` over every Go file plus a "Check formatting" step in CI (B-059).
- **Catalog:** CS-GAP-007 removed (fixed), CS-RESP-012 and CS-GAP-004 now "not checked", CS-NC-009 added.
- **Backlog:** the remaining findings of the review are B-061, B-063, B-064, B-065 (hardening) and B-067 to B-070 (UI); B-058 (Action inputs) is still open.
- **Release:** version 0.6.0 in `AboutDialog.tsx` (with release notes) and the user guide.

### 2026-11-21 — Workspace page (B-055; design: `docs/enhancements/2026-11-21-workspace-dashboard.md`)

- **Core:** `packages/core/workspaceinfo` (`Inspect(root, env, envPath) Report`): counts, environment variables as set/unset (never a value), the specs scenarios name (found, missing, outside, URL; URLs are never fetched) and attention items written as what / where / why / fix: no environment while scenarios need one, unset `${NAME}`, unparsable or invalid scenario, missing `requestRef`, missing or outside spec. Uses the existing parsers and `scenario.Validate`; reads only.
- **Desktop:** `DashboardService.GetWorkspaceOverview` adds the environment source (`remembered`, `chosen`, `temporary`, `none`; tracked in `WorkspaceService`, never persisted), stored Contracts totals per spec, the last scenario run from the on-disk run log, and a "spec-failing" item. `WorkspaceService.GetCloseReminder` feeds one extra line in the unsaved-tabs confirmation.
- **UI:** singleton `workspace` page tab (`WorkspaceTab`), first item in the Activity Rail, opened by `onWorkspaceOpened` when a workspace is opened (the Conformance Server then focuses Check Conformance). Opening summary line is dismissible. No file format or config change; informs, blocks nothing.
- **Docs:** user guide section "The Workspace page" (and the outdated "last workspace is remembered" sentence corrected). **Not done:** screenshots; `clrsig validate` printing the same items (B-071); dismissing a warning per workspace (deliberately left out).

### 2026-11-21 — Demo workspace works with Check Conformance; sidebar scrollbar fix

- **Demo Server:** its scenarios name the spec by URL, but the Check Conformance page lists spec *files* in the workspace, so the page's spec list was empty for the Demo Server (the Conformance Server ships a file). `extractDemoWorkspace` now also writes `specs/openapi.yaml` (the embedded demo spec with its `servers` URL set to the port the server runs on), and the demo `local` environment gains `id`, `code` and `token`, which the generated requests use as placeholders. Result: a read-only check passes all 15 read operations with nothing not sent; the 9 write operations are skipped. The demo scenarios now name that file (`../../specs/openapi.yaml`) instead of the URL, so a scenario run and a conformance run recorded to Contracts feed **one** card (with the URL spelling they made two cards named `openapi.yaml`, which was confusing). Tests: `TestDemoWorkspace_CheckConformancePageListsAndRunsTheSpec`, `TestDemoWorkspace_ScenarioAndConformanceRunsShareOneContractsCard`. A URL `specFile` is still supported and documented; B-010 remains for workspaces whose scenarios use one.
- **Scenarios panel:** the root drop zone was `min-h-full` below the toolbar and filter rows, so the list always overflowed by their height and showed a scrollbar; it now fills the remaining height. Regression tests in `sidebar-scroll.spec.ts`.
- **Contracts sidebar:** every card shows the spec's location (the exact `specFile` string: a URL or the path the scenarios wrote) under its name, so two specs with the same file name can be told apart. Contracts screenshots (`10`-`12`) regenerated.
- **Fix — Contracts could not open a spec named by a relative path:** the Contracts card is keyed by the `specFile` string as the scenarios wrote it, which is relative to the scenario's folder, but opening the card and exporting its report loaded it with no folder, so it was looked up from the app's working directory (`loading spec: open ..\..\specs\openapi.yaml: The system cannot find the path specified.`). It only worked for URLs and absolute paths. `loadWorkspaceSpec` now tries the folder of each scenario that names the spec, then the workspace root, and says what it tried when the file is missing. This affects every workspace with a relative `specFile`, not only the Demo Server. Tests: `workspace_spec_test.go`, and the demo Contracts test opens and exports the card.
- **Fix — Run All ran the folders:** the scenario list holds a placeholder entry per folder (so empty folders can be drawn), and Run All iterated every entry, so each folder was "run" as a scenario: a failed row with no name (`read ...\scenarios-full-coverage: Incorrect function.`) and an empty scenario tab when it was clicked, and the total counted folders. Run All now runs only scenarios (Run Folder, Quick Open and the sidebar already filtered). Playwright test: `Run All runs only scenarios, not the folders that hold them`.

### 2026-11-21 — Pre-release check items (`docs/reports/check-2026-11-21.md`)

- **Release artefacts:** the Docker image now reports its version (`ARG VERSION`, `-X main.version`, `build-args` in `release.yml`; verified by a local build); the release workflow pins `wails@v2.17.1` in its three jobs (B-072, B-073).
- **Workspace page:** a "the environment does not define {{x}}" card (placeholder use is read from parsed, sent fields only, including the request files a step points at; notes and labels do not count); coverage looked up by the Contracts store's own key and shown once per stored card; rows keyed by resolved path; the page reads again whenever its tab becomes active (B-074, B-075, B-076). Sample workspaces are pinned to need no attention.
- **Hardening:** `DeleteFolder` refuses without a workspace, the workspace folder itself and any folder holding a hidden folder; all 14 `HasPrefix(rel, "..")` guards use `outsideRel` (B-077).
- **Backlog:** B-078 (symlinks), B-079 (reminder returns), B-080 (Contracts store key collisions, found on the way) are open and none blocks 0.6.0.
- **Rail consistency (owner request):** the Workspace page is a full-width page, not a side panel. Showing it (its icon, or opening a workspace) closes the sidebar and lights only its icon; a panel icon (Requests, Scenarios, Contracts) reopens the sidebar and takes the highlight, so the rail never lights a page and a panel at once. The sidebar has `data-testid="sidebar"`. Conformance and CLI Builder still follow the older behaviour (B-068).
- **Rail follows the tabs (owner request; part of B-068):** `lib/railFocus.ts` maps a tab kind to its panel (request to Requests, scenario and runner to Scenarios, coverage to Contracts) or full-width page (workspace, conformance, cli). Switching tabs points the sidebar at the tab's panel and closes it for a page tab; coming back from a page tab to a panel tab reopens it (the page closed it, not the user), while between panel tabs open or closed is kept; the lit icon is the open panel, or with the sidebar closed the icon of the active tab. Check Conformance and CLI Builder icons now light too. A rail click wins until the next tab switch; the first render is skipped so a saved panel is not overwritten. Screenshots regenerated.
- **Tab order on opening a workspace (owner request):** the Workspace tab is created leftmost (`openWorkspaceTab` inserts it at the front), the first request opens after it, and the Workspace tab stays active. Page tabs (Workspace, Run Results, ...) outlive a workspace, so "open the first request" now ignores them when it checks that the user has no work open; before, a surviving page tab would have stopped the first request from opening in the next workspace. Tests: hook tests for both, and a Playwright test of the whole order.

### 2026-11-21 — v0.6.0 released

- **Tag `v0.6.0` on `88569eb`** (CI green on that exact commit). Release workflow green; GitHub Release (13 files), Docker `ghcr.io/fuvito/api-workbench:v0.6.0` (prints `clrsig version v0.6.0`), Homebrew and Scoop bumped by the `chore: bump tap to v0.6.0` commit.
- **Docs for the release:** README (Workspace page section and screenshot `17-workspace-page`, feature bullet), `README-DEVELOPER.md` (status, pinned Wails, tracked `wailsjs/runtime`, the rail/tab/Workspace page architecture, pre-release checklist), `docs/process/release-process.md` (tag the CI-tested SHA, `git pull --rebase` after bot commits, Docker version argument, pinned Wails), user guide (version 0.6.0, the Workspace page and rail behaviour), the GitHub Release notes, a new next-steps snapshot `docs/planning/next_steps/2026-11-21-next-steps.md`.
- **Known gap:** the 0.6.0 release notes inside the app (`AboutDialog.tsx`) predate the last UI fixes; the GitHub Release carries the complete notes.
- **Next:** B-081 (a sidebar and a last tab on every rail icon; proposal `docs/enhancements/2026-11-21-rail-sidebars-and-last-tab.md`) is planned for 0.7.0.

### 2026-11-21 — Rail sidebars and last tab per icon, phase 1 (B-081; design: `docs/enhancements/2026-11-21-rail-sidebars-and-last-tab.md`, approved as written)

- **One model for all six icons:** `lib/railIcons.ts` (`iconForTab`, `recordTab`, `tabToRestore`; replaces `railFocus.ts`). Clicking an icon shows its sidebar and brings back the last tab opened under it (this session only); clicking the lit icon collapses the sidebar; switching tabs lights the tab's icon and records it but never opens or closes the sidebar. Workspace, Check Conformance and CLI Builder open their page when nothing is open under them; Requests, Scenarios and Contracts do not create a tab. Opening a workspace shows the Workspace tab with the Workspace sidebar open.
- **Removed:** the 0.6.0 rules that closed the sidebar for page tabs and reopened it on return (`lastWasPage`, `showWorkspacePage`) and the `highlightedTab` / `workspaceActive` / `conformanceActive` / `cliActive` rail props.
- **Not yet:** the Workspace sidebar content (phase 2) and the Check Conformance and CLI Builder sidebars (phase 3); those three sidebars show only their title. Playwright: the 0.6.0 rail tests were rewritten for the new rule, plus two new ones (every icon opens its sidebar; each icon restores its last tab).

### 2026-11-21 — Workspace sidebar, phase 2 of B-081

- **Workspace sidebar** (`WorkspaceSidebarPanel`): workspace name and temporary badge, an environment selector that calls the same `handleEnvChange` as the status bar, the environment's source, the **Needs attention** list (clicking an item opens the Workspace tab and scrolls to that card, `data-attention-index`), and counts that switch to the Requests or Scenarios icon.
- **One snapshot:** `hooks/useWorkspaceOverview` reads `GetWorkspaceOverview` for both the Workspace page and the sidebar (while either is on screen, and again after a run, a Contracts change or an environment change), so they never disagree. `WorkspaceTab` now takes the snapshot as props instead of reading it itself.
- **Not yet:** the Check Conformance and CLI Builder sidebars (phase 3). The environment selector stays in the status bar as well.

### 2026-11-21 — Check Conformance and CLI Builder sidebars, phase 3 of B-081 (all three phases built)

- **Check Conformance sidebar** (`ConformanceSidebarPanel`): the workspace's specs and environments (plus *Active environment*), the choice on the page marked, and a *Last result* card (Covered, Passing, Failing of total; click to show the page). A click applies the choice on the page (`ConformRequest`) and shows it; the page reports its selection and its run totals back (`onSelectionChange`, `onResult`), kept in `App` for the session.
- **CLI Builder sidebar** (`CliBuilderSidebarPanel`): the catalog's commands with their goals; a click selects the command on the page (the existing `preset` path) and the selected one is marked (`onCommandChange`).
- **Both are pickers:** every option stays on the page; the sidebar lists are named *Workspace specs* and *Workspace environments* so they are not confused with the page's own fields.
- **B-081 is done:** the model (phase 1), the Workspace sidebar (phase 2) and these two. Not changed: the environment selector also stays in the status bar. Screenshots of the new sidebars are not generated yet.
- **Screenshots:** the whole gallery was regenerated for the rail with a sidebar on every icon; new `18-conformance-sidebar` and `19-cli-builder-sidebar` (dark and light, from `screenshots-workspace.spec.ts`), and `17-workspace-page` now shows the Workspace sidebar. README gallery updated.
- **In-app release notes:** `AboutDialog.tsx` has a 0.7.0 entry marked `unreleased` (the rail sidebars). At release time set its date and bump the version text in `AboutDialog.tsx` (and its two tests) and `help/user-guide.md`.

### 2026-11-21 — Pre-release batch for 0.7.0 (hardening and small items)

- **GitHub Action (B-058):** new inputs `fail-on`, `against`, `read-only`, `negative`, `explain`, `baseline`, `write-baseline`, `tags`, `paths`, `request-timeout`, `var` and `report` (one value per line). Every input now reaches the script as an environment variable instead of being pasted into it, so a value with quotes or shell characters cannot change what runs. `action.yml` had mixed line endings and is now LF. The CI guide lists the inputs.
- **Check Conformance reads only the open workspace (B-064, behaviour change):** `InspectConformSpec` and `RunConformance` refuse a spec or environment file that is outside the open workspace (links resolved) or when no workspace is open, with a message that says to copy the file into the workspace. The page only offers workspace files, so normal use is unchanged. `workspaceinfo.within` resolves symbolic links too (B-078): a link out of the workspace is reported as "outside".
- **Dev servers (B-063):** the Demo and Conformance Servers no longer send CORS headers and refuse a `Host` that is not `localhost`, `127.0.0.1` or `[::1]` and an `Origin` that is not their own, so a web page in the browser cannot read or change their sample data.
- **Temporary workspaces (B-061):** every temporary workspace carries `.clrsig-owner`, refreshed every 30 seconds by the copy of the app that opened it; startup and Start Demo Server remove only folders nobody has refreshed for 3 minutes (or, with no owner file, untouched for an hour). A second running copy no longer loses its workspace.
- **Workspace page (B-079):** a dismissed opening reminder stays dismissed for the session, per workspace, when the tab is closed and reopened.
- **Other:** `.gitattributes` (B-065); the screenshot gallery was regenerated (B-012).
- **Scenario result explains violations (B-067):** `StepResultIO.specFindings` carries `conformance.Diagnose` findings for each step with spec violations (what the spec expected, what came back, where, in the spec, why, fix, raw detail under Technical detail); the Setup row's Result tab renders them with the same `FindingView` component the Check Conformance page uses (now its own file). The raw validator lines are the fallback when a step has no findings. No file format change.
- **UI consistency and polish (B-068, B-069, B-070):** one name per feature (rail, tab and page say *Check Conformance* and *CLI Command Builder*; the tab and rail say *Contracts*, and its empty text names both sources); tabs carry the rail's icons instead of `SCN`/`CHK`/`CLI`/`WS`/`COV`/`RUN`; the request URL field keeps a usable width and the timeout and redirect options wrap beneath it (measured at 1280 px); the CLI Builder shows no required-field error before the first value, unselected choices look clickable and the explanation stacks under its term; the Check Conformance Base URL hint and asterisk wait for a spec; Settings shows *Automatic* for ports; the scenario toolbar line shows the file path instead of repeating the title; the step body-type dropdown is labelled; the `conform` goal in the CLI Builder reads *Spec Conformance Testing: check an API against its OpenAPI spec*. Test stability: Testing Library's async timeout is 5 s (the busy full suite made `findBy*` queries time out now and then). **Not done:** one entry point per place for Settings and Help, shorter Settings placeholders. **B-080 (Contracts store key collisions) left open on purpose:** a hash of the exact spelling would stop two spellings of one file from sharing a card, which is behaviour the demo relies on; the proper fix keys the store by the resolved file and needs your decision.

### 2026-11-21 — v0.7.0 released

- **Tag `v0.7.0` on `2599620`** (CI green on that exact commit). Release workflow green (all ten jobs); GitHub Release with 13 files and the full notes; Docker `ghcr.io/fuvito/api-workbench:v0.7.0` prints `clrsig version v0.7.0`; Scoop updated to 0.7.0 by the `chore: bump tap to v0.7.0` commit and installed on Windows (`clrsig version v0.7.0`).
- **Not verified:** the Homebrew install (no Mac) and a run of the Action at `@v0.7.0` (its `action.yml` parses and its script was tested locally). **Open:** B-080 and code signing (B-035); see `docs/planning/next_steps/2026-11-21-next-steps-after-0.7.0.md`.

### 2026-11-21 — Defect in the released Action (found after tagging 0.7.0)

- **What:** `action.yml` as tagged in `v0.7.0` (and on `main` since the B-058 commit) contained a lone carriage return inside a shell script. YAML reads it as a line break, so the file was not valid YAML and `uses: fuvito/api-workbench@v0.7.0` could not run. The binaries, Docker image, Scoop manifest and desktop builds are not affected. It came from my own scripted edit; the earlier local test ran the extracted script, not the YAML.
- **Fixed on `main`** (the character is now the two characters `
` in the script) and **guarded:** `apps/cli/action_test.go` (`TestActionFileIsValid`) rejects a lone carriage return, parses the YAML, checks that the inputs the script reads are declared and runs `bash -n` on every script; it fails on the released file.

### 2026-11-21 — 0.7.0 prepared

- Version 0.7.0 in `AboutDialog.tsx` (with its complete release notes), its two tests and the user guide; the user guide says the Check Conformance page reads only workspace files. Release notes for the GitHub Release are drafted. **Not tagged yet:** waiting for the owner's check of the desktop app and a green CI on the final commit.
- **Left open on purpose:** B-080 (Contracts store keys; needs a decision, see the pre-release batch entry), B-006/B-007/B-008 and the other older items, code signing (B-035). **Not verified:** the Homebrew install and the GitHub Action at the new tag (they can only be tried after the release exists).

### 2026-11-21 — v0.7.1 released

- **Tag `v0.7.1` on `71e6d46`** (CI green on that exact commit). Release workflow green (all ten jobs); GitHub Release (13 files) is the latest release and carries the notes; the `v0.7.0` page has a "superseded" note about the Action. Docker `ghcr.io/fuvito/api-workbench:v0.7.1` prints `clrsig version v0.7.1`; Scoop updated to 0.7.1 by the tap-bump commit and installed on Windows (`clrsig version v0.7.1`); `action.yml` at the tag parses (25 inputs) and `TestActionFileIsValid` passed in CI on that commit.
- **Still not verified:** the Homebrew install (no Mac) and a real workflow run of the Action at `@v0.7.1` (the file is validated, the script was run locally). **Open:** B-080 and code signing (B-035); see `docs/planning/next_steps/2026-11-21-next-steps-after-0.7.0.md`.

### 2026-11-21 — 0.7.1 prepared

- Version 0.7.1 in `AboutDialog.tsx` (a 0.7.1 entry that says what was fixed), its two tests and the user guide. Release notes for the GitHub Release are drafted. Decision (owner): a patch release instead of moving the `v0.7.0` tag. The 0.7.0 release page gets a note that the Action must be used at `@v0.7.1`.

### 2026-11-22 — Findings from external testing, batch 1 (0.7.2)

- **Source:** the sandbox repository's `docs/clrsig-findings.md` (F-001 to F-021, found with v0.7.1); the whole list is tracked as B-082. F-001 and F-002 were already fixed in 0.7.x.
- **F-010 (false pass, the serious one):** a spec with `servers` matched nothing by path, so conformance skipped every response check, scenario steps were "not checked" and coverage showed 0%. `Spec.pathRouter` now builds the router without the servers and `Spec.relativePath` removes a server's base path (`/v1`) from the path, in the response check, the request check, `HasOperation` and coverage. The text run report adds `Spec: N of M responses were not compared with the spec (reason: n)` when any step was not compared. **Risk:** runs that were green because nothing was compared can now fail.
- **Generated requests (F-005, F-008, F-009, F-015, F-003, F-021):** credentials follow the operation's security scheme (`{{token}}`, `{{basicUser}}` / `{{basicPass}}`, `{{apiKey}}`; optional security adds none; global security is honoured), required cookie parameters become a `Cookie` header, array parameters follow `style` and `explode`, a media-type or schema-level `example` (and 3.1 `examples`) is the body, and form and multipart bodies are generated (the request check builds a real multipart document). Catalog: CS-REQ-003 added, CS-GAP-006 narrowed to XML bodies, CS-NC-001 notes the base path.
- **Not in this release:** batches 2 and 3 and the two decisions (F-018, F-020); see B-082.

### 2026-11-22 — Findings from external testing, batch 2 (0.7.3)

- **Negative probes:** `--tags` and `--paths` now limit the probes (a probe carries its operation's tags and path; filtered probes are left out, not listed as skipped); a required header gets a probe like a required query parameter; every `oneOf` / `anyOf` branch of a JSON body is probed with its own required fields (`... of branch N`); an operation whose authentication is optional (an empty security alternative) gets no "no credentials" probe. **Not changed:** the happy-path request still sends only the first `oneOf` branch.
- **Reports:** `ConformJSON` and `ConformJUnit` take the negative result (the CLI and the desktop export pass it): JSON gets a `probes` array and `passed` is false when a probe failed; JUnit gets one test case per probe, counted in tests and failures.
- **F-019:** `domain.Response` has `Truncated` and `ContentLength`; the executor trims the body to the limit and sets them; the response check reports kind `body-too-large` (limit and announced size) before any schema comparison, except for binary media types. Catalog: CS-RESP-013 and CS-PROBE-005 added, CS-PROBE-001 and 003 widened.
- **Open:** batch 3 (F-011, F-012, F-016, F-017, F-007) and the decisions F-018 and F-020 (B-082).

### 2026-11-22 — Findings from external testing, batch 3 (0.7.4)

- **Finding kinds (F-011):** the response check classifies body problems that are about the body as a whole: `body-empty`, `body-not-json`, `body-branch` (none or several `oneOf` / `anyOf` shapes, with the count; before it was reported as a missing field of the first shape) in `openapi`, and `conformance.Diagnose` turns them into `empty-body`, `invalid-body`, `no-branch-matched`; a type mismatch at the root is `wrong-type` like one at a field; value-rule breaks are `constraint`, `additionalProperties: false` breaks are `unexpected-property`; a failed `{{$function}}` is `dynamic-value-failed`, no longer `missing-value`. `body-too-large` has a finding too.
- **Check IDs (F-012):** `conformance.Finding.CheckID` (mapped from the kind in `checkIDFor`) appears as `checkId` in the JSON report, as `[CS-…]` at the start of the `--explain`, HTML, Markdown and JUnit explanation lines, and as a Check row in the desktop finding view. The default text output is unchanged. `other` findings have no ID.
- **F-017:** `conformance.invalidBodyValues` explains a JSON body made invalid by an unquoted environment value: field, `{{variable}}`, value and declared type (`Spec.BodyFieldType`); `ValidationError` gained `Expected`, `Got`, `Variable`.
- **F-007:** the runners use the spec's first server as the base URL when none is given, so the report and the "no operation got an answer" line name it.
- **F-016 (documented, not changed):** a bad dynamic function in a scenario is found before any request is sent (exit 2) by design; it is now CS-RUN-007 in the catalog, next to CS-RUN-002 for `conform`.
- **F-020 (behaviour change):** `clrsig coverage quality` exits 0 whether or not it finds gaps; `--fail-on-gaps` restores exit 1. CI steps that relied on the exit code must add the flag.
- **F-018:** a design proposal, `docs/enhancements/2026-11-22-response-time-assertions.md` (status Proposed); nothing built.

### 2026-11-22 — Response-time assertions, phase 1 (0.8.0; design: `docs/enhancements/2026-11-22-response-time-assertions.md`, accepted)

- **New scenario assertion `type: duration`** (additive, `schemaVersion` stays "1"; an older clrsig rejects a file that uses it): compares the response time in milliseconds (`Response.Duration`, the attempt that produced the response when `retry` is used) with `expected` using `eq`, `ne`, `gt` or `lt`; the failure says `the response took N ms; expected < L ms`. `scenario.Validate` requires a number of milliseconds (or a `{{variable}}`) and rejects `contains` / `matches`. Evaluated by `assertions.Evaluator`; reports label it `duration lt 500 ms`.
- **Desktop:** the step editor offers `duration` (numeric operators, a "max ms" hint). `format-spec.md`, the user guide, the AI prompt (only on request, with a margin) and the catalog (CS-GAP-005 now covers `conform` only) updated.
- **Not built:** phase 2 (`conform --max-response-time`) and phase 3 (recording durations in the Contracts store and baselines).
- **F-016 decision (owner):** a bad dynamic function in a scenario keeps stopping the run before any request (exit 2), documented as CS-RUN-007.

### 2026-11-22 — Response-time assertions, phase 2 (0.8.1)

- **`clrsig conform --max-response-time <ms>`** (default 0 = off): `conformance.Options.MaxResponseTimeMs` / `application.ConformInput.MaxResponseTimeMs`. An operation whose response took longer gets a `slow-response` violation **in addition to** its spec comparison (the response is kept). The violation's message holds the limit, not the measured time, so baselines stay stable; the measured time is in `DurationMs`, the finding's Got and the `--explain` text. Finding `slow-response`, check CS-RESP-014. Probes are not timed.
- **Wired through:** the CLI flag, the CLI Command Builder catalog (`max-response-time`, parity test), the GitHub Action input `max-response-time`, `ConformanceService` (`maxResponseTimeMs`), and the Check Conformance page (*Slowest acceptable response*, carried into Get CLI command).
- **Not built:** a per-operation limit (shape left open in the proposal) and recording durations in the Contracts store and baselines (phase 3). The MCP `conform` tool does not take the limit yet.

### 2026-11-22 — Response-time assertions, phase 3 (0.8.2)

- **Contracts store (additive):** `coverage.OperationResult` gains `lastDurationMs` and `slowestDurationMs` (omitted when zero, so older data and files stay valid and show a dash). `openapi.ExecutedRequest.DurationMs` feeds `ScenarioCoverage`, whose `ExercisedResult` carries the last and the slowest of the run (only requests that got a response count); the three producers (CLI `run`, desktop scenario runs, desktop conformance recording) pass the response time, and both accumulators merge with `coverage.MergeDuration` (last: this run's when a response arrived, else the stored one) and `max` for the slowest.
- **Shown:** the Contracts operation table (*Last / slowest*), the CSV (trailing `Last ms,Slowest ms`; existing columns unchanged), and the Markdown and HTML operation tables. Not in `coverage list` or `quality` text/JSON.
- **Baselines:** unchanged on purpose; a `slow-response` violation holds the limit, not the measured time.
- **Not built:** a per-operation response-time limit, and any failure on a trend (the proposal's non-goals). The proposal is complete otherwise.

### 2026-11-22 — Findings F-022 (writeOnly finding classified) and F-016 (bad function in a step) (0.8.3)

- A `writeOnly` property in a response (CS-RESP-011) was reported as kind `other` with no `checkId` and the generic "does not match what the spec declares". `conformance.Diagnose` now matches the validator message and gives it kind `write-only-property`, check ID CS-RESP-011, `where` (the property path), and its own why and fix (a write-only value may leak). Test: `TestFindings_WriteOnlyLeakHasItsOwnKindAndCheckID`; the catalog row cites it. Additive: the new kind value appears in JSON `findings` and the desktop finding view.
- **F-016 (reverses the earlier decision; owner request):** a bad `{{$function}}` in a scenario *step* no longer stops `clrsig run` before any request. That step fails when it is reached (not sent, error in the report, exit 1) and the others run per their fail policy; a folder run still runs the other scenarios. Problems in a scenario's own `variables:` still stop it before anything is sent (exit 2): `scenario.ScenarioLevel` filters `CheckDynamic`'s issues (Step 0). `clrsig validate` still reports every kind. Catalog CS-RUN-007 rewritten; tests `TestRun_UnknownFunctionInAStepFailsThatStepOnly`, `TestRun_BadFunctionInAScenarioVariableStopsBeforeAnythingIsSent`. **Risk:** a CI job that expected exit 2 for a typo in a step now sees exit 1.

### 2026-11-22 — Findings F-023, F-024, F-025 

- **F-023 (behaviour change):** a scenario step whose `{{name}}` has no value is **not sent** and fails with `not sent: no value for {{name}}` (URL, query, headers, auth and body, the same fields `conform` checks); later steps follow the fail policy. Before, the request went out with the braces in the URL. `variables.UnresolvedPlaceholders` is now the shared helper (`conformance.UnresolvedPlaceholders` wraps it). **Risk:** a scenario that relied on a literal `{{…}}` being sent (for example a body for a server-side template) now fails; a value that is meant literally can be given by a variable. The catalog row CS-RUN-001 now covers steps, and the user guide sentence ("a placeholder with no value is not sent") is now true for scenarios.
- **F-024:** `--seed` no longer depends on how the scenario file is spelled. The random values of a scenario come from the seed and a key made of its title (file name without extension when it has none; a repeated title gets `#2`, `#3` in run order), `seedKeys` in `apps/cli/run.go`; before, the key was the path as typed. **Behaviour change:** the values a given `--seed` produces differ from 0.8.3's (they now match the desktop, which already keyed by title). `bundle run` keys by the bundle's own file name, as before.
- **F-025:** `TRACE` is a valid method (`domain.MethodTRACE`, format spec) and an OpenAPI 3 path item's `trace` operation is generated, run by `conform`, probed and counted like the others; it is not read-only, so `--read-only` lists it as skipped. Swagger 2.0 has no `trace`.
- **Tests:** `TestRun_StepWithAMissingValueIsNotSent`, `TestRun_SeedGivesTheSameValuesForEverySpellingOfThePath`, `TestConform_RunsTraceOperations`.

### 2026-11-22 — Findings F-026 to F-032 (0.8.5)

- **F-026, F-027 (false passes):** `ValidateResponseByPath` checks a JSON body strictly after the library does (`strictJSONProblem`): bytes that are not UTF-8 and text after the value are `body-not-json` (`invalid-body`, CS-RESP-008). A status or header problem still comes first. `jsonpath` assertions already rejected trailing text and still do.
- **F-028:** a number beyond a 64-bit float (`1e400`) has its own finding, `number-out-of-range`, CS-RESP-015, that names the number and says it is a Clear Signal limit (it was kind `other` with a Go error text). A large integer for `type: integer` passes.
- **F-029:** the `--negative` summary says `FAILED` when any probe errored (CS-PROBE-006), as the exit code did, and says why.
- **F-030:** `domain.Response.HeaderValue` joins every value of a repeated header with `, `; header assertions and header extractions use it.
- **F-031:** `assertions.DecodeJSON` / `FormatValue`: jsonpath assertions and extractions keep an integer above 2^53 (or beyond int64) as its digits, and print a number in full (`1234567`, not `1.234567e+06`; this also fixes plain numbers of 7 or more digits).
- **F-032 (behaviour change):** a failed extraction fails the step and the run (exit 1, `passed: false`, headline FAILED). **Risk:** a scenario whose extraction silently found nothing used to exit 0 and now exits 1.
- **Tests:** `hostile_test.go`, `edge_assertions_test.go`, `TestNegativeText_ErroredProbesAreNotPassed`; catalog rows CS-RESP-015, CS-RUN-008, CS-RUN-009, CS-PROBE-006.

### 2026-11-22 — Findings F-033, F-034, F-035 (0.8.6)

- **F-033 (a 0.8.5 regression):** the strict single-document check added for F-026/F-027 only applies to `application/json` and `+json` (`isJSONDocumentType`); `application/x-ndjson`, `application/json-seq` and other types that merely contain "json" are not parsed as one document. A `+json` body with text after the value still fails.
- **F-034:** `ParseBytes` sets aside the `example` / `examples` of media types that are not JSON while the library validates the document (`setAsideNonJSONExamples`), so a valid XML example string no longer makes the spec invalid (exit 2); they are put back afterwards. A wrong example for a JSON media type is still rejected.
- **F-035:** the "no credentials" probe also removes an API key carried in a cookie (`dropCookiePair`), keeping other cookies; before, `Cookie: session=...` stayed and a correct server failed the probe.
- **Tests:** `TestConform_NDJSONIsNotOneDocument`, `TestParse_AcceptsAnExampleForANonJSONMediaType`, `TestParse_StillRejectsAWrongJSONExample`, `TestProbes_NoCredentialsDropsACookieAPIKey`; catalog rows CS-NC-009 and CS-PROBE-004 updated.

### 2026-11-22 — MCP `conform` takes `maxResponseTime` (0.8.7)

- The MCP `conform` tool accepts `maxResponseTime` (milliseconds, 0 = off, negative is an error) and passes it to `application.ConformInput.MaxResponseTimeMs`, like `clrsig conform --max-response-time`. Test: `TestMCP_ConformMaxResponseTime`.

### 2026-11-22 — Per-path response-time limits; Action install fix (0.8.8)

- **`clrsig conform --max-response-time-for /prefix=ms`** (repeatable): another limit for the operations under a path prefix. The longest matching prefix wins over `--max-response-time`; `0` switches the limit off there; a path limit works without a general limit. `conformance.Options.PathLimits`, `conformance.ParsePathLimits`, `application.ConformInput.PathLimits`. Carried by the GitHub Action (`max-response-time-for`, one per line), the MCP `conform` tool (`maxResponseTimeFor`, an array), the Check Conformance page (*Response-time limits for paths*) and the command catalog (deferred: the builder cannot express repeatable values yet, so Get CLI command does not carry it). The proposal's tag selectors are not built; the path prefix covers the stated need. Catalog: CS-RESP-014 extended, CS-GAP-005 is now only about trends.
- **Fix — the Action wrote the binary into the workspace:** `uses: fuvito/api-workbench@v0.8.7` downloaded `clrsig` to the current directory, so a repository with its own `clrsig/` folder (the sandbox has one) failed with `curl: (23)`. Found by the first real run of the Action (the sandbox's `action-smoke.yml`). It now installs into `$RUNNER_TEMP/clrsig-bin`; `TestActionInstallsOutsideTheWorkspace` guards it.
- **B-080 not built:** a hash in the Contracts store key would also split a spec that two scenarios spell differently (`../specs/api.yaml` and `../../specs/api.yaml`), which the Workspace page and the demo workspace rely on; waiting for the owner's choice (see the backlog).

### 2026-11-22 — CLI Builder: file name for the markdown format (not yet released)

- The builder's suggested report file (`clibuild.SuggestOutput`) had no extension for `markdown` and fell back to `.txt`; it now suggests `.md` and describes the format in the output note. `TestEveryReportFormatHasAnExtension` fails for any format the CLI offers that would fall back to `.txt`.

### 2026-11-22 — CLI Builder: browse buttons open where the field points (not yet released)

- The file and folder buttons next to a path field now open their dialog in the workspace when the field is empty, otherwise in the folder shown or the folder that holds the file shown (`pickerStart`: a relative value is read from the run-from folder; a value that does not exist yet opens its nearest existing parent; a web address opens the workspace). The run-from button does the same with its own value. `PickCliFile` and `PickCliFolder` take the current value and the run-from folder (Wails bindings regenerated). Tests: `TestPickerStart` and the builder tests.

### 2026-11-22 — CLI Builder: Server address from a running server (not yet released)

- When the Demo Server or the Conformance Server is running in the app, an empty **Server address** box (`base-url`) is filled with `http://localhost:<port>` and says where it came from. It is filled once per command and server, so a box the user clears or types in is never refilled or overwritten; the address is dropped again when the server stops, but only if it is still the one the builder wrote. `App` passes `runningServers` to `CliBuilderTab`. Tests: `Server address from a running server` in `CliBuilderTab.test.tsx`.

### 2026-11-22 — Findings from writing the Academy (0.8.9; source: `api-workbench-web/docs/clrsig-findings-from-academy.md`)

- **F1 (behaviour change):** `--tags` or `--paths` that selects no operation is an error: the run prints `NOTHING CHECKED`, names the filter, says how `--paths` matches and (on Windows Git Bash) that `MSYS_NO_PATHCONV=1` is needed, and exits `2`. A run that checked nothing for another reason (a spec with no operations, every operation skipped by `--read-only`) prints `NOTHING CHECKED` with the exit code unchanged. `ConformResult.FilterMatched`, `ConformOutput.NothingSelected` (also a warning on the Check Conformance page). **Risk:** a CI step with a mistyped filter used to be green and now exits 2. Catalog CS-RUN-010.
- **F2:** the fix for an undeclared status follows the status: 404 and 405 point at the route or method on the server; other 4xx say to read the answer; `OperationResult.BodySnippet` keeps the first 200 characters of a 4xx or 5xx body and the finding shows it (`Got`, and "The server's answer" in `--explain`).
- **F3:** `conformance.NetworkErrorKind` (unreachable, timeout, redirect loop, broken body, TLS) chooses the why and fix of CS-RUN-003; every operation keeps its own error unless the server is plainly down (all connection refused).
- **F4:** with `--baseline`, a run whose only failures are known ones prints `PASSED with N known violations` (the exit code was already 0). **F5:** a request-side finding is marked `(the request does not fit the spec; the answer was not judged)` on the first line. **F7:** a failed `schema` assertion shows `[CS-RESP-…]`, why and fix in the text report and `checkId` in JSON. **F8:** CS-RESP-007 names the rule and the offending value (`status must be one of [...]`, date-time without the regex). **F9, F10:** empty-spec headline, pluralised probe summary and an authentication-specific line for CS-PROBE-004. **F11:** `StepResult.SkipReason`, printed as `skipped: …` (failPolicy stop tells how to use `continue`). **F6:** documented in `--paths` help, the guide and the builder catalog (an exact-match form is not built).
- **Not changed:** the Docker and Homebrew checks; fixture and README fixes (D1–D4) belong to the sandbox and failure-catalog repositories.

### 2026-11-22 — v0.8.9 released

- **Tag `v0.8.9` on `34885b2`** (CI green on that exact commit). Release workflow green (all ten jobs); GitHub Release (13 files) is the latest and carries the notes; Scoop updated to 0.8.9 by the `chore: bump tap to v0.8.9` commit and installed on Windows; the installed binary shows `--paths /zzz` giving `NOTHING CHECKED` and exit 2 (and, in Git Bash, the path rewrite the message warns about). It also carries the three CLI Builder fixes listed above as unreleased.
- **Other repositories:** failure catalog `79c2901` (thirty READMEs used renamed folder names; `fm-020-01` and `fm-025-04` scenarios now run both steps), sandbox `5ee0206` (the failed-extraction description).
- **Not verified:** the Docker image run, the Homebrew install, the Action at `@v0.8.9`, and the sandbox's pinned expectations (`expectations/*.yaml`), several of which record 0.8.8 wording and will flip.

### 2026-11-24 — Check catalog as data, phase A of `docs/enhancements/2026-11-24-severity-and-check-ids.md`

- **`packages/core/checks`:** the checks that produce findings or "not checked" notes as data (`ID`, `Title`, default `Severity` failure/warning/note, `Area`); `All`, `ByID`, `SeverityOf` (an unknown ID is a failure). No dependency on other packages.
- **`conformance.Finding.Severity`** is set in `Diagnose` from that list; JSON conform findings and the desktop `ConformFindingIO` gain an additive `severity` (every existing check is a failure, so no outcome or exit code changes).
- **Guard tests:** every finding kind in `diagnose.go` must map to an ID in the list; every ID in the list must have a row in `what-we-check.md`; every row in that file must be in the list or in the test's documentation-only list (COV, DIFF, IMP, GAP and the run-level rows). Checked by adding a kind and an ID: both fail.
- **Not yet:** severity levels in reports and exit codes (phase B), baseline v2 (C), format validators (D).

### 2026-11-24 — Severity levels in reports and exit codes, phase B of `docs/enhancements/2026-11-24-severity-and-check-ids.md`

- **Core:** `conformance.OperationResult.Passed()` ignores findings whose check is not a failure; `Warnings()`, `ConformResult.OpPassed` / `WarningCount` / `FailOn`, `conformance.ViolationsFor` and `ViolationSeverity`; `application.ConformInput.FailOn` and `ConformOutput.Warnings`. `checks.WithSeverity` (tests and a later per-project setting) and `checks.ParseFailOn`. With a baseline, a warning counts as a violation only under `--fail-on warning`.
- **CLI, MCP, Action, builder:** `clrsig conform --fail-on failure|warning` (default failure; anything else is refused before a request is sent), MCP `failOn`, Action input `conform-fail-on`, catalog entry `fail-on` for conform (parity test).
- **Reports:** text shows `WARN`, a `!` mark and `PASSED with N warnings`; JSON adds `warnings` (report and operation) and `severity` on findings; JUnit makes a warning a passing case with `system-out`; HTML and Markdown show `WARN`; the explanation line starts with `(warning)`. Desktop: `failOnWarning` in the run input, `warnings` on operations, `withWarnings` in the output, a Fail on warnings option (carried into Get CLI command), a Warning chip and the warnings listed under Passing.
- **No behaviour change by default:** every existing check is a failure, so no result or exit code differs from 0.8.9 until a warning-level check exists (phase D / later). Tests lower a check with `checks.WithSeverity`.
- **Not yet:** baseline v2 (phase C), format validators (phase D); Playwright coverage for the warning chip.

### 2026-11-24 — Baseline v2, phase C of `docs/enhancements/2026-11-24-severity-and-check-ids.md`

- **Breaking change of the baseline file (`schemaVersion` "2"):** a violation is identified by `operation + check + where + rule`; `summary` is only for reading. `conformance.Violation` carries both identities (`Key` and `LegacyKey`), so one run can be compared with either format. Constraint violations keep their sub-rule (`rule`); a violation with no check ID is `other` with the validator text as `rule` (the one wording-sensitive identity left); probes map to CS-PROBE-001 to 004.
- **Version 1 is still read** (`Baseline.Legacy`): compared by the old wording, flagged in the baseline summary ("old format ... rewrite it with --write-baseline"), never written back (`Marshal` refuses). `--write-baseline` always writes version 2. A version 2 file is refused by older clrsig ("not supported"); a newer-than-2 file is refused here.
- **Evidence:** `apps/desktop/wails/testdata/baseline-v1-0.8.9.yaml` was produced by the pre-change code against the Conformance Server; `TestBaselineWrittenBy089StillWorks` runs it live (six known, none new, none fixed) and records and checks a version 2 baseline. Tests for rewording, constraints, probes, v1 compare, parse errors and a CLI round trip (v1 works, upgrade by `--write-baseline`).
- **Policy:** `docs/process/schema-migration-policy.md` section 5 gained the clause that machine-written regenerable files migrate by regenerating (no `clrsig migrate`).
- **Risk:** a CI job that compares a version 1 baseline keeps working until the validator wording changes; the baseline summary now says when to upgrade. `format-spec.md` and the user guide updated.

### 2026-11-24 — Format validators, phase D of `docs/enhancements/2026-11-24-severity-and-check-ids.md` (B-053)

- **Behaviour change (can turn a green run red):** `format: email`, `uuid`, `ipv4` and `ipv6` are now checked (`date`, `date-time` and `byte` already were); `openapi.SupportedFormats` lists them. A mismatch is a CS-RESP-007 constraint failure (`where` = the field, the finding names the format). `email` accepts a single address without display name, spaces or comments and allows a domain without a dot; `uuid` follows RFC 9562 (versions 1 to 8, nil and max). Unknown formats (`uri`, `hostname`, ...) are accepted as the OpenAPI specification allows: CS-GAP-001 is narrowed to them and pinned by a test.
- **Global effect:** the validation library keeps format validators in package-level maps, so the check also applies to generated requests and to the `schema` assertion, in every interface.
- **A spec still loads when its own example breaks one of these formats** (`Spec.IgnoredExampleProblem` keeps the message; examples are then not validated at all). Without that rule a spec with `example: "123"` on a uuid would have turned from valid into a parse error (exit 2). A wrong-typed example is still refused. Surfacing the ignored example to users is part of the spec lint (B-086).
- **Evidence:** `TestFormats_*` (every supported format, valid and invalid values, the message, the example rule), the catalog rows flipped from KnownGap to caught for email and uuid; the repository's CI steps against the example server still pass (checked locally).
- **Not done:** `uri`, `uri-reference`, `hostname`, `time`, `duration`; the release notes for 0.9.0 (phase E).

### 2026-11-24 — 0.9.0 prepared (phase E), not tagged

- Version 0.9.0 in `AboutDialog.tsx` (entry dated `unreleased`), its tests and the user guide; draft GitHub notes in `docs/process/release-notes-0.9.0-draft.md` with the two changes that can turn CI red first (formats, baseline format 2). **Waiting for:** the owner's answers to section 9 of the proposal and a green CI on the final commit; then set the date and tag.

### 2026-11-24 — v0.9.0 released

- **Tag `v0.9.0` on `19956dd`** (CI green on that exact commit). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published (formats and baseline format 2 first); Scoop updated by the tap-bump commit and installed on Windows (`clrsig version v0.9.0`); the released CLI shows `--fail-on`. The draft notes file was deleted after publishing.
- **Not verified:** the Docker image run (no daemon on the machine), the Homebrew install (no Mac) and the Action at `@v0.9.0`.

### 2026-11-24 — Project file `clrsig.yaml`, phase 1 of `docs/enhancements/2026-11-24-init-and-project-config.md`

- **Core:** `packages/core/projectconfig` (`Discover`, `Load`, `Parse`, `ForCommandLine`): `schemaVersion: "1"`, YAML or JSON through one model, keys checked exactly (unknown keys are errors with a "did you mean", `x-` kept), values checked with the flags' own functions (`checks.ParseFailOn`, `conformance.ParsePathLimits`), `${...}` rejected, two files in one folder is an error, search stops at the first file / `.git` / the home folder.
- **CLI:** persistent `--config` and `--no-config`; `applyProjectConfig` (`apps/cli/projectconfig.go`) fills only flags and arguments the user did not give: `conform` (spec, environment, baseUrl, the `conform` keys, reports), `run` (environment, `run.scenarios`, `run.failFast`, reports), `validate` (`run.scenarios`). Paths are relative to the file and shown relative to the current folder; stderr says `Using clrsig.yaml (...)`. A missing argument now fails with "conform needs a spec: pass one, or set spec: in a clrsig.yaml" instead of cobra's argument-count message.
- **Clarified:** `spec` does not apply to `run`; `impact` does not read the file yet.
- **Not yet:** `clrsig init` and `init github-actions` (phase 2), `config show` (phase 3), desktop (phase 4). Docs: `format-spec.md` "Project File", user guide.

### 2026-11-24 — `clrsig init` and `init github-actions`, phase 2 of `docs/enhancements/2026-11-24-init-and-project-config.md` (B-021)

- **Core:** `packages/core/scaffold` (`ProjectEntries`, `Apply`, `WriteNew`, `GitHubWorkflow`). Everything is created only when missing (hard link of a temporary file, so a reader never sees half a file and nothing is replaced); every path is checked to stay inside the folder, links resolved, before anything is written; a folder that exists is not touched (no `.gitkeep` added); another project file name (`clrsig.yml`, `.json`) counts as the project file.
- **CLI:** `clrsig init [folder] [--spec <file-or-url>] [--base-url <url>] [--dry-run]` creates `clrsig.yaml` (read-only by default), `environments/local.yaml`, `environments/ci.yaml` (token and base URL as `${NAME}` references), and `scenarios/`, `requests/`, `specs/`; it prints created and kept files and the next commands. A local `--spec` must parse; a URL is never fetched. `clrsig init github-actions` prints a workflow to stdout (spec and environment from the project file, the running release pinned); `--write [--output file]` saves it and refuses an existing file.
- **Evidence:** parsers read back what `init` writes (project file, environment files); a test checks every `with:` key of the generated workflow against `action.yml`; end to end: empty folder, `init --spec ... --base-url ...`, then `clrsig conform` with no flags passes read-only; idempotence, no overwrite, dry run, path and symlink escapes, no network.
- **Not yet:** `clrsig config show` (phase 3), desktop reading the file (phase 4), the CLI Command Builder note. Docs: user guide, CI guide.
- **Action:** `action.yml` no longer passes an empty `spec` or `scenario` input as an empty argument (for `run`, `conform`, `validate`), so a `clrsig.yaml` in the checkout can supply it; an input still wins.

### 2026-11-24 — `clrsig config show` and the builder note, phase 3 of `docs/enhancements/2026-11-24-init-and-project-config.md`

- **One table:** `configSettings` (`apps/cli/projectconfig.go`) says which key supplies which flag or argument on which command; applying the file and `config show` both read it. `projectconfig.Keys()` lists the format's keys and `TestConfigSettingsCoverEveryKeyAndRealFlag` fails if the two differ or a named flag does not exist. The refactor changed no behaviour (the phase 1 tests pass unchanged).
- **`clrsig config show [conform|run|validate]`:** for each command, every setting, its value and `file` or `default`; no project file, `--no-config` and a bad command name each have their own message. It applies the file to a fresh copy of the command, so it reports what the command would use.
- **CLI Command Builder:** `clibuild.Build` adds an info message when a `clrsig.yaml` applies where the command is run ("the command shown is written in full and does not depend on it; run clrsig config show <command>") for conform, run and validate; the command itself is unchanged.
- **Not yet:** the desktop (phase 4): Check Conformance and the Workspace page reading the file, and a card that suggests `init`.

### 2026-11-24 — Desktop reads the project file, phase 4 of `docs/enhancements/2026-11-24-init-and-project-config.md`

- **Core:** `projectconfig.InFolder` (only that folder, no walk up) and `Config.SetKeys`; `workspaceinfo.Report.ProjectFile` (found, path, error, keys) and two attention items: `project-file-invalid` (what / where / why / fix, with the parser's message) and `project-file-path` (the spec or environment it names does not exist).
- **Desktop:** `DashboardService` carries `projectFile`; `ConformanceService.GetConformContext` carries `projectDefaults` (spec, environment, base URL, tags, paths, negative, fail on warning, timeouts and limits). A path is used only when it is inside the open workspace and exists; `conform.readOnly: false` is not applied and says so. The Workspace page has a **Project file** card (what the file gives, or the `clrsig init` command to run in a terminal when there is none); Check Conformance preselects the file's values once and says where they came from.
- **Tests:** core, service and component tests; Playwright (173) passes against a dev server on a free port.
- **Done:** all four phases of the proposal. **Not done:** a button that runs `init` from the app (the card shows the command; writing files stays an explicit act in a terminal).

### 2026-11-24 — `clrsig conform --setup` (B-084)

- **Core:** `application.RunSetup` runs a scenario against the conform environment and returns the environment to use: the input plus what the steps extracted (later steps win, `--var` names are kept as typed). A value whose name looks like a credential (`reporting.IsSecretName`) is marked secret, so every report masks it. A scenario that fails, or cannot start, returns the environment unchanged and `Passed: false`.
- **CLI:** `clrsig conform --setup <scenario>`: the scenario is validated and run before the check; its `{{baseUrl}}` is filled from `--base-url` when the environment has none (and that value stays out of the check's environment); a failure prints the setup's report and stops with exit 2 before any operation is sent; the note names the values made available, never the values. `conform.setup` in `clrsig.yaml`, the Action input `setup`, the builder catalog entry.
- **Desktop:** Check Conformance → Options → **Run a scenario first** (the workspace's scenarios), `setupScenario` in the run input, `setupNote` in the result, preselected from `conform.setup` and carried into Get CLI command. The scenario must be inside the workspace.
- **Tests:** a login feeding a secured operation (and the same run without `--setup` reporting it not sent), no leak in text, JSON, HTML, Markdown or JUnit, a failed login stops before the check (exit 2, no operation sent), `--var` wins, invalid and missing scenario files, the project file key and `config show`; service test with a failed login and a path outside the workspace; component tests.

### 2026-11-24 — `clrsig validate --strict` (B-020)

- **Core:** `scenario.Lint(sc, LintOptions{Env})`: warnings for a step with no assertions that extracts nothing, an extraction no later step uses, and (with an environment) a `{{name}}` nothing defines (scenario variables, earlier extractions, the environment; `$functions` are not names). Disabled steps are ignored. A missing `requestRef` was already an error in `Validate`.
- **CLI:** `validate --strict [--env file]`: warnings print as `warning: ...` under the file; with `--strict` a warning makes the file not valid (exit 1, the summary and JSON `valid` agree, JSON gains `warnings`); without it nothing changes. `environment:` in `clrsig.yaml` now also supplies `--env` for `validate`. Action inputs `strict` (and `env` with it).
- **Not done:** the same findings as Workspace page attention items (B-071), which would reuse `scenario.Lint`.

### 2026-11-24 — 0.9.1 prepared, not tagged

- Version 0.9.1 in `AboutDialog.tsx` (entry dated `unreleased`), its tests and the user guide; draft GitHub notes in `docs/process/release-notes-0.9.1-draft.md`. It carries the project file, `init`, `config show`, `conform --setup`, `validate --strict` and the desktop reading the file; no existing result or exit code changes without a `clrsig.yaml` or a new flag. **Waiting for:** a green CI on the final commit, then set the date and tag.

### 2026-11-24 — v0.9.1 released

- **Tag `v0.9.1` on `bbd4350`** (CI green on that exact commit). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published (no result or exit code changes without a `clrsig.yaml` or a new flag); Scoop updated by the tap-bump commit and installed on Windows (`clrsig version v0.9.1`); the released CLI shows `validate --strict` and `init`. The draft notes file was deleted after publishing.
- **Not verified:** the Docker image run (no daemon on the machine), the Homebrew install (no Mac) and the Action at `@v0.9.1` (its new `setup` and `strict` inputs and the empty-argument fix are the part worth trying in a real workflow).

### 2026-11-24 — Weak scenarios on the Workspace page (B-071, page half)

- **Core:** `workspaceinfo.Inspect` runs `scenario.Lint` (the findings of `validate --strict`, without the environment rule, which the page already reports with the environment in view) after resolving `requestRef` files, and adds one **information** item per weak scenario (`scenario-weak`: what, where, why = one line per finding, fix). The page renders a multi-line Why. It adds to "Needs attention", so a workspace of scenarios without assertions shows one item each.
- **Fix (also in the CLI, `validate --strict`):** a value used only inside a request file a step references was reported as an extraction nobody uses; both now resolve `requestRef` files (next to the scenario and in the sibling `requests/` folder) before linting. Released 0.9.1 has the false positive.
- **Not done:** the other half of B-071: `clrsig validate` printing the workspace's other attention items.

### 2026-11-24 — `clrsig conform --changed-against` (B-085; design: `docs/enhancements/2026-11-24-conform-changed-operations.md`)

- **Core:** `openapi.ChangedOperations(base, revision)` (`ChangeSet`: added, modified, removed, unchanged, unattributed spec-level changes; a changed shared schema counts for each operation that uses it, as `Diff` reports it); `conformance.Options.OnlyOperations` (requests and negative probes, combined with tags and paths), `conformance.Scope` (`Line()`, shown in the text, HTML and Markdown reports and as `scope` in the JSON report); `application.ConformInput.OnlyOperations` and `Scope`.
- **CLI:** `conform <spec> --changed-against <ref>` (local file and git, as `diff --against`; `gitSpecAt` now names the flag in its errors). Only new or changed operations are sent; the rest show as skipped. Nothing changed: `NOTHING CHECKED`, exit 0 (not the exit 2 of a filter that matches nothing). The builder catalog entry and the Action input `changed-against` exist.
- **Bug fix for every limited run:** a baseline entry was reported as fixed when its operation had simply not been sent (`--tags`, `--paths`, `--read-only`). `conformance.CompareChecked` / `CheckedOperations` now call an entry fixed only when its operation was sent.
- **Behaviour change:** `--write-baseline` is refused together with `--tags`, `--paths` or `--changed-against` (it would drop the entries of the operations left out); record a baseline with a full run.
- **Limits, documented:** it follows the spec only (a server fault with no spec change is invisible) and unattributed spec-level changes do not widen the check; keep a full run on the main branch.

### 2026-11-24 — `conform --format github`: pull-request annotations (B-087)

- **Core:** `reporting.ConformGitHub(result, neg, locator)` renders GitHub workflow commands: an error per failing finding (a warning-level check is a warning), titled `<check ID> <METHOD> <path>`, with what / where / why / fix in the message, text redacted like every report, `%`, line breaks (and `:` `,` in properties) escaped; accepted negative probes are errors; one closing notice with the counts and the scope line. `openapi.OperationLines` finds the line of each operation in a YAML or JSON spec (yaml.v3 nodes), so an annotation points at the operation; a URL spec, or a file outside the current folder, leaves the annotation on the run.
- **CLI:** `--format github` is a screen format of `conform` only (`planReportsWith`): not a `--report` file, not offered by `run`, `diff` or `bundle run`. The Action's `format: github` works for `conform`.
- **Not done:** annotations for scenario runs (`run`: step lines in the scenario file) and `diff`.

### 2026-11-24 — Backlog batch: B-071 (CLI half), B-090, B-092, B-093, B-094, B-095; B-088 and B-091 reviewed

- **B-071 (CLI half):** `validate --strict` also warns when a scenario's `specFile` does not exist, and with `--env` for every `${NAME}` the environment needs that no process variable sets (printed to stderr, fails the strict check). With the Workspace page items this covers what the page showed.
- **B-090 (CI gaps):** CI now runs `go vet` (core, CLI, desktop), `go test` for the CLI and the desktop Go module (neither ran in CI before: only their builds did), the frontend Vitest suite, and the Playwright browser tests against the mock bridge in their own job. A test (`packages/core/doccheck`) checks every relative Markdown link. **Not added:** a vulnerability scanner (a tool outside the locked list; needs an owner decision). If the new CI steps fail on Linux for a reason that only shows there, fix the test, not the step.
- **B-092:** a **Copy as issue** button on every finding (Check Conformance and the scenario result): the check ID, summary, operation, expected, got, where, spec place, why and fix, and the version, as plain text for a bug tracker. Findings shown in the desktop now go through the same redaction as the reports (`reporting.Explain`): before, a secret that came back in a response could appear in a finding the page showed. Not done: an anchor and button in the HTML report.
- **B-093:** `doccheck.TestFormatSpecNamesEveryField` reflects over the request, scenario, environment, bundle and project file types and fails if a serialized field is not named in `format-spec.md`.
- **B-094 (partly):** the app's version is one constant (`APP_VERSION`, the newest release-notes entry in `AboutDialog.tsx`) used by the dialog and its tests, and `doccheck.TestVersionsAgree` fails if the user guide header says another version. Not done: rendering the notes from a `docs/CHANGELOG.md`.
- **B-095:** the engineering changelog moved from section 10 of `CLAUDE.md` to this file (`docs/process/engineering-changelog.md`); `CLAUDE.md` keeps the rules and a pointer (about 200 lines instead of 990 loaded in every session). New entries go here.
- **B-088 (data-driven scenarios):** not built. The earlier analysis (future enhancements 17, "think twice": a large change to the scenario format and the runner that moves toward load and data testing, which is out of scope, with no evidence of demand) still holds. The backlog row says so.
- **B-091 (actions on findings):** proposal written (`docs/enhancements/2026-11-24-fix-actions.md`), recommending to defer: only one finding has a button today, and attention items already carry a target.

### 2026-11-24 — 0.10.0 prepared, not tagged

- Version 0.10.0 in `AboutDialog.tsx` (dated 2026-11-24), the user guide (`TestVersionsAgree` checks they agree); draft GitHub notes in `docs/process/release-notes-0.10.0-draft.md`. The notes lead with three behaviour changes: `--write-baseline` refused with `--tags`/`--paths`/`--changed-against`, a baseline entry is fixed only when its operation was sent, and the stricter `validate --strict`. CI now runs the CLI and desktop Go tests, `go vet`, Vitest and the browser tests; the first run on Linux found two test-only problems (the parity test built the CLI with an isolated module cache, a temp workspace test set only the Windows temp variables), fixed in `ed9f16b`.

### 2026-11-24 — v0.10.0 released

- **Tag `v0.10.0` on `255aa92`** (CI green on that exact commit, including the new CLI, desktop Go, Vitest and browser steps). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published (the three behaviour changes first); Scoop updated by the tap-bump commit and installed on Windows (`clrsig version v0.10.0`); the released CLI shows `--changed-against` and `--format github`. The draft notes file was deleted after publishing.
- **Not verified:** the Docker image run (no daemon on the machine), the Homebrew install (no Mac) and the Action at `@v0.10.0` (new inputs `changed-against`, `setup`, `strict`; `format: github`).
- **Open:** B-091 (proposal recommends deferring), B-088 (reviewed, not proposed), the vulnerability scan of B-090, the HTML report anchor of B-092, the rendered `CHANGELOG.md` of B-094, annotations for `run` and `diff`.

### 2026-11-24 — GitHub Action self-test in CI

- A CI job (`action-selftest`) runs `action.yml` from the commit (`uses: ./`) against the example server: `conform` with an environment and a JUnit report must pass, `validate` must pass, and a run that fails (a `paths` filter that matches nothing, exit 2) must hand its exit code on through the `result` output. It uses the latest *released* clrsig, so it may only use inputs that release already has; the static check in `apps/cli/action_test.go` covers inputs added since. This is the first time the Action script runs in CI; before, only its YAML and shell syntax were tested.

### 2026-11-24 — Baselines in the Check Conformance page (B-006)

- **Service:** `ConformRunInput.BaselinePath` (inside the workspace; the file is read as `clrsig conform --baseline` does, version 1 and 2) and `ConformRunOutputIO.Baseline` (`known`, `new`, `fixed` with operation, check, where and summary, and `legacy`); the run verdict (`Failed`) already accounted for the baseline. `RecordConformBaseline(path)` writes the latest run as a version 2 baseline atomically, refusing before a run, after a run limited by tags or paths (`lastFiltered`), outside the workspace and for a name that is not .yaml, .yml or .json. `ConformContextIO.Baselines` lists workspace files named like a baseline; `conform.baseline` in `clrsig.yaml` preselects one.
- **Page:** Options → **Baseline**; a Baseline region with the three lists (new first, red); "all known to the baseline" in the headline when only known violations fail; **Record as baseline** in the Summary panel, with a replace confirmation when the file exists, then the file is chosen for later runs.
- **Tests:** service test (record, replace, compare, limited run refused, outside the workspace, bad extension, a 0.8.9 file accepted and flagged) and component tests. Not carried into Get CLI command: the builder catalog has no baseline mode yet.

### 2026-11-24 — Spec lint (B-086; decision D4: part of `validate` and a card on the page)

- **Core:** `Spec.Lint()` (`packages/core/openapi/lint.go`): CS-SPEC-001 operation without an operationId (warning), CS-SPEC-002 `required` names a property the schema does not declare (error; schemas that compose with allOf/oneOf/anyOf or allow additional properties are not judged; request bodies, responses and component schemas are walked), CS-SPEC-003 an example that broke a checked format (the ignored example of 0.9.0, warning). A duplicate operationId and an undeclared path parameter are not listed: the OpenAPI parser already refuses such a spec. The three checks are in `checks` and in the catalog (section 2.5).
- **CLI:** `clrsig validate --spec <file>` (scenarios optional); errors fail, warnings are notes and fail only with `--strict`; JSON gains `notes`. Action: `spec` for `validate`. **Desktop:** `InspectConformSpec` returns `lint` and Check Conformance shows a Spec health region as soon as a spec is chosen.
- **Our own specs** (example server, Conformance Server, demo) are clean.

### 2026-11-24 — Community scaffolding (B-032) and the path to 1.0 (B-037)

- **B-032:** `CONTRIBUTING.md` (how to report, propose and what a change must satisfy, the commands to run first), GitHub issue forms (a wrong or missing finding with a check ID field, a bug, a feature idea; blank issues off), a pull-request template with the checklist, a feedback link in the README and in the About dialog (`lib/external.ts` opens it in the system browser through the Wails runtime). **Not done, and needs the repository settings:** GitHub Discussions (turn it on under Settings, then add a contact link to `.github/ISSUE_TEMPLATE/config.yml`).
- **B-037:** `docs/process/path-to-1.0.md`: what 1.0 promises (files, command line, checks, release), eleven criteria with where each stands today, the compatibility rule proposed for 1.x, and a recommendation (accept; aim for 1.0 when the migration policy, the frozen CLI surface, the documented JSON report, signed builds and outside use are in place). For the owner to accept or change.

### 2026-11-24 — `run --format github` (B-087, the scenario half)

- **Core:** `scenario.StepLines(data)` (the line of each step in a scenario file, yaml.v3 nodes) and `reporting.RunGitHub(runs)`: an error for each step that could not be sent, each failed assertion and each response that breaks the spec (the title carries the check ID of the spec problem), on the line of the step; a scenario that could not start is annotated on the file; text is redacted like the other reports; one closing notice with the counts.
- **CLI:** `--format github` is now a screen format of `conform` and `run` (not a `--report` file; `diff` and `bundle run` do not offer it). **Not done:** annotations for `diff` and `bundle run`, and the HTML report anchor of B-092 (no value without scripts in a self-contained report).

### 2026-11-24 — 0.11.0 prepared, not tagged

- Version 0.11.0 in `AboutDialog.tsx` (dated 2026-11-24) and the user guide; draft GitHub notes in `docs/process/release-notes-0.11.0-draft.md`. Additive only: baselines and Spec health in Check Conformance, `validate --spec`, `run --format github`, the community files. No existing result or exit code changes.

### 2026-11-24 — v0.11.0 released

- **Tag `v0.11.0` on `71669c9`** (CI green on that exact commit, including the Action self-test). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published; Scoop updated by the tap-bump commit and installed on Windows (`clrsig version v0.11.0`); the released CLI shows `validate --spec` and `run --format github`. The draft notes file was deleted after publishing. The first tag push was blocked by the permission check and done after the owner confirmed.
- **Not verified:** the Docker image run (no daemon on the machine) and the Homebrew install (no Mac). The Action is now exercised in CI by the self-test (with the previous release of clrsig); its new `spec` input for `validate` and `format: github` for `run` are checked only statically until the next self-test uses a release that has them.
- **Open:** B-091 (proposal recommends deferring), B-088 (reviewed, not proposed), the vulnerability scan of B-090, GitHub Discussions (a repository setting), the owner decision on `docs/process/path-to-1.0.md`, annotations for `diff` and `bundle run`, a rendered `CHANGELOG.md` for B-094.

### 2026-11-24 — Sandbox repository adopts v0.11.0

- **What:** `api-workbench-sandbox` moved its pin from v0.8.9 to v0.11.0 (commits `3358e22`, `9111946`; CI green). Expectations that flipped: `gap-format-email-uuid` now fails with CS-RESP-007 (renamed `resp-007g-format-email-uuid`; a `uri` case is the CS-GAP-001 fixture; contract-fail is 27 of 37 failing); `conform-fail-fast` and the baseline ratchet (a baseline is now recorded from a full run, since `--write-baseline` with `--paths` is refused). Five cases added for `--format github`, `--fail-on`, `validate --spec`, `validate --strict` and `run --format github`.
- **Why it matters:** the sandbox is the first consumer to meet the 0.9.0 format checks and 0.10.0 baseline rules; both were deliberate behaviour changes, and its nightly job (clrsig from `main`) would have gone red.
- **Not done:** `--changed-against`, `init`, `config show` and `--setup` have no sandbox case yet.

### 2026-11-24 — Conformance screenshots show check IDs, severity and the baseline

- **What:** the screenshot suite `screenshots-conformance.spec.ts` now feeds the page what the product reports since 0.9.0: a `checkId` and `severity` on each finding, a baseline (2 known, 1 new, 1 fixed) and a spec-health warning. `docs/images/15-conformance-results[-light].png` and `16-scenario-spec-conformance[-light].png` regenerated. The mocked data mirrors the shapes in `bridge.ts`; it is not a captured run.
- **Why:** the images were from before 0.9.0 and showed none of the new fields; the website uses the same files.
- **Not done:** the Workspace page (17) and the CLI builder shots were not regenerated; they were not changed by 0.9-0.11 except for lint cards on the Workspace page.

### 2026-11-25 — 0.11.1 prepared, not tagged: the Action and the documented way to use it (batch A of the 2026-11-25 round)

- **Stale second Action:** `clrsig-action/action.yml` was a copy from 2026-11-17 without 18 inputs, `read-only` among them. GitHub only warns about an undeclared input, so such a step sent every operation (read from the file; not reproduced on a runner). It is now identical to the root file; `TestSubdirectoryActionIsTheSameAsTheRootAction` keeps it so.
- **Download verification:** the install step compares the binary with the release's `.sha256` and fails, removing the file, when it is missing or different. `TestActionVerifiesTheDownload` runs the real script with a fake `curl`. The script was also run on Windows against the published v0.11.0 assets with the Linux, macOS and Windows runner values: all three verified. It does not protect against a compromised release.
- **macOS:** `${VAR,,}` (bash 4) replaced with `tr`; the Action self-test now runs on `ubuntu-latest` and `macos-latest`.
- **Docs and `init github-actions`:** `@v1` (no such tag) replaced with exact release references; the generated workflow asks for `contents: read`; shown and generated workflows use our CI's checkout, upload-artifact and setup-go versions. Guards: `TestDocumentedActionRefsNameThisVersion` (against `AboutDialog.tsx`, not git tags, so it works in a shallow checkout; the references name an unpushed tag between the release commit and the tag) and `TestShownWorkflowsUseTheSameActionVersionsAsCI`.
- **Catalog:** CS-GAP-012, a negative probe passes on any 4xx; the CS-PROBE section says so.
- **Terminology:** bare "contract testing" removed (including `CLAUDE.md` section 1, agreed by the owner); `TestNoBareContractTestingTerm`. The user guide's section 8 heading and anchor changed.
- **Backlog:** six finished or duplicate rows ticked, leftovers of ticked rows and the new ideas given IDs (B-096 to B-119).
- **Behaviour change:** workflows using the subdirectory Action now have their ignored inputs honoured (on `@main` as soon as this is pushed); the Action fails without a matching checksum. No `clrsig` check, result or exit code changes.
- **Not verified:** the Action on a GitHub runner (both legs run on the next push), the browser tests (not run locally).

### 2026-11-25 — v0.11.1 released

- **Flaky test fixed first (`496dd58`):** the sidebar-choice test of Check Conformance failed in CI on `5806ac0` with `onResult` called 0 times. The callback runs in an effect, which can run after the headline is on screen; delaying the callback locally gave the same error, and the test now waits. It also set no run result of its own and passed only on one left by an earlier test (alone it timed out). The component did not change.
- **Tag `v0.11.1` on `496dd58`** (CI green on that exact commit, all eight jobs, the Action self-test on Linux and macOS). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published; the four CLI binaries match their published `.sha256` files and the Homebrew and Scoop manifests carry the same hashes; Scoop updated and installed on Windows (`clrsig version v0.11.1`); the released CLI's `init github-actions` pins `@v0.11.1` and asks for `contents: read`. The draft notes file was deleted after publishing.
- **macOS (CI, on `ff47d6c`):** the new install script ran with `/bin/bash`, downloaded v0.11.0, verified it and installed it. The old script was not run there.
- **Not verified:** the Docker image run (the daemon was not running), the Homebrew install (no Mac), and a workflow that uses the Action by its remote reference `@v0.11.1` (the self-test uses `uses: ./`).
- **Open:** batches B to E of `docs/reports/check-2026-11-25-improvement-ideas.md`.

### 2026-11-25 — The example server follows its own spec (batch B, B-111)

- **Why:** the README sends new users to it, and `conform --negative` failed against it. The spec declared bearer auth on `GET` and `POST /users` that the server did not check, its `ErrorResponse` schema (`error`) matched none of the server's RFC 7807 bodies (hidden because the media type differed, so no error body was ever compared), and `/health` did not declare its plain-text answer.
- **Server:** enforces the declared auth (other methods still get 405 without a token); a login with a missing field is 422 and does not count against the rate limit; `POST /admin/reset` also restores the sample users.
- **Spec:** `ProblemDetails` as `application/problem+json`; 400, 401, 422 and 429 declared where the server sends them; `text/plain` for `/health`. Still eight operations.
- **Scenarios:** `pagination` and `problem-details` log in first (one more step each).
- **Guards:** `examples/server/server_test.go` (conformance, every probe rejected for the tested reason, a broken problem body is reported, auth, reset, every example scenario) runs in the CI integration job; the quickstart job also runs `conform --negative` after a reset.
- **Checked locally:** the CI sequence and all eleven scenarios with the built CLI; ten pass and `contract-violation` fails as it is written to.
- **Example scenario keys (B-120, older than this change):** steps used `title:` (29) and `description:` (3), which a step does not have, so they ran unnamed and `clrsig validate` rejected 10 of 11 files. Renamed to `label:` and `notes:`; `TestExampleScenarioFilesAreValid` decodes each example strictly and validates it.
- **Not done:** B-121 (whether the product should report unknown keys). No product code changed.

### 2026-11-25 — One path in every conformance report, and "not sent" counted apart (batch C, B-112 and B-113; for 0.12.0)

- **Paths:** `OperationResult.ReportPath()` is what text, Markdown, HTML, JUnit names, GitHub output and coverage lists show (`/users/{id}`); `conformance.SpecStyle` does the same for the baseline comparison's lines and the cumulative-coverage line. `Path` is unchanged: baselines, `--paths`, history and Contracts coverage use it. JSON keeps `path` and adds `specPath` on operations and conformance coverage entries.
- **Counts line:** operations not sent for lack of a value are shown as `not sent`, apart from `failed`, only when above zero. `Counts()`, JUnit totals, JSON, verdict and exit codes are unchanged.
- **Guards:** `reporting/conform_paths_test.go` (every format, JSON additivity, the counts line, baseline keys). A baseline written by the released v0.11.1 was read by this build: 2 known, 0 new.
- **Behaviour change:** JUnit test names of operations with path parameters change once, so CI tools that keep history see new tests; scripts that parse the counts line of a run with unsent operations see a new part.
- **Sandbox:** run against its local server, all six suites passed with v0.11.1; this build failed one pattern, updated to accept both wordings (it passes with both). Its nightly job builds clrsig from `main`, so push the sandbox first.
- **Desktop page (B-122):** the service sends `specPath` with each operation and names the progress line and baseline list by the spec path; the page shows it in rows, problem cards and copied issues. `conformance_paths_test.go` (service) and a `ConformanceTab` test; both failed before the change.
- **Not done:** not released; the version is still 0.11.1.

### 2026-11-25 — v0.12.0 released

- **Contains** batches B and C of `docs/reports/check-2026-11-25-improvement-ideas.md` and B-122. The sandbox's one changed expectation was pushed first (`a0918ad`); its CI passed with the released clrsig, and a manual run passed with clrsig built from `main` (`1362f72`).
- **Tag `v0.12.0` on `3c3ba8f`** (CI green on that exact commit, all eight jobs). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published; the four CLI binaries match their `.sha256` files and the hashes in the Homebrew and Scoop manifests. The downloaded Windows CLI reports `v0.12.0`, its `init github-actions` pins `@v0.12.0`, and against the example server it counts an unsent operation as `not sent`, names JUnit cases by the spec path and writes `path` and `specPath` in JSON. The draft notes file was deleted after publishing.
- **Before tagging:** gofmt, vet and tests of all four Go modules, CLI build, `tsc`, Vitest (1,681) and the browser tests (173). The screenshot suite was not run.
- **Not verified:** the Scoop upgrade on the maintainer's machine (the command was not permitted in this session; the manifest and its hash were checked), the Docker image run, the Homebrew install (no Mac), a workflow using the Action by its remote reference `@v0.12.0`, and the desktop app by eye.
- **Backlog:** B-123 added (a detailed, CLI-first user guide; owner request).
- **Open:** batches D and E; the sandbox still pins v0.11.0 and accepts both wordings of the changed line.

### 2026-11-25 — Sandbox repository adopts v0.12.0

- `api-workbench-sandbox` pins v0.12.0 (`780bc2e`); its one changed expectation now accepts only the "not sent" wording, and CS-GAP-012 is in its gaps map. Its CI passed on Linux with the released v0.12.0 in the container (all expectation files and the random specs).
- **The remote Action reference is verified (closes that item of the v0.12.0 entry):** the sandbox's manual Action smoke test ran `uses: fuvito/api-workbench@v0.12.0` (resolved to `3c3ba8f`) on `ubuntu-latest`: the download's checksum was verified, a correct API gave exit 0 and a broken case exit 1. Not covered: the same by remote reference on macOS or Windows, and the `clrsig-action` subdirectory form.
- **Still not verified for v0.12.0:** the Docker image run, the Homebrew install, the Scoop upgrade on the maintainer's machine, and the desktop app by eye.

### 2026-11-25 — `conform --list`, and `init --spec` lists what the spec needs (batch D, B-114 and B-115)

- **`conform --list`:** every operation with the values its generated request takes, which are missing, and READY / MISS / SKIP; text or JSON; sends nothing to the API; exit 0 once the spec is read, 2 for a usage error or a filter that matches nothing. Flags that only matter for a run are refused when typed and ignored when they come from `clrsig.yaml` (a setup scenario is not run and a note says so). Catalogued as a deferred builder input.
- **Core:** `conformance.ListNeeds` shares operation selection and substitution with `Runner.Run` (moved into `operationFor`, `Options.selects`, `prepare`); `TestListNeeds_AgreesWithARun` compares them. `application.NoMatchMessage` is exported so both say the same about an unmatched filter. Names only are printed, never values.
- **`init --spec` (local file):** both new environment files list the needed names as commented-out variables with the operations that use them; credentials (used for authentication, or named like one) are marked secret and in `ci.yaml` suggest `${NAME}`. Existing files are not changed; a URL spec is not fetched. Names come from the spec, so names that would not fit on one line are left out and line breaks are removed from comments (`TestNeededValuesFromAHostileSpecCannotAddLiveLines`).
- **Found:** an empty value is sent as empty (CS-GAP-013, pinned by a test; decision B-124). This is why the names are comments. No run behaviour changed.
- **Not done:** no listing in the desktop app. Not released.

### 2026-11-25 — An empty path value or credential counts as missing in `conform` (B-124)

- **Why:** `value: ""` filled `{{id}}` with nothing and sent `GET /users/`; a declared `400` then showed **PASS** (measured on the example server). A secret that is not configured often reaches CI as a set but empty variable.
- **Rule:** in the requests built from the spec, empty is missing in the URL path, a bearer token, an API key (header, query or cookie) and a basic user name. The operation is not sent and says which value is empty; its negative probes are skipped. Still sent empty: query, header, cookie and body values, and a basic password (a key as user name with no password is a real pattern). `run` is unchanged: a scenario may send an empty value on purpose. `conform --list` and the Check Conformance page follow from the shared code.
- **Behaviour change:** a `conform` run that passed with such an empty value now fails with "not sent"; probes that "passed" because of it are now skipped. This also applies to a name added empty by the page's "Add these to Variable overrides" button. Needs a line in the next release notes.
- **Guards:** `conformance/empty_values_test.go` (all credential forms, the basic password, an empty process variable, probes); each failed before the change. CS-RUN-001 and CS-GAP-013 updated.
- **Checked:** the example server's CI steps and all sandbox suites and random specs pass with this build.

### 2026-11-25 — v0.13.0 released

- **Contains** batch D (`conform --list`; `init --spec` lists the needed values) and B-124 (an empty path value or credential is not sent). The release notes lead with the behaviour change.
- **Before tagging:** the sandbox CI passed with clrsig built from `main` at `339456b` (the feature commit plus the demo GIF) in its container. gofmt, vet and tests of all four Go modules, CLI build, `tsc`, Vitest (1,681) and the browser tests (173) passed locally. The screenshot suite was not run.
- **Tag `v0.13.0` on `abfeed7`** (CI green on that exact commit, all eight jobs). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published; the four CLI binaries match their `.sha256` files and the hashes in the Homebrew and Scoop manifests. The downloaded Windows CLI reports `v0.13.0`; against the example server it does not send an empty `id` and names it, `--list` works, `init --spec` lists six values as comments, and `init github-actions` pins `@v0.13.0`. The draft notes file was deleted after publishing.
- **Not verified:** the Docker image run, the Homebrew install (no Mac), the Scoop upgrade on the maintainer's machine, a workflow using the Action by its remote reference `@v0.13.0`, and the desktop app by eye.
- **Open:** the sandbox still pins v0.12.0; B-123 (detailed user guide, proposal first); batch E.

### 2026-11-25 — Sandbox adopts v0.13.0; the `--paths` bug recorded (B-125, CS-GAP-014)

- `api-workbench-sandbox` pins v0.13.0 (`087c064`) and adds eight runs for `conform --list`, `init --spec` and the empty-value rule. Its CI passed in the container with the released v0.13.0, and its Action smoke test ran `uses: fuvito/api-workbench@v0.13.0` (resolved to `abfeed7`) on `ubuntu-latest`: checksum verified, exit 0 for a correct API and 1 for a broken case. **This closes the "remote reference" item of the v0.13.0 entry** (Linux only).
- **Found there, not fixed:** `--paths` filters operations on the generated path and probes on the spec path, so a prefix with a parameter silently selects one side; with the `{{id}}` spelling the probe summary says `PASSED  0 probes`. v0.12.0 behaves the same. Catalog CS-GAP-014, pinned by `TestPathsFilter_WithAParameterSelectsOnlyOneSide_KnownGap`; backlog B-125; sandbox F-036.
- **Observed, as designed:** with an empty basic password the sandbox's refused login (a declared 401) shows PASS (CS-GAP-013, now pinned there).
- **Still not verified for v0.13.0:** the Docker image run, the Homebrew install, the Scoop upgrade on the maintainer's machine, and the desktop app by eye.

### 2026-11-25 — `--paths` and per-path limits take either spelling of a parameter (B-125)

- **Bug:** operations were filtered on the generated path (`/items/{{id}}`) and negative probes on the spec path (`/items/{id}`), although the flag is described as taking the spec's spelling. One side silently selected nothing; with the generated spelling the probe summary said `PASSED  0 probes`. `--max-response-time-for` matched only the generated spelling, so a limit written as the spec writes it did nothing, without a word. In v0.12.0 too.
- **Fix:** one rule, `hasPathPrefix`, for operations, probes, `--list` and the limits: a prefix matches if it starts the spec path or the generated path, or its `{name}` form starts the spec path. Among limits that match, the one naming more of the path wins (braces do not count); of two spellings of the same path, the `{{name}}` one, which was the only one that used to apply.
- **Behaviour change (release note):** a selection can only grow. With a parameter in the prefix, a command may now run operations or probes it skipped before, and a time limit written in the spec's spelling starts to apply, so a run can turn red.
- **Guards:** `conformance/paths_filter_test.go`, which failed before the change. The pinned-bug test and its catalog gap row were removed; CS-PROBE-005 and CS-RESP-014 describe the behaviour.
- **Not done:** released in 0.13.1 (next entry); the sandbox's F-036 stays open until the release is verified there.

### 2026-11-25 — v0.13.1 released

- **Contains** the B-125 fix only. The release notes lead with the case where a passing run can now fail.
- **Before tagging:** CI passed on the fix commit `678389f` (eight jobs), and the sandbox CI passed with clrsig built from `main` at `35cf88e` in its container. gofmt, vet and tests of all four Go modules, CLI build, `tsc`, Vitest (1,681) and the browser tests (173) passed locally. The screenshot suite was not run.
- **Tag `v0.13.1` on `3711bc6`** (CI green on that exact commit, all eight jobs). Release workflow green (all ten jobs); GitHub Release (13 files) with the notes published; the four CLI binaries match their `.sha256` files and the hashes in the Homebrew and Scoop manifests. With the downloaded Windows CLI: on the sandbox spec, `/products/{productId}` and `/products/{{productId}}` each select 6 operations and 6 probes; on the example server a limit `/users/{id}=1` fails the slow response (v0.13.0 passed it silently); `init github-actions` pins `@v0.13.1`. The draft notes file was deleted after publishing.
- **Seen, not changed:** a probe run with no probes says `PASSED  0 probes` (B-126).
- **Not verified:** the Docker image run, the Homebrew install (no Mac), the Scoop upgrade on the maintainer's machine, a workflow using the Action by its remote reference `@v0.13.1`, and the desktop app by eye.
- **Open:** the sandbox pins v0.13.0 with F-036 open; B-123; batch E.

### 2026-11-25 — Post-release smoke checks and a bindings check (batch E, B-117 and B-103); the Homebrew instructions (B-127)

- **Smoke (`.github/workflows/smoke.yml`):** the Docker image (anonymous pull, version, `validate --spec` on a mounted folder), the Action from the tag on Linux, macOS and Windows (`uses: ./` with the tag checked out, because `uses:` takes no variable), and Homebrew on macOS. `release.yml` calls it after `publish` and `update-tap`; `release: published` would not have fired for a release made with the default token. It can only warn. Manual run for the newest release.
- **Homebrew bug:** `brew tap fuvito/api-workbench` without an address clones a repository that does not exist, so the documented install could not work. README, README-DEVELOPER and the two process documents now give the address; `TestBrewTapGivesTheRepositoryAddress` keeps it.
- **Bindings:** CI runs `wails generate module`, fails if the committed bindings differ, and runs `scripts/check_bindings.py` (with its unit tests), which compares field names between the generated Go classes and the hand-written types the app casts results to: 71 of 80 compared, 9 inline and listed (B-128), one allowance for the optional request fields a cached response does not carry. It fails on a new uncompared type, a stale exception, or when it reads nothing.
- **Checked locally:** with a field and a method planted in Go and the bindings regenerated by Wails 2.17.1 on Windows, the type check named the field and the file comparison showed the method; both passed after reverting. The committed bindings are current. Guards in `doccheck/release_test.go` (wiring, script syntax, pinned Wails version, CI steps).
- **Not verified:** neither new workflow has run on a GitHub runner; whether `wails generate module` works on the Linux runner, and whether the corrected Homebrew commands install, are unknown until then.

- **First CI run (`1d8d763`) failed, fixed:** `wails generate module` works on the Linux runner, but writes the 31 binding files as executable (mode 100755), which `git diff` reports. The log held only mode changes, no content change and no new file. The comparison now runs with `core.fileMode=false`; content and untracked files are still checked. Windows ignores modes, which is why the local runs passed.

### 2026-11-25 — First smoke run: Docker and the Action pass, Homebrew needs the full formula name

- **Run 45706460240, by hand against v0.13.1:** the Docker image (anonymous pull, version, `validate --spec` on a mounted folder) and the Action from the tag on Linux, macOS and Windows **passed**. Homebrew **failed**: the corrected tap cloned, then `brew install clrsig` was refused, "Refusing to load formula ... from untrusted tap". The earlier tap-address fix was therefore not enough.
- **Fix:** the documents and the smoke job install `fuvito/api-workbench/clrsig`; by Homebrew's documentation the full name trusts that one formula, which is narrower than trusting the tap. `TestBrewTapGivesTheRepositoryAddress` now also rejects the short name. Whether it installs is confirmed only by the next smoke run.
- **Also:** the detailed user guide proposal (B-123) was accepted.

### 2026-11-25 — All post-release smoke checks pass for v0.13.1

- **Run 45708219243** (by hand, after `68ce24b`): Docker image, the Action from the tag on Linux, macOS and Windows, and Homebrew on macOS **all passed**. Homebrew reported "Trusted formula fuvito/api-workbench/clrsig" and installed v0.13.1.
- **This closes** the "Docker image run" and "Homebrew install" items that the release entries listed as not verified, for v0.13.1.
- **Still not verified:** the call of the smoke workflow from `release.yml` (at the next release), the remote reference `@v0.13.1` (the sandbox pins v0.13.0), the Scoop upgrade on the maintainer's machine, and the desktop app by eye.

### 2026-11-25 — Security: reports no longer quote response bodies (B-129)

- **Found** while writing the detailed guide, then measured with a test that plants a token, a password and a person's e-mail address in failing responses and searches every output. Up to 0.13.1 they reached: `conform` text, JSON, JUnit, HTML, Markdown, GitHub annotations (OpenAPI 3.1), the Check Conformance page's findings and **baseline files**; every `run` report. Causes: (1) the validation library appends the whole schema and value to its messages (for a missing field the value is the whole body), and with 3.1 also puts the value inside its sentence; (2) a scenario `schema` assertion kept the whole body as its "actual" value, also when it **passed**; (3) `jsonpath` and `header` assertions kept what they found, passing ones included; (4) the 200-character excerpt of an error body was raw.
- **Fix:** every violation leaves `openapi` through `safeViolations`: the dumps are removed, the single failing value is put back only as the rules of the new package `redact` allow, and sensitive values of that response (by field or header name, or token-like) are removed wherever the sentence holds them. Error-body excerpts use `redact.Excerpt`. A `schema` assertion keeps no actual value; `jsonpath` and `header` keep `***` for credential names, `{…}`/`[…]` for objects and lists, and mask token-like text. Assertions are still evaluated against the real values.
- **Baselines:** version 1 files (0.8.9 and earlier) identify a violation by the message, dump included, and unrecognised violations in version 2 files use the message too. Both are now compared without the dump, so recorded violations stay known (the 0.8.9 golden test passes). A baseline recorded up to 0.13.1 can itself hold response values, in the `rule` of an unrecognised violation or a version 1 `detail`: re-record such files, and check what was committed.
- **Behaviour change:** messages are shorter (no schema or body under a violation). In JSON reports a scenario `schema` assertion has an empty `actual`; `actual` is `***`, `{…}` or `[…]` in the cases above. Anything that parsed those must change.
- **Limits (CS-GAP-017):** rules of thumb. A secret in a field with an ordinary name, too plain to look like a token, is quoted when it is the value at fault. Not changed: the desktop response viewer, `clrsig request`, `run --show-extracted`.
- **Not done:** not released. Reports and CI logs already produced by earlier releases still hold what they quoted.

### 2026-11-25 — Released 0.13.2 (the B-129 security fix)

- Tagged `b88e588` after CI passed on it; the sandbox expectations had passed in Docker with `clrsig` built from `main` with the fix. All release jobs and all five post-release smoke jobs passed (their first run as part of `release.yml`).
- Release notes published with the security issue first: what could leak and where, the affected versions (0.11.1, 0.12.0 and 0.13.1 tested; earlier ones share the code), what to do with reports, logs, artifacts and baselines already written, and the changes in JSON reports.
- Checked afterwards: the four checksum files match their binaries; the Homebrew formula and Scoop manifest carry the published hashes; the downloaded Windows binary shows the issued token in none of the six `conform` formats and not in a new baseline file (0.13.1 showed it in five formats).
- **Not done:** older releases are not marked as affected on GitHub. The sandbox still pins 0.13.0.

### 2026-11-25 — Passwords written inside longer text are masked (B-130)

- **Found** by planting a short password, in six ways of writing it, in every source of report text. B-129's rules (field names and token shapes) do not see it. It reached `conform` and `run` reports, GitHub annotations, the Check Conformance page, desktop results and history, and, in OpenAPI 3.1 baseline files, the stored sentence of an unrecognised violation. In error excerpts the e-mail rule masked `password@host` for a dotted host (hiding the host) and missed it for a one-word host.
- **Change:** `redact.Credentials` replaces only the password of `scheme://user:password@host` and the value after `password=`, `pwd=` and a short list of similar names. It runs where text leaves: validator messages, every report line, assertion messages and labels, error-body excerpts, baseline files, and the desktop's errors, variables, shown requests and probe errors. It is kept apart from token detection, so an address is not hidden as a whole. Assertions and extractions use the real values; `--show-extracted` still shows them.
- **Baselines:** stored text is compared with both sides masked. Files written by 0.13.2 that contain a password still match and are not printed back; files from 0.13.1 and 0.13.0 matched as before, except the case below. Old files are not rewritten: re-record any that hold a password, and Git history keeps the old one.
- **Not masked (CS-GAP-017):** among others, addresses without a scheme, `password: x` or JSON inside a text, other names, command-line options, percent-encoded text, the part of an unquoted value after a space. Unchanged on purpose: the response viewer, `clrsig request`, desktop extracted values, and the desktop request history (it must be able to send a request again; a password in a stored URL or body stays there).
- **Found on the way, not fixed (B-131, CS-GAP-018):** since 0.13.2 (B-129) only the first problem of a multi-problem OpenAPI 3.1 message identifies a violation. A second, new problem is usually hidden by the baseline (the released 0.13.2 passed 51 of 60 runs where 0.13.1 failed all 60), and an unchanged response sometimes shows as new. The 0.13.2 notes say no verdict changes; that is wrong. Files from 0.13.0 for such a response report one new and one fixed.
- **Not done:** not released.

### 2026-11-25 — Fixed: a baseline could hide a new violation (B-131, a regression of 0.13.2)

- **Cause:** with OpenAPI 3.1 the validation library collects errors while walking Go maps and reports them as one message, in an order that changes between runs. B-129 compared such a message only up to its first quoted value. Measured with the released binaries: with one recorded problem and a second one added, 0.13.2 passed 51 of 60 runs (0.13.1 failed all 60); with nothing changed, it reported a new violation in 4 of 40. 0.13.0 and 0.13.1 never matched an answer whose dump held a changing value. B-129's checks compared baselines only with unchanged answers; the 0.13.2 notes' statement that no verdict changes was wrong.
- **Fix:** `openapi/problems.go` makes every independent problem a violation of its own, sorted; the causes of `anyOf`/`oneOf` stay one, sorted; the list in "additional properties … not allowed" is sorted. Baselines match problem by problem (a grouped one is known only when all it says was recorded), and ignore the library's `error at "…"` prefix, which repeats path segments differently depending on neighbouring errors.
- **Compatibility:** files written by 0.13.0 and 0.13.1 keep matching every problem they recorded. A file written by 0.13.2 recorded only the start of a multi-problem message: the rest shows as new until it is recorded again (deliberately: it cannot be told from a new problem). New files may not match in 0.13.2 or earlier. No format or schema version change.
- **Behaviour change:** an OpenAPI 3.1 response with several problems now shows one line (and one finding, annotation, report entry) for each, no longer one long "validation failed due to: … | …" line. A single problem loses that prefix too. Which operations pass or fail without a baseline does not change.
- **Guarded by** `conformance/problems_test.go` (repeated runs; each test fails with the old code) and `testdata/baseline-31-by-0.13.*.yaml`, written by the released binaries.
- **Not done:** a failing value inside a 3.1 sentence is still part of the identity (CS-GAP-019). The repeated path segments are still shown in the message (`/user/user/age`; the path after "at" is right). The published 0.13.2 notes are unchanged. Not committed, pushed or released.

### 2026-11-25 — Released 0.13.3 (B-130 passwords, B-131 baselines)

- Tagged `2cd4594` after CI passed on it; the sandbox expectations had passed in Docker with `clrsig` built from `main` with both fixes. All release jobs and all five post-release smoke jobs passed.
- Release notes published first thing, while the smoke jobs were still running. They begin by correcting the 0.13.2 notes, say how to review baselines recorded with 0.13.2 before recording again, and list what password masking does not find.
- Checked afterwards: the four checksum files match their binaries; the Homebrew formula and Scoop manifest carry the published hashes. With the downloaded Windows binary, 60 runs each: a second new problem failed the build every time (also against a baseline written by the released 0.13.2) and an unchanged answer passed every time; no demo password appeared in any `conform` format or in a new baseline file, and in `run` only the fragment the scenario itself expects.
- **Not done:** the published 0.13.2 notes still hold the wrong statement about baselines, and older releases are not marked as affected. The sandbox still pins 0.13.2.

### 2026-11-25 — Four small bugs (B-126, B-132, B-133, B-134)

- **B-126:** a negative-probe run that sent nothing said `PASSED  0 probes`. It now says `NOTHING CHECKED` and why (none applies, or all were skipped). Exit codes are unchanged.
- **B-132:** OpenAPI 3.1 messages no longer begin with the library's path, which repeated segments (`/user/user/age`); a message now reads `at '/user/age': …`. A lone problem no longer starts `validation failed due to:`. **The 0.13.3 changelog and release notes said that was already so; it was not.** Baselines written by 0.13.3 and earlier still match (that text was never part of the identity).
- **B-133:** `expected` is empty, not `<nil>`, for an assertion without an expected value.
- **B-134:** the format guide now describes both forms of a `schema` assertion. Writing it showed that a YAML schema written in place never worked with nested keys: all indentation was removed. Only the shared indentation is now replaced. **Behaviour change:** such an assertion used to fail with "invalid schema"; it is now evaluated.
- **Found, not fixed (B-135, the cookie gap, closed as CS-RUN-056):** a `schema` assertion passes any status it has no schema for, without reading the body; without a `specFile` the run passes. Fixing it can turn green runs red, so it waits for a decision. The format guide warns about it.
- **Not done:** not released.

### 2026-11-25 — Detailed CLI guide, phase 2 (B-123)

- The first-check walkthrough and the pages of `init` (with `init github-actions`), `config show`, `run`, `validate`, `request` and `generate`. Their examples run in the tests; 14 commands are still pending. The `conform` page says what an empty probe run and a 3.1 body now report.
- **Found while writing, recorded, not fixed:** `generate` overwrites edited files without asking (B-136); `validate` accepts an unknown HTTP method (B-137, CS-GAP-021); `request` sends undefined `{{names}}` as text (B-138, CS-GAP-022); `validate` exits 1 where its help says 2 (B-139). The `run` page warns about B-135.
- **Not done:** Phase 3 (the other commands, goal pages, exit codes, troubleshooting) and the one link from the existing user guide are not started.

### 2026-11-25 — A schema check that checks nothing fails; generate keeps your files (B-135, B-136)

- **B-135:** a scenario `schema` assertion passed without reading the body for a status it did not know (an undeclared one with an `operationId`, anything but 200 for a schema written in place), also for a `2XX`/`4XX` range (never looked up), a response with no schema, one with no JSON type, and XML. Without a `specFile` a run that got a 500 could be `PASSED`. Part of this was already documented as not caught (CS-RESP-001 and CS-RESP-012, column B); the first report called it new. Now it passes only when the body was compared: ranges and a declared JSON schema are used, a schema written in place checks any status, and otherwise it fails with the reason (CS-RUN-013). **Behaviour change: green runs can turn red,** among them assertions on a 204, on XML or CSV, or on a response the spec gives no schema.
- **B-136:** `generate` replaced files without asking. It now writes nothing and exits 2 when a file with other content is in the way, unless `--force` (new flag). Identical files (line endings aside) are left alone; two operations with one file name are both kept; writes are atomic; `--dry-run` marks the files in the way, and JSON output has a new `state` per file. The desktop import already never overwrote. **Behaviour change** for a script that generates over old output.
- **Guarded by** `assertions/schema_checked_test.go` and `apps/cli/generate_overwrite_test.go`; guide pages `run`, `generate`, the format guide and the user guide updated.
- **Not done:** not released.

### 2026-11-25 — Released 0.13.4 (B-126, B-132 to B-136; guide phase 2)

- Tagged `bbeb899` after CI passed on it. Before that, the sandbox passed in Docker against `main` with both fixes (`5d39b28`); one of its expected results differs by version and is written down for both sides.
- All release jobs and all five post-release smoke jobs passed. The notes begin with the `schema` assertion and warn that runs that passed may now fail; they correct the 0.13.3 claim about the `validation failed due to:` prefix.
- Checked afterwards: the four checksum files match; Homebrew and Scoop carry the published hashes. With the downloaded Windows binary: a 500 without a required field and no `specFile` fails (0.13.3: `PASSED`), none of the tested unknown statuses passes a `schema` assertion, and `generate` leaves an edited file alone without `--force`.
- **Not done:** the sandbox still pins 0.13.3. The website still offers 0.13.2.

### 2026-11-25 — Detailed CLI guide: every command has a page (B-123)

- Pages for `diff`, `impact`, `import`, `bundle` (four), `coverage` (three), `mcp` and `telemetry` (three). `guidePending` is empty: a new command needs a page at once.
- **Found while writing, recorded, not fixed:** the MCP `conform` tool sends writes and ignores a read-only project (B-140, CS-GAP-023, **safety**); a coverage gate with no data passes (B-141, CS-GAP-024); `bundle run` sends the `CHANGE_ME` placeholder (B-142, CS-GAP-025); `import` drops scripts silently (B-143); `coverage reset` claims success for nothing (B-144); the telemetry notice leaves out the installation identifier and more (B-145).
- **Not done:** task-based pages, the exit-code table, troubleshooting, the link from the existing user guide.

### 2026-11-25 — Safety: the MCP conform tool is read-only (B-140)

- **Problem (released up to 0.13.4):** the `conform` tool of `clrsig mcp` sent every operation, `DELETE` included, had no way to be limited, and ignored `conform.readOnly: true`. Confirmed with the released binary.
- **Change:** it sends only `GET` and `HEAD` unless the server was started with the new `--allow-writes` flag **and** the call sets the new `allowWrites` argument, and no project file (the one of the server's folder or `--config`, or the one beside the spec) says `readOnly: true`; a project file that cannot be read refuses writes too. A refused call is an error and sends nothing. A read-only reply says `READ-ONLY`. One argument alone was not enough: the agent writes the call, only the person writes the server's configuration.
- **Behaviour change:** an agent set-up that relied on writes now needs the flag and the argument. Non-GET operations show as SKIP.
- **Not covered:** `run_scenario` still sends whatever a scenario says (the tool description and the guide say so). No limit by server address.
- **Not done:** not released.

### 2026-11-25 — Released 0.13.5 (B-140; guide pages for every command)

- Tagged `b862977` after all CI jobs passed on it; the sandbox had passed in Docker against `main` at `f19a3dc`. Between 0.13.4 and this release the only product code change is `apps/cli/mcp.go`.
- On the way: CI first failed because `.gitignore`'s `coverage.*` had kept `docs/guides/cli/coverage.md` out of the commit; local tests passed because the file was on disk. Now excepted, and the release preparation also ran the Go tests on a clean copy of the staged tree. A following push was rejected (the demo GIF job had pushed first) and rebased.
- All release jobs and all five post-release smoke jobs passed. The notes begin with the `mcp` problem, the new permissions, and that `run_scenario` is not limited.
- Checked afterwards: the four checksum files match; Homebrew and Scoop carry the published hashes. With the downloaded Windows binary: read-only by default and with the flag alone; refused without the flag and with a read-only project; every operation sent only with both and no such project.
- **Not done:** the sandbox still pins 0.13.4. B-141 to B-145 and B-137 to B-139 are open. The Learn examples stay labelled 0.13.4, the version they were checked with.

### 2026-11-25 — The bugs found writing the guide (B-137 to B-139, B-141 to B-147)

- **Behaviour changes, each able to turn something that passed into a failure:** `coverage quality --fail-on-gaps` fails when nothing was recorded; `coverage` commands exit 2 for a workspace folder that does not exist (a job that read an empty one before its first run must create it); `request` and `bundle run` no longer send a value nothing defines or the export's `CHANGE_ME`; `validate` reports an unknown method and exits 2 for a file it cannot read.
- **One becomes lenient, as documented:** `coverage quality` in `csv`, `markdown` or `html` no longer exits 1 on gaps without `--fail-on-gaps`. A job that relied on that must add the flag.
- Also: `--output` works for `text` and `json`; `coverage list -f json` prints `[]` when empty; `coverage reset` says when it did nothing; `clrsig import` warns about Postman scripts; the telemetry notice names every field sent.
- **Guards:** `apps/cli/guide_fixes_test.go` (replaces the tests that pinned the gaps), `packages/core/importer/postman_scripts_test.go`, `packages/core/telemetry/disclosure_test.go`. CS-GAP-021, 022, 024, 025 became CS-RUN-015 to 018.
- **Not done:** the desktop app shows no import warnings (B-148, CS-GAP-026); an imported bundle's `CHANGE_ME` is still sent by `run`, `conform` and the app (B-149); the website's wording on telemetry was not checked. B-080 and B-010 are untouched.

### 2026-11-25 — Detailed CLI guide, phase 3 (B-123)

- Seven task pages, a reference page (exit codes, report formats, shared options) and troubleshooting by message, in `docs/guides/cli/`; one link from section 10 of the user guide, as agreed.
- **Guards:** their marked examples run in `TestDetailedGuideExamples`; the documentation tests check links. The tables and the troubleshooting rows are prose that no test holds to the code, apart from the examples on those pages.
- Found while writing: scenario and request files with an unsupported `schemaVersion` are accepted and sent (B-150, CS-GAP-027); recorded, not fixed.

### 2026-11-25 — B-150, B-148, B-149, B-080, B-010

- **B-150:** request, scenario and environment files with a `schemaVersion` other than `1` are refused. A missing one is still read, so that existing files keep working. Format spec updated.
- **B-149:** a secret still holding `CHANGE_ME` has no value, decided in the core (resolver, resolved environment, masking, `validate --strict`, Workspace page). The bundle-only rule added earlier that day is gone. The request editor and Run folder refuse a request that uses one.
- **B-148:** the app lists import warnings and unwritten requests in a dialog.
- **B-080 (decision D6):** `coverage.Identify` names a spec by its file when it exists and by its text otherwise; the file name of an entry is a readable part and a hash. **Migration:** on first read an old entry is renamed when its spec is certain (a web address, or a path that means exactly one file); otherwise it is kept and still readable. An existing new entry is never replaced. **Changes you can see:** coverage names a spec file by its path from the workspace root, not as a scenario wrote it. **Risk:** a release up to 0.13.5 on the same workspace does not find renamed entries and starts new ones, so pin one version per cached workspace.
- **B-010:** cards say whether the spec is a web address or a file, and a conformance run says when a web-address card of the same name is separate. They are not merged.
- **Behaviour that can turn a pass into a failure:** files with another `schemaVersion`; environments still holding `CHANGE_ME`.
- **Found:** the request editor sends other undefined values as text (B-151, CS-GAP-028).
- The new dialog and card line have component tests; the owner looked at the screens and accepted them (2026-11-25).

### 2026-11-25 — B-151: the app does not send a value nothing defines

- The request editor and Run folder use `variables.NotSendable`, as `clrsig request` now does. **Behaviour change:** a request that must carry `{{…}}` as text can no longer be sent from the app. A dynamic value that cannot be made also stops the request.
- A request that was not sent is not added to history.
- **Guards:** `apps/desktop/wails/undefined_value_test.go` replaces the test that pinned the gap (CS-RUN-023).

### 2026-11-25 — Released 0.14.0

- Tagged `def4dfb` after all CI jobs passed on it. The sandbox had passed in GitHub Actions against `a0577bb`; no Go file changed after it.
- All release jobs and all five post-release smoke jobs passed. The notes begin with what now stops and with the coverage migration. The four checksum files match; Homebrew and Scoop carry the published hashes.
- With the downloaded Windows binary, 11 behaviour checks matched the notes. **The coverage migration check failed (B-152):** the test happened to have a spec beside the workspace at the path a scenario writes, and the old entry was renamed to that file. With that file removed, the same checks all passed, the migration of data recorded by 0.13.5 included. The migration tests and the earlier trial had no such file.
- **Not done:** the sandbox still pins 0.13.5; the website still offers 0.13.5.

### 2026-11-25 — B-152: old coverage is not matched to a file beside the workspace

- Cause: `coverage.locate` tried the workspace folder first for any relative path, so a scenario's `../specs/api.yaml` was read from the workspace root, which leaves the workspace. The same lookup served the app when it asked by a scenario's spelling.
- Fix: the workspace folder is tried only for paths that stay inside it; the text of an old entry is resolved from the folders of the scenarios that write it first; an old entry the workspace can place is not handed to a request for another spec.
- **Guards:** `packages/core/coverage/beside_test.go`; all four failed before the fix.
- **Not done:** no repair of an entry 0.14.0 already renamed, because nothing in it says which spec it was recorded for.

### 2026-11-26 — Released 0.14.1 (B-152)

- Tagged `06efd2f` after all CI jobs passed on it. The sandbox had passed in GitHub Actions against `b731c4b`, which holds the fix; no Go file changed after it. Since 0.14.0 the only product code change is `packages/core/coverage/identity.go`.
- With the owner's approval, a warning about B-152 was put at the top of the 0.14.0 release page; the rest of that page is unchanged.
- All release jobs and all five post-release smoke jobs passed; the four checksum files match; Homebrew and Scoop carry the published hashes. With the downloaded Windows binary all 12 checks passed, the migration of data recorded by 0.13.5 included, **with** the spec beside the workspace that broke 0.14.0. On a copy of data 0.14.0 had moved, the reset the notes describe removed only the misplaced entry.
- **For next time:** a migration test needs files in the places the old data could be wrongly matched to, not only where it should be.
- **Not done:** the sandbox still pins 0.13.5; the website still offers 0.13.5.

### 2026-11-26 — B-121, B-118, B-119

- **B-121:** request, scenario and environment files refuse unknown keys, with a suggestion (`serialization/keys.go`; the known keys are the yaml tags, so a new field needs no list). `x-` keys and the step and request keys of releases up to 0.3 are ignored. A folder run keeps a titled file whose `steps` is misspelled. Errors cut a "key" at `:`, `=` or a space, so a value is not repeated. Three of our own tests had used `name` for `title`, and one sandbox scenario had `extract` for `extractions`, so its extraction never ran.
- **B-118:** a probe refused with a status that does not fit its fault warns (CS-PROBE-007); a `429` is not checked (CS-PROBE-008) and cannot mark a baseline entry fixed. `--fail-on warning` fails on both, and records them under those IDs. The JSON report adds `notChecked`, `checkId` and `warning` to a probe; the app shows both outcomes.
- **B-119:** `uri` (a scheme is required; non-ASCII letters pass) and `hostname` (RFC 1123, no underscore) are checked, in responses, generated requests and spec examples.
- **Can turn a passing run into a failing one:** an unknown key anywhere in these files; a `uri` or `hostname` value that does not fit (a relative link declared `uri` is the likely case); with `--fail-on warning`, doubtful probes. **Forward compatibility:** a file with a key added by a later release is refused by this one, as bundles and `clrsig.yaml` already do.
- **Not done:** the app does not keep `x-` keys on save (B-153). The new formats were tried only on the specs of this repository and the sandbox.

### 2026-11-26 — B-082: response-time limits for a tag or one operation

- `--max-response-time-for` (and `conform.maxResponseTimeFor`, the app and the MCP tool, which share the parser) also takes `tag:name=ms` and `"METHOD /path=ms"`. Precedence: operation, then the longest path prefix, then the strictest matching tag, then the general limit; 0 turns a limit off and is the least strict among tags. Existing `/prefix=ms` rules behave as before.
- A release up to 0.14.1 refuses a project file with one of the new rules.
- **Guards:** `packages/core/conformance/time_limit_rules_test.go`. **Not done:** nothing warns about a rule that matches no operation (as before for prefixes).

### 2026-11-26 — B-098: pull request annotations for diff and bundle run

- `--format github` on both. `diff` annotates the operation in the new spec (the file alone for a removed one); `bundle run` the line of each failed step in the bundle. Changes are errors at or above `--fail-on`. Screen only, as before. The Action has no `bundle` command, so only `diff` is reachable through it.
- **Guards:** `apps/cli/github_diff_bundle_test.go`. **Not verified:** how GitHub shows them in a real pull request.

### 2026-11-26 — B-014: bundle coverage and the import dialog's command

- `clrsig bundle run --workspace` records coverage per scenario, with the same rules as `run`; a scenario with no readable spec is warned about and left out.
- The bundle import dialog copies the matching `clrsig bundle import` command, quoted by the Command Builder's rules (PowerShell on Windows, bash elsewhere).
- **Guards:** `bundle_workspace_test.go`, `bundle_command_test.go`, the dialog's tests. **Not verified:** the button in the running app.

### 2026-11-26 — B-154: project files in the demo workspaces

- The Demo Server's and the Conformance Server's temporary workspaces hold a `clrsig.yaml`: spec, environment, base URL with the server's port, `readOnly: true`, and the scenarios `run` takes (the Demo's full-coverage folder).
- **Effect:** through `clrsig mcp` run in such a folder, writes are refused, as for any read-only project.
- **Guards:** `demo_project_file_test.go`.

### 2026-11-26 — B-101: the release notes are a file

- `help/changelog.md` is the one copy; the About dialog reads it at build time and the app's version is its first heading. The 35 releases and 160 lines were moved by evaluating the old list, and the parsed file was compared with it once: equal.
- **Release steps change:** add the entry to `help/changelog.md`, not `AboutDialog.tsx`.
- **Guards:** `changelog.test.ts`, `TestVersionsAgree`, `TestDocumentedActionRefsNameThisVersion`.

### 2026-11-26 — B-128: every Go type the app receives is compared

- The nine inline TypeScript object types have names in bridge.ts; check_bindings.py compares 81 of 81 and lists none as unchecked. Names only, as before.

### 2026-11-26 — B-153 and B-155: a save keeps what the file holds

- **`x-` keys** are carried as `domain.Extensions` (text, one JSON line per key) on the item they belong to, through the model, the Wails types and the editors, and written back by `serialization.Write{Request,Scenario,Environment}`. Without them the written file is what it was. Design: `enhancements/2026-11-26-keep-extension-keys.md`.
- **Found while designing it (B-155):** the visual scenario editor's save also dropped assertion `name`, a step request's `title` and `timeout` (so a saved scenario could run differently), and wrote a list or object under `expected` as text.
- The environment editor's YAML-to-form switch now uses the Go parser (new binding `ParseEnvironmentYAML`) instead of a line parser of its own.
- **Guards:** `serialization/extensions_test.go`; `apps/desktop/testdata/scenario-roundtrip/` with `scenario_roundtrip_test.go` and `scenario-roundtrip.test.ts`, which tie the Go load to the TypeScript save (add new step fields to `original.yaml`).
- **Not done:** comments, key order and anchors are still lost on a rebuilt save; bundles carry no `x-` keys. Not tried by hand in the running app.

### 2026-11-26 — B-097: a searchable "What We Check" table

- The Help tab opens on a table of every catalog row, with search, a section filter and rows that open; the document is one click away. `checks.ParseCatalog` reads the rows from `what-we-check.md` and takes severity from the check data; `HelpService.GetCheckTable` (new binding) gives them to the front end.
- **Fixed on the way:** CS-PROBE-006 to 008 had seven columns in a five-column table, so the page did not show their last two cells. The table now has seven.
- **Guards:** `checks/catalog_test.go` (every row, and every row's column count), `CheckTable.test.tsx`, `conformance.spec.ts`.
- **Not done:** not looked at in the running app. The catalog's introduction no longer calls the IDs provisional.

### 2026-11-26 — B-102 and five more large files split

Reorganised only; no behaviour change intended. One commit per file.

- **Go:** `scenario_service.go`, `workspace_service.go`, `apps/cli/main.go` and `reporting/report.go` were split by what the code does. Whole declarations moved; a tool compared every declaration before and after.
- **`lib/bridge.ts`** now re-exports `lib/bridge/*.ts` by topic, so imports and test mocks are unchanged. `check_bindings.py` reads the parts as one text.
- **`App.tsx`** (1,624 to about 1,000 lines): menus (`lib/appMenus.ts`), URL paste (`lib/urlPaste.ts`) and hooks for panel sizes, the Conformance Server, batch runs, the file clipboard, adding a response to a scenario, scenario file actions and shortcuts. What is left is the state that ties them together and the page layout.
- **Guards added:** `app-behaviour.spec.ts` (URL and cURL paste, shortcuts, sidebar resize), which no test covered; it passes on the old and the new `App.tsx`.
- **Not done:** `App.tsx`'s layout was not split into components. Nothing was tried by hand in the desktop app.

### 2026-11-26 — Released 0.15.0

- Tagged `b63a84d` after CI passed on it and the sandbox passed in GitHub Actions against that commit.
- The sandbox's one change: `gap-format-uri` is now caught (`format: uri`). Its `main` pins v0.15.0; CI and the Action smoke test passed there.
- All release and post-release smoke jobs passed; 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes; the downloaded Windows binary reports v0.15.0. The release page starts with the upgrade notes.
- Website: committed locally (`14ed5cf`), with all 59 Learn cards giving the same output; not pushed or deployed at the time of writing.
- **Not done:** the sandbox has no expectations yet for unknown keys, doubtful probes or the new response-time rules. The desktop app was not tried by hand.

### 2026-11-29 — B-162: MCP `run_scenario` checks the spec it should

- **False pass up to 0.15.0:** the tool ignored the scenario’s `specFile:`, silently dropped a `specFile` argument it could not load, and did not load `requestRef` requests. It now loads specs and references as `run` does (`readSpec`, `resolveSpecPath`, `requestRefDirs`).
- **Behaviour change:** a spec that cannot be used is a tool error and nothing is sent. Runs that passed over MCP may now fail.
- A test that required the silent fallback was removed.
- **Guards:** `apps/cli/mcp_run_spec_test.go`; three of its four tests fail on the earlier code (the argument-override one already passed).
- **Not done:** `clrsig run` still warns and passes when a spec cannot be loaded (added to B-161). Writes are still not limited (B-167). Not tried with a real MCP host.

### 2026-11-29 — B-157, B-158, B-165: one verdict for a conformance run

- `conformance.ConformResult.Outcome` is the one rule (passed, failed, nothing-checked, nothing-changed). JSON, JUnit, HTML, Markdown, GitHub annotations and the app read it. Exit codes are unchanged.
- **Also fixed by the same rule:** HTML and Markdown could say PASSED when a negative probe got no answer, and said FAILED when a baseline accepted every violation.
- JSON gains `reportVersion`, `clrsigVersion`, `outcome`, `filters`, `counts`. Reports name the filters.
- **Behaviour changes, for the upgrade notes:** `passed` is `false` when nothing was checked; JUnit then has an error case even where the exit code is 0 (read-only on a spec of writes, a spec with no operations), so a pipeline that fails on JUnit errors will fail; the app no longer records such a run in coverage. `passed` stays `true` for nothing-changed.
- **Guards:** `reporting/outcome_matrix_test.go` (every format against every cause; add a new format to `renderAll`), a Check Conformance test. All six sandbox expectation files pass with a build of this code.
- **Not done:** `run` and `bundle run` reports have no header and were not checked for the same fault; desktop exports have no `clrsigVersion` (the Go side does not know it). The app was not tried by hand.

### 2026-11-29 — B-163: a request that was not sent is not a network error

- The executor marks errors found before anything is sent (`executor.NotSentError`; error texts unchanged). The app returns `errorKind` and the response panel says **Not Sent**, **Cancelled** or **Network Error**.
- **Behaviour change:** a request the executor refuses is no longer added to history (undefined values already were not).
- **Guards:** `executor/notsent_test.go`, `wails/error_kind_test.go`, `ResponseViewer.test.tsx`.
- **Not done:** scenario step results and the command line are unchanged. Other failures after sending (for example too many redirects) still say Network Error; plainer explanations are B-164. Not tried by hand in the app.

### 2026-11-29 — B-164: network errors explained in plain language

- `executor.Explain` covers four cases: name not found, connection refused, TLS or certificate, timeout. It reads Go’s error types; text matching only where the systems share no type (refused) or Go gives none.
- Shown in the app’s response panel, `clrsig request` (text, and `explanation` in JSON) and the `run` text report. Raw errors are unchanged.
- **Rule:** the text quotes nothing from the request, and a timeout after connecting never says the server did nothing.
- **Guards:** `executor/explain_test.go` against real failing connections, `reporting/explanation_test.go`, a response panel test.
- **Not done:** scenario results in the app, other `run` formats and `bundle run` formats show the error only; `conform` keeps its own advice, whose timeout text does not warn that the server may have acted. A proxy failure was not tried. Not tried by hand in the app.

### 2026-11-29 — B-169 and B-175: split specs, and the `conform` timeout advice

- **B-169:** the error for a `$ref` outside the document says what is not read and to combine the spec into one file first. Added in the one parser, so every command and the app get it. Reading such specs is B-170.
- **B-175:** the `conform` timeout advice no longer says the server “took longer” and warns that it may have received the request and acted on it.
- **At the next release:** website Learn cards AC-017 and AC-049 quote the old timeout text.
- **Not done:** the Redocly command in the message was not run here.

### 2026-11-29 — B-156: a demo request that times out

- The demo workspace gains **6-misc → Timeout Request** (`/slow?delay=5000`, `timeout: 3s`). The 2 second **Slow Request** already existed. No server or spec change.
- **Effect:** running the whole `6-misc` folder now has one failure, on purpose. The project file’s scenarios are unaffected.
- **Guards:** `wails/demo_timeout_request_test.go`. Not tried by hand in the app.

### 2026-11-29 — Released 0.16.0

- Tagged `0654d7d` after CI passed on it. The sandbox had passed in GitHub Actions against `14e3cee`; the release commit changed no Go code.
- All release and post-release smoke jobs passed; 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes. With the downloaded Windows binary, the nothing-checked reports, the MCP missing-spec error and the refused-connection explanation behaved as the notes say. The release page starts with the upgrade notes.
- The sandbox pins v0.16.0 (`9ce15e5`): all expectation files passed locally with the released binary; its CI and the Action smoke test passed.
- **Found after release:** the Action ignores `spec` with `run`, and `max-response-time-for` does not work (B-176, B-177). Both predate this release; the smoke tests do not cover them.
- **Not done:** the app changes were not confirmed by hand before the release. The sandbox has no expectations yet for what 0.16.0 changed.

### 2026-11-29 — B-176 and B-177: the GitHub Action passes `spec` and `max-response-time-for` to the right command

- `run` now gets `spec` as `--spec`. `max-response-time-for` goes to `conform` and no longer to `run`. Same change in `clrsig-action/action.yml`.
- **Guards:** `TestActionPassesEveryInputToItsCommand` runs the real script with a stand-in `clrsig`: the exact arguments per command, every flag must exist on that command, and every declared input must reach one. It failed on the old script for these two bugs only. CS-RUN-031.
- **Behaviour change, say it in the release notes:** a `run` step that sets `spec` and passed can now fail; `spec` replaces a scenario’s `specFile:`; a `run` step with `max-response-time-for` no longer fails, and the input does nothing there.
- **Not done:** not run as a workflow on GitHub. Users get the fix only with a new release tag; the smoke tests still do not cover these inputs.

### 2026-11-29 — B-178: the address no longer decides the cause of a network error

- `conformance.NetworkErrorKind` removes the method and quoted address before matching, and tests “no such host” first, because that error repeats the host name. `executor.Explain` reads the cause inside `url.Error`.
- **Guards:** `conformance/network_kind_test.go`, `TestExplainIgnoresWordsInTheAddress`.
- **At the release:** the Why line for a dropped connection changes (website card AC-017 and its video script).

### 2026-11-29 — B-179: `run` and `bundle run` refuse a spec they cannot load

- Owner decision. Every spec is read before the first request; any that fails ends the command with exit 2 and nothing sent, as an unreadable scenario does. `specLoader` returns the error instead of warning.
- **Behaviour change:** pipelines with a broken spec path, which passed with a warning, now fail. A test that required the warning was removed.
- **Guards:** `apps/cli/unusable_spec_test.go`.
- **Not done:** the desktop app still runs such a scenario (B-180).

### 2026-11-29 — Released 0.16.1

- Tagged `48291a2` after CI passed on it and the sandbox, built from that commit in GitHub Actions, passed.
- All release and post-release smoke jobs passed; 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes. The downloaded Windows binary reports v0.16.1 and refuses a missing spec with exit 2; `action.yml` at the tag passes both inputs. The release page starts with the upgrade notes.
- The new refusal found a sandbox bundle that named a spec that did not exist, so its responses had never been compared.
- The sandbox pins v0.16.1 (`8fbf6a8`): all expectation files passed with the released binary; its CI and Action smoke test passed.
- **Not done:** no workflow test runs the released Action with `command: run` and a `spec` input; the app changes since 0.15.0 were not confirmed by hand.

### 2026-11-29 — B-180: the app does not run a scenario whose spec cannot be loaded

- Owner decision, matching `run` and MCP. The result carries the reason in `error`; `specError` and the amber warning are removed.
- **Found on the way:** exports use the last remembered result per scenario, so a run that did not happen could be left out or replaced by an earlier pass. A run now forgets the old result first, and a refused run is remembered as failed. This also covers a file that no longer parses.
- Run All rows now show why a scenario could not start.
- **Behaviour change, for the release notes:** a scenario with a broken `specFile` no longer runs in the app.
- **Guards:** `wails/scenario_unusable_spec_test.go`. **Not done:** not tried by hand in the app.

### 2026-11-29 — B-161, B-174, B-160: scenario reports and quality gaps

- `scenario.Result.Outcome` is the one rule (passed, failed, nothing-checked). `bundle run`’s own text and JSON reports moved into `reporting` so they follow it.
- Scenario JSON reports gain `reportVersion`, `clrsigVersion`, `outcome`, `counts`, and `spec` per step. Every format says what was not compared with the spec.
- Quality gaps count each operation once (`QualityReport.GapOperations`). The exports no longer say all is clear while operations are uncovered.
- **Behaviour changes, for the release notes:** a run that sends nothing has `passed: false` in JSON and an error case in JUnit although the exit code is 0; summaries count it apart; it is not recorded in coverage or the app’s run log; the `coverage quality` total is a number of operations and its closing line is reworded.
- **Guards:** `reporting/scenario_outcome_matrix_test.go` (add a new format to `everyRunReport`), `coverage/gap_count_test.go`, app and component tests.
- **Not done:** desktop exports have no `clrsigVersion`. Nothing was tried by hand in the app.

### 2026-11-29 — B-159: one definition of the HTTP method colours

- `packages/core/httpmethod/colors.json` holds a dark and a light colour per method, and one for other methods. **Change a colour there only.** Go embeds it (`httpmethod.ColorOf`); the frontend imports it, and `lib/methodColors.ts` writes the CSS classes at startup (`methodClass`).
- Replaced six tables that disagreed (the file tree also for PATCH, HEAD and OPTIONS) and removed the unused `CoverageDashboard.tsx`.
- **Visible changes:** the Contracts screens and the exported Contracts HTML now use GET green and POST blue; Contracts gains light-theme colours; shades may differ very slightly.
- **Guards:** `httpmethod` and report tests; `methodColors.test.ts` (also fails on a new method-to-colour table in the frontend, in the usual `METHOD: 'colour'` form only); `e2e/tests/frontend/method-colors.spec.ts` checks the shown colour in both themes.
- **Not done:** only method colours; status and result colours are still set where used. Not looked at in the desktop app.

### 2026-11-29 — Explaining failed responses, phase 1

- The B-164 network explanations now have catalog IDs (`CS-NET-001` to `CS-NET-004`) and also appear in app scenario steps and in the JSON, HTML, Markdown and JUnit reports of `run` and `bundle run`. Proposal: `docs/enhancements/2026-11-29-response-explanations.md`.
- JSON gains `explanation` per step (a new field, so `RunReportVersion` is unchanged) and `id` in the `clrsig request` explanation. In JUnit it is added to the error text; the message stays the raw error.
- **Guards:** `reporting/explanation_matrix_test.go` makes the four real failures and checks every format, the catalog row, and that `conform` reads the same cause.
- **Not done:** `conform` keeps its own wording. GitHub annotations, the Run All list and the scenario run log show the error only. Not tried in the running app.

### 2026-11-29 — Explaining failed responses, phase 2

- Three rules without a spec: `CS-HINT-001` (`scenario/missing.go`), `CS-HINT-002` and `CS-HINT-003` (`executor/hint.go`). In scenarios only for a failed step that did not assert the status it got; on the request screen and in `clrsig request` whenever the evidence is there. JUnit adds the line to a failure’s text as well as an error’s.
- `domain.Response` records whether the request that got the answer had an `Authorization` header and followed a redirect, not the value. Request history does not store explanations.
- **Security:** `CS-HINT-003` repeats only the scheme, `error`, `error_description` and `scope` of `WWW-Authenticate`, limited in length, without the request’s credentials, token-like text or the run’s secrets. A server could still repeat a value that none of these recognises.
- **Guards:** `scenario/explain_test.go` (speaking and silent cases, echoed credentials), `reporting/explanation_matrix_test.go`.
- **Not done:** `conform`, GitHub annotations. Not tried in the running app.

### 2026-11-30 — Demo workspace: troubleshooting examples

- `scenarios/5-troubleshooting/` and `requests/9-troubleshooting/` show every `CS-NET` and `CS-HINT` explanation, and a scenario where expected errors stay quiet.
- The Demo Server’s `/status/{code}` takes `retryAfter`, and its profile 401 sends `WWW-Authenticate`. No new route, so the demo spec is unchanged.
- **Guard:** `demo_troubleshooting_test.go`. It relies on nothing listening on local port 1.

### 2026-11-30 — Prepared 0.17.0

- Version, release notes, upgrade notes, Action references and screenshots.
- A review of the guides found them behind the code: `request`, `bundle`, troubleshooting, MCP and CI guides, and the README’s quality signals. Backlog entries still marked “not yet released” now name the release that first held them, taken from the tags.

### 2026-11-30 — Released 0.17.0

- Tagged `2cac942`, after CI passed on that commit and the sandbox CI passed against `main` at it.
- All release and post-release smoke jobs passed; 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes. The downloaded Windows binary reports v0.17.0.
- The sandbox pins v0.17.0: all expectation files and 60 fuzzed specs passed with the released binary; its CI and Action smoke test passed.
- The website moved to v0.17.0 and was pushed (the owner deploys it). The 59 Learn cards were run with the released binary against the sandbox in Docker; five cards got new output.
- Branches: `feature/response-explanations` and `test/coverage-and-bugfixes`, both fully in `main`, were deleted.

### 2026-11-30 — B-181, B-182: a request that uses an unset `${NAME}` is not sent

- The resolver remembers which values rest on an unset reference, follows them into values built from them, and `NotSendable`, the scenario runner and `conform` refuse a request that uses one. The finished text cannot be searched instead: an unset reference and an escaped `$${NAME}` look the same.
- The command line resolves the environment once and builds resolvers from the result. A resolved value is now marked and not expanded again, which also stops an escaped `$${NAME}` from being expanded on that second pass.
- **Behaviour change, for the release notes and upgrade notes:** runs that passed can now fail, when a request used a `${NAME}` that is not set. Set the variable, give `--var`, or write `$${NAME}` for the literal text in an environment value.
- **Guards:** `variables/unset_test.go`, `apps/cli/unset_env_test.go` (counts what reaches a server, per command), the app test.
- **Not covered:** a base URL or a certificate path with an unset reference is not part of this rule. Not tried by hand in the app.
- User guide and format spec say that `failPolicy: skip` looks at the step before only (B-182).
- **Before the next release:** the sandbox case `run-005-unset-environment-variable` (`expectations/conform-fail.yaml`) pins the old behaviour. It is right for the pinned v0.17.0 and fails against `main`, so the sandbox CI against `main`, which a release requires, fails until the expectation is changed. The other expectation files passed.

### 2026-11-30 — B-183 (security): a setup extraction is never a reference; prepared 0.18.0

- `conform --setup` and the app’s setup scenario added extracted values to the environment, and the resolver then read `${NAME}` and `{{name}}` in them. A malicious or compromised server could so be sent any process variable or environment value. Reproduced with dummy values on the source, not on a released binary; the code and tags put it in 0.9.1 to 0.17.0.
- `EnvironmentVariable.Literal` marks a value that came from a server. The resolver, `MissingEnv` and `SecretValues` take it as it is. Step extractions inside a scenario were not affected: they are substituted once.
- Held back locally until the release could follow at once, because the repository is public.
- **Guard:** `apps/cli/setup_literal_test.go`; it fails without the fix.
- Version, release and upgrade notes (B-181 changes behaviour, hence a minor version), Action references. The “Upgrading to 0.16.0” heading, lost while 0.16.1 was prepared, is back.

### 2026-11-30 — Released 0.18.0

- Tagged `815d8bb`, after CI passed on that commit and the sandbox CI (its `clrsig-0.18.0` branch) passed against `main`.
- All release jobs passed. The Homebrew smoke job never got a macOS runner; the smoke workflow was run again and all five jobs passed. 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes.
- The setup flaw (B-183) was reproduced with dummy values on the released 0.17.0 Windows binary, and not on the 0.18.0 one. Versions before 0.17.0 were not run.
- The sandbox pins v0.18.0: all expectation files and 60 fuzzed specs passed with the released binary; its CI and Action smoke test passed. The branch is merged and deleted.
- The website moved to v0.18.0 and was pushed (the owner deploys it). The 59 Learn cards printed their recorded output with the released binary against the sandbox in Docker.
- **Not done:** the app was not tried by hand.

### 2026-11-30 — B-184, B-185: no spec is information; the two purposes in the app’s documents

- A run without a spec says `Spec: none used` (and whether there were assertions) in text, Markdown, HTML, JUnit and in the app; GitHub output counts such scenarios in its notice; JSON has `specUsed`. Verdict and exit code are unchanged. The 0.17.0 note that every report says what was not compared did not cover this case.
- **Behaviour change, for the release notes and upgrade notes:** `validate` now fails (exit 1) a scenario whose `specFile` file does not exist; before, only `--strict` reported it. An address is not fetched, and a file that exists but does not parse is still found by `run`, not by `validate`.
- `clrsig request` never compares with a spec and its output is unchanged.
- Wording follows the owner’s definitions: **Contract Validation** (spec optional) and **Spec Conformance**, for consumers and providers. No page, command or button was renamed; `action.yml` keeps its listing name. History (release notes, this file, proposals, reports) keeps the old words.
- **Guards:** `apps/cli/no_spec_test.go`, `validate_strict_test.go`, `ScenarioSetupPane.test.tsx`. Not tried by hand in the app.

### 2026-11-30 — Contract Validation Server

- A third dev server with no spec: a shop API under `/before` and `/after`, and a workspace whose scenarios pass on one and fail on the other, with one harmless and one unnoticed change. Design: `docs/enhancements/2026-11-30-contract-validation-server.md`.
- The three dev server workspaces refuse to open over one another; temporary-workspace cleanup and the recent list know the new prefix.
- No Settings entry for its port (automatic, from 8140).
- **Guards:** `contract_server_test.go` (both releases against the real workspace, the suggested currency assertion, one workspace at a time) and a browser test of the menu.
- **Not done:** not tried by hand in the app; the owner checks it before the release.

### 2026-11-30 — Prepared 0.19.0

- Version, release and upgrade notes, Action references and screenshots. Not tagged until the owner has checked the app.
- **Found by CI, before the tag:** a `.gitignore` of `*` inside the embedded workspace kept its environment files out of Git, and local tests passed with the files on disk. It is now written when the workspace is created. Guard: `TestEmbeddedSampleWorkspacesAreInGit`.

### 2026-11-30 — Released 0.19.0

- Tagged `910170e` after the owner said to release, with CI and the sandbox CI against `main` passed on that commit.
- All release and post-release smoke jobs passed. 13 files; the four checksum files match; Homebrew and Scoop carry the published hashes. The downloaded Windows binary reports v0.19.0 and refuses a missing spec file in `validate`.
- The sandbox pins v0.19.0: all expectation files and 60 fuzzed specs passed with the released binary; its CI and Action smoke test passed.
- The website moved to v0.19.0 and was pushed (the owner deploys it). The 59 Learn cards printed their recorded output with the released binary against the sandbox in Docker.

### 2026-11-30 — Vulnerability scan (B-099), dependency alerts, skip reasons (B-187)

- `govulncheck` v1.10.0 runs on the four Go modules (`vuln.yml`): push, pull request, weekly. A new tool outside the locked list, approved by the owner. It uses the newest Go 1.26 patch.
- First results: with the Go 1.26.1 on the maintainer’s machine, many standard library findings; with 1.26.11, none. The published 0.19.0 programs were built with 1.26.11; the Windows CLI, Linux CLI and Windows desktop binaries scan clean. A local build made with 1.26.1, such as the test build before 0.19.0, is not.
- **Not covered:** the Docker image’s Alpine packages, and development JavaScript dependencies.
- Dependabot alerts are on for four repositories (alerts only; no automatic pull requests).
- The app shows why a step was skipped instead of always “previous step failed”. Not tried by hand in the app.

### 2026-11-30 — B-167 phase 1: MCP `run_scenario` writes only when allowed

- A scenario with an enabled step that is not `GET` or `HEAD` now needs `--allow-writes`, `allowWrites: true` on the call, and no project file with `conform.readOnly: true` (the server’s, or beside the scenario or the spec in use). Decided before the first step; otherwise nothing is sent. `scenario.WritingSteps` is in the core, the policy in `apps/cli/mcp.go`.
- **Behaviour change, for the release notes and upgrade notes (needs a minor release):** MCP users whose scenarios write, a sign-in `POST` included, must now allow writes; in a read-only project such a scenario cannot run through MCP. `--allow-writes` now covers `run_scenario` too, so a server already started with it lets an agent that asks run writing scenarios. `clrsig run` and the app are unchanged.
- **Guards:** `apps/cli/mcp_run_writes_test.go` counts what reaches a server; its refusal cases failed before the change.
- **Not protected:** a `GET` that changes data; a secret sent in a read to any address; an agent with file or shell access. Phases 2 and 3 (files and destinations; untrusted server text) are open.
- Not tried with a real AI agent. The website and course were not changed: they describe released versions.

### 2026-11-30 — Prepared 0.20.0

- Carries B-167 phase 1 (a behaviour change for MCP users, with upgrade notes), B-187 skip reasons and the vulnerability scan.
- The CI run on 88db20f failed because no hosted macOS runner took one job; every job that ran passed.
- Found while preparing the phase 2 proposal: the body of a `GET` is built too, so a multipart `file` field sends any readable file (CS-RUN-039, confirmed by `TestMCPRunScenarioGetCanSendAnyFile_KnownGap`). Older than 0.20.0; not fixed in it. Stated in the release notes, guide and help text.

### 2026-11-30 — Released 0.20.0

- Tag `v0.20.0` on `2dab2ae`, with CI, the vulnerability scan and the sandbox against `main` green on that commit.
- All release and post-release smoke jobs passed. 13 files; the four checksum files match; Homebrew and Scoop carry the published checksums.
- The released Windows CLI over MCP stdio: the three refused cases of the write rule sent nothing; the allowed case sent both requests. CS-RUN-039 confirmed on it too.
- The sandbox pins v0.20.0: all expectation files and 60 fuzzed specs passed with the released binary; its CI and Action smoke test passed. It runs nothing through MCP.
- The website moved to v0.20.0 and was pushed (the owner deploys it). The 59 Learn cards printed their recorded output with the released binary. The course was updated.
- Not done: no real AI agent was tried; the desktop apps of the release were not started.

### 2026-11-30 — MCP attaches files only from its own folders (CS-RUN-039)

- Through `clrsig mcp` (`run_scenario` and `conform`), a multipart file field reads only inside the start folder or the folder of `--config`; a start folder that is, or contains, the home folder, or is a drive’s top, allows none. Stricter than the proposal’s decision 6: the scenario’s project is not trusted, because the agent chooses it.
- `executor.Options.ReadFile` (nil, as in `run` and the app: unchanged); `executor.FilesWithin` opens through `os.Root`, which also refuses a Windows junction leading out, and runs after variables are filled in.
- **Guard:** `apps/cli/mcp_files_test.go`; its refusal cases failed with the limit switched off. It replaces the known-gap test.
- **Behaviour change for upgrade notes:** an MCP upload from outside these folders now fails. Needs a release (the proposal suggests 0.20.1).
- **Not done:** scenario, environment, spec and `requestRef` paths, destinations and process variables (B-167 phase 2). Not tried with a real AI agent.

### 2026-11-30 — Prepared 0.20.1

- A security patch for CS-RUN-039. The owner confirmed the stricter folder rule.

### 2026-11-30 — Released 0.20.1

- Security patch for CS-RUN-039. Tag `v0.20.1` on `5c48feb`, with CI (the new tests on Linux too), the vulnerability scan and the sandbox against `main` green on that commit.
- All release and post-release smoke jobs passed. 13 files; the four checksum files match; Homebrew and Scoop carry the published checksums.
- The released Windows CLI over MCP stdio: the file attack that succeeded on 0.20.0 sent nothing; the write rule behaves as before.
- The sandbox pins v0.20.1: all expectation files and 60 fuzzed specs passed with the released binary; its Action smoke test passed.
- The website moved to v0.20.1 and was pushed (the owner deploys it). The 59 Learn cards printed their recorded output. The course was updated.
- The affected range (0.4.0 to 0.20.0) comes from the tags that first carried each feature; only 0.20.0 was run.
- Not done: no real AI agent was tried; the desktop apps of the release were not started.

### 2026-11-30 — MCP compatibility check and three protocol fixes (CS-RUN-040)

- Checked the released v0.20.1 on Windows: Claude Code 2.1.333 and the official Inspector 2.17.0 (legacy and auto) connect through the `initialize` fallback; the Inspector’s modern-only mode does not.
- Fixed, not yet released: `ping` is answered; an unreadable message gets `-32700` or `-32600`; a tool call without arguments names the missing one.
- The error reply omits `id`. JSON-RPC 2.0 asks for `null`, but the schemas of `@modelcontextprotocol/core` 2.4.0 reject `null` and accept an omitted `id`.
- **Guards:** `apps/cli/mcp_protocol_test.go`; the three fix tests failed before the change.
- **Not done:** the `2026-07-28` protocol (needs a proposal; revisit when an app people use requires it). Claude Desktop, Cursor and other agents, macOS, Linux and the official conformance suite (it documents testing a server by URL) were not tried.

### 2026-11-30 — B-188 phase 1: the chosen environment, and the Run Log's own steps (CS-RUN-041, CS-RUN-042)

- Proposal accepted: [scenario run context](../enhancements/2026-11-30-scenario-run-context.md).
- Fixed, not yet released: the app ran a scenario with the active environment when the chosen file could not be parsed. A test showed the request reaching the active environment's server and a PASSED result. Now nothing is sent. A missing file is refused the same way, and both appear as failed in an export.
- Fixed, not yet released: every Run Log row showed the scenario's latest saved result. A saved result now carries its run log ID; other rows show their stored summary. Results saved by earlier versions carry no ID, so their rows show the summary.
- Behaviour change: a run that passed with a broken environment file now stops.
- **Guards:** `apps/desktop/wails/scenario_env_test.go`, `ScenarioRunLog.test.tsx`; both bug tests failed before the fix. Not tried by hand in the running app.
- **Not done:** phases 2 and 3 (CS-RUN-043).

### 2026-11-30 — Prepared v0.20.2

- A patch release: CS-RUN-040, CS-RUN-041 and CS-RUN-042.

### 2026-11-30 — Released v0.20.2

- Tag `v0.20.2` on `731e60c`, after CI, the vulnerability scan and the sandbox with `clrsig` from `main` passed on it. All release and post-release smoke jobs passed.
- Checked: 13 files, the four checksums, the Homebrew and Scoop hashes; the released Windows CLI answers `ping`, an unreadable message and a call without arguments.
- Sandbox pinned (`729ca18`), the Action smoke test passed, every expectation file and 60 fuzzed specs were as expected. `ok` first stopped on a dropped connection at its first reset, right after the container started; it then passed three times.
- All 59 Learn cards matched. Website pushed (`715cfe0`; the owner deploys). Course notes updated (`8f54bf7`).
- One browser test was flaky while preparing the release (B-189).
- **Not checked:** the released desktop apps were not started, so the two app fixes were not tried on them.

### 2026-11-30 — B-188 phase 2: a current result for each scenario in each environment (CS-RUN-043)

- Built, not released: the run log records the environment actually used, where requests went, the first step, cancel, the seed and keyed marks of the scenario and spec. The rule for the current result is in `packages/core/history`. The Workspace page counts each environment on its own over all runs; the Run Log shows what each run ran against; a note after a run names an earlier failure. Runs that send nothing are now logged as **Not run**.
- Decided while building and confirmed by the owner: the request cut off by Cancel is not a failure; a not-run entry holds a fixed reason, not the error; known secret values are masked in logged step errors, labels and titles, which were stored unmasked before except for passwords in addresses.
- The history database gains columns with defaults. A test writes and reads it with the column list of 0.20.2. In 0.20.2, a **Not run** entry written by the new version would count as a failed run.
- Limits: where requests went is the address asked for, not one reached through a redirect. Only values of variables marked secret are masked. Results saved before this change are not rewritten.
- **Guards:** `packages/core/history` tests, `apps/desktop/wails/scenario_log_test.go`, screen tests and a browser test with two environments. The browser test and screenshots use a test double, not the Go code. Not tried in the running app.
- **Not done:** coverage per environment (phase 3, CS-RUN-044).

### 2026-11-30 — Prepared v0.21.0

- A minor release: B-188 phase 2 changes what the app records and shows.

### 2026-11-30 — Released v0.21.0

- Tag `v0.21.0` on `e07cfb6`, after CI, the vulnerability scan and the sandbox with `clrsig` from `main` passed on it. All release and post-release smoke jobs passed.
- Checked: 13 files, the four checksums, the Homebrew and Scoop hashes.
- Sandbox pinned (`db53aea`), the Action smoke test passed, every expectation file and 60 fuzzed specs were as expected on the first try, started after the server answered its health check.
- All 59 Learn cards matched. Website pushed (`b2a6184`; the owner deploys). Course notes updated (`86e8d91`).
- **Not checked:** the desktop app was not started, by Claude, from the release or from the source. The per-environment results rest on automated tests; the browser test and screenshots use test data.

### 2026-11-30 — B-190 phase 1: the left bar

- Proposal accepted: [first steps](../enhancements/2026-11-30-first-steps.md).
- Built, not released: Check Conformance moved up beside Scenarios, above Contracts. The bar shows names unless the user collapsed it (`ui.railExpanded` is now off only when saved as `false`).
- Behaviour change: someone who never pressed Expand or Collapse now sees the wider bar.
- **Guards:** `ActivityRail.test.tsx`, `App.test.tsx`; the order and default tests failed before the change. Browser and screenshot tests use a test double. Not tried in the running app.
- **Found in the screenshots and fixed:** at 160 pixels “Check Conformance” was cut off and “CLI Command Builder” wrapped, so the bar is 184 pixels. At the smallest window (900 pixels) the wider bar clipped the request URL field; its minimum width now gives way to the column. Two new browser tests in `app-shell.spec.ts` failed before these fixes. Browser tests now find the rail buttons by `aria-label`, because a bar with names has no tooltips.
- **Still tight at 900 pixels:** the “Query Params” tab wraps onto two lines and “Auth” reaches the edge of the editor. Collapsing the bar avoids it.
- **Not done:** the actions on the Workspace page (phase 2) and the new-user test (phase 3).

### 2026-11-30 — B-190 phase 2: what to do, on the Workspace page

- Built, not released: **What do you want to do?** at the top of the Workspace page (`WorkspaceStart.tsx`), with the two purposes as equal cards and a smaller **Send a request**; other buttons in an empty workspace. No button runs, sends or imports anything.
- The new-scenario name box, the template gallery and the import menu stay where they were, inside the sidebars. The page asks for them with a one-time `SidebarRequest`, cleared by whoever acts on it, so it does not repeat when the sidebar is shown again. These buttons never hide the sidebar, unlike a click on a lit rail icon.
- The empty Contracts sidebar now says what Contracts shows, and that scenarios without a spec do not appear there and that this is not a problem (found because the owner ran Contract Validation scenarios and expected coverage).
- The page header wraps in a narrow window.
- **Guards:** `WorkspaceTab.test.tsx` and `App.test.tsx` (the 20 new tests failed before the change); `workspace.spec.ts` checks that both main buttons are in view at 900 × 600, with content and empty.
- **Limits:** lint has two new set-state-in-effect warnings (`WorkspacePanelHeader.tsx`, `WorkspaceScenarioSection.tsx`), from consuming the one-time request. In an empty workspace at 900 × 600 the import line is partly below the fold. Browser tests use a test double; not tried in the running app.
- **Not done:** the new-user test (phase 3). Website, course and Learn cards not checked for this page. The new text in the Contracts sidebar has no test of its wording.

### 2026-11-30 — B-189: the flaky CLI Command Builder browser test

- **Cause, in the test:** its first check expected “Fill in the fields on the left to build the command.” The page shows that only until the first command is built, 150 ms after it opens; then it shows `clrsig run`. The check passed only if it ran in time. The error text (`Received string: "clrsig run"`) had been read as a command that did not update after choosing a scenario; the failure was before any choice.
- **Proof:** with a 300 ms wait added before the old check, 20 of 20 runs failed.
- **The page was not changed.** The Go builder also returns `clrsig run`, marked invalid, for an untouched form (`clibuild.Build`, read, not run for this).
- **Fix:** the test checks that settled state: the command is `clrsig run`, Copy is disabled and no “Fix the problems” text shows. The one test then passed 90 of 90 runs, and 45 of 45 with tracing on.

### 2026-12-01 — B-191 phase 1: the API Sandbox page, development runs only

- **Built, not released:** Help → Local Test Projects → API Sandbox, shown only when Wails reports build type `dev`. It lists the `runs` examples of the sandbox's expectation files, explains each (the sandbox's note, `clrsig <command> --help`), runs the real `clrsig` (built from this repository, or the installed one), and shows expected and actual exit code, a verdict and the output.
- **Safety:** every method of `SandboxService` refuses outside `dev`. No shell; only `clrsig` (and `go build`) is started. A temporary copy of the sandbox per run and its own home folder; `ADMIN_TOKEN` and `CLRSIG_*` removed. One health `GET` to loopback, no redirect, no proxy. An example naming a remote address is not run (this looks at the arguments only, not inside environment or scenario files).
- **Live run, 2026-12-01,** all 132 examples through the service, `clrsig` built from `main`, sandbox on this computer: 113 as expected, 13 partly checked, 3 not checked (patterns with lookahead), 3 cannot run (`{bigspec}`), none unexpected. The sandbox repository had no changes afterwards.
- **Found by that run and fixed:** each run copied 1,285 Git files and did not finish in 9 minutes, so `.git` is copied only for `--changed-against`. One example failed only here because its pattern spans standard output and standard error; the comparison now reads them in the order the sandbox's script does, while the page shows them as printed.
- **Guards:** `sandbox_service_test.go` (a stand-in program), `SandboxPanel.test.tsx`, `App.test.tsx`, `sandbox.spec.ts`. The screenshots were checked by eye in both themes and at 900 × 600.
- **Not done:** not tried in the running app (`wails dev` was already running on this computer and was left alone), so that it reports `dev` there rests on the Wails source. No `wails build` was run to see that the entry is absent. Not run on macOS or Linux. Phases 2 to 4.

### 2026-12-01 — B-192: tips at start

- **Built, not released:** a Tips window at start (`TipsDialog.tsx`) with 10 tips, Help → Tips…, and “Don't show tips when the app starts”. The first time the two purposes come first, then the order is random. The choice and “seen” are in local storage (`ui.tipsAtStart`, `ui.tipsSeen`); unreadable storage shows the tips.
- **Behaviour change:** every user sees the window at the first start after the upgrade. This changes a non-goal of B-190 (no pop-up tips).
- **Keeping it true:** commands live in `lib/tips.json`; `apps/cli/tips_test.go` parses each with the real command tree (flags, arguments, required flags), without running it. Pictures are cut from page elements by the screenshot tests (`fixtures/tipImage.ts`) into `public/tips/`; rerun them when the interface changes. **The wording has no such guard:** check it at each release.
- **Fixed while building:** the first read-only picture showed writes switched on, the opposite of its tip; an editor picture showed an unrelated warning; the intro picture was too small to read.
- **Tests:** the browser test double starts with tips off. `tips.spec.ts` walks all tips at 900 × 600 in both themes and checks that each picture loads.
- **Found:** B-193, a hard-to-read failed assertion in the light theme.
- **Not done:** not tried in the running app; the owner has not reviewed the wording; the website, course and release notes.

### 2026-12-01 — B-193: pale text in the light theme

- **Cause:** `index.css` gives Tailwind's 400 text shades darker colors in the light theme, not the 300 shades, which are paler still. Measured before: the failed assertion in a scenario result was **1.56:1** (4.5:1 is the WCAG AA minimum). The same class is used in the Run Log and the step result; other 300 shades were in the response comparison, the workspace import dialog and several hover states.
- **Fix:** a light-theme color for each 300 shade in use (six rules). Measured on a probe element: 5.75 to 7.49 as text, 8.09 to 9.88 on hover. The dark theme is unchanged.
- **Guards:** `lightTheme.test.ts` fails for a 100 to 300 text shade in the source without a light-theme rule; `light-contrast.spec.ts` measures the failed assertion in both themes. Both failed before the fix.
- **Limits:** only the failed assertion is measured in a real page; the guard checks that a rule exists, not its contrast. Other shades and see-through variants were not measured (B-194). Not tried in the running app.

### 2026-12-01 — B-194: every text color class readable in the light theme

- **Measured first,** in a browser, each of the 37 text color classes written in the app, on the page, a card, a gray row and a light tint of its own color: **19 were below 4.5:1** somewhere. Examples: sky 1.67, see-through amber 1.21, the left bar's “Collapse” (border color as text) 1.43. Four were 400 shades that already had a light color: amber, cyan and orange failed on gray rows or tints.
- **Fix,** in the `:root.light` rules only: darker colors; the see-through variants get the solid color; hover states go darker; “Collapse” and one faded note use the muted text color. The amber 400, cyan and orange colors are slightly darker than before. The dark theme is unchanged.
- **Two special cases,** written in the test: `text-[var(--color-background)]` is inverted tooltip text, measured on its dark background; `text-amber-500` colors folder icons only, held to 3:1.
- **Guard:** `light-contrast.spec.ts` finds the classes in the source and measures each; CI runs it. It replaces `lightTheme.test.ts` (B-193), which only checked that a rule existed. The new test failed before the fix.
- **Found on the way:** the screenshot of the CLI Builder sidebar was taken before the chosen command was shown (the committed one held the placeholder, a rerun held the previous command's text), the same race as B-189. It now waits for the command.
- **Limits:** measured on probe elements on the four backgrounds, not on every place in the app. A class built from pieces at run time is not found. Opacity fading, other colors and the dark theme are not measured (B-195). Not tried in the running app.

### 2026-12-01 — CI was red for nine commits; two fixes before the 0.22.0 release

- **What happened:** CI failed on every push from `ac44b37` (B-190 phase 1) to `c203724` (B-194). Nobody looked: the work was checked locally only. Found when pushing the release commit.
- **Fix 1, the left bar:** the expanded bar was a fixed 184 px. On the Linux CI machine the font is wider, and "CLI Command Builder" did not fit (the test of B-190 caught it). It was also wrong on every system for a larger font: the setting goes to 24 px. The bar is now as wide as its longest name (`max-content`, at least 184, at most 40% of the window). A new test sets the largest font size and failed with the old code. A first version capped it at 320 px, which was still too narrow for 24 px in the Linux font, as the next CI run showed.
- **Fix 2, the bindings check:** `scripts/check_bindings.py` reads only types written over several lines; `SandboxServer` and `SandboxCLI` were one-liners.
- **Process:** the pre-release list in `release-process.md` lacked the two script checks; added. The rule is also in the notes for working here: look at `gh run list` after a batch of pushes, not only before a release.
- **Not known:** whether other Linux-only differences exist; CI on the fix is the check.

### 2026-12-01 — Released v0.22.0

- Tag `v0.22.0` on `9fb964c`, after CI (8 jobs) and the vulnerability scan passed on that exact commit. The release workflow and every post-release smoke job passed.
- **Not in order:** CI had been red on the nine commits before the fixes (see the entry above) and was found only when the release commit was pushed. The release commit `d724ef7` itself failed CI; the tag is on the third fix on top of it.
- Checked: 13 release files, a checksum, the Homebrew and Scoop files (bumped by the bot, `c2715b3`), both Docker tags report `v0.22.0`.
- **Sandbox check, run after the tag, not before:** all six expectation files and 60 fuzzed specs came out as expected, with `clrsig` built from the tag, against a sandbox server already running on this computer. No CLI or core code changed since 0.21.0, so the result was expected.
- **Not checked:** `scoop update` and the installed desktop apps on this computer; the tips window, left bar and Workspace page of the release in the running app were seen by the owner in a practice run, not by Claude. The sandbox is not yet pinned to `clrsig` 0.22.0; the website, the course and the Learn cards are not yet updated.

### 2026-12-01 — CLI Command Builder, batch 1: `validate`, `impact`, `coverage quality`

- **What:** three catalog entries (inputs, help, exit codes from `docs/guides/cli`), sub-command support, and headings. A command now has a `Section` (Run and check, Changes, Coverage); the page shows the chosen command's heading open and the others closed, and the sidebar lists all of them. `coverage quality` starts with the open workspace as its folder. Design: `docs/enhancements/2026-12-01-cli-builder-more-commands.md`.
- **Core changes:** `Build` writes one argument per word of the command name (`coverage quality`). `Command` has `Sends` (only run and conform are checked for a `{{name}}` nothing defines; validate, impact and coverage send nothing, so the warning would have been wrong), `FindsProblems` (a mistake `validate` finds in a scenario is a warning, not an error that blocks building the command) and `NeedsOneOf` (validate needs a scenario or a spec). Report file names are made from the whole command (`reports/coverage-quality-openapi.html`) and `csv` has an extension.
- **What guards it:** the parity test walks the command tree with the words of each name; a new test parses the examples of every catalog entry (required inputs only, and every input) with the real command tree; build tests for each new command (rules, quoting of a path with a space in each shell, findings versus errors); Vitest for the grouping; Playwright for the headings, the two-word command and the workspace default, at 900 × 600. Writing the tests found that `csv` had no file extension.
- **Behaviour:** none for the CLI. The builder shows three more commands.
- **Not done:** not released; batches 2 and 3 (`coverage list`, `coverage reset`, `bundle`, `generate`, `request`, `init`, `config show`, `import`, and notes for `mcp` and `telemetry`); several scenario files in one argument; screenshots (`13`, `14`, `19`), the tips and the course still show three commands.

### 2026-12-01 — Batch 1 of the CLI builder failed CI once (my check was empty)

- **What happened:** the batch 1 push was red in "Desktop — build". Three test fixtures lacked the new `section` field. I had run `npx tsc --noEmit` in the frontend folder, which uses the root `tsconfig.json`; that file only lists references, so it checks no files and always passes. CI runs `tsc -b`, which checks the app and its tests.
- **Fix:** fixtures given a section (`8ad49a9`); CI green on that commit, all 8 jobs.
- **Guard:** the pre-release list and README-DEVELOPER already name `npx tsc --noEmit -p tsconfig.app.json`, which does check the files. Run that (or `npx tsc -b`) before a push, never the bare form.
- **Not done:** nothing in CI changed; the checks there were right.

### 2026-12-01 — CLI Command Builder, batch 2: coverage, bundle, generate, request

- **What:** eight more catalog entries: `coverage list`, `coverage reset`, `bundle validate`, `bundle run`, `bundle import`, `bundle export`, `generate` and `request` (inputs, help and exit codes from the real `--help` and `docs/guides/cli`). The page now lists 14 commands under four headings; **Files and setup** is new.
- **Core changes:** two input roles (`bundle`, `request`) and one kind (`outputDir`, for `generate`'s folder). `Command.Warning` and `Input.Warns` / `WarnsOn` give warnings for what deletes (`coverage reset`), replaces (`generate --force`, `bundle import --on-conflict overwrite`), writes secrets (`bundle export --keep-secrets`) or sends for real (`bundle run`, `request`); they never block building the command. The service lists the workspace's `requests/` files for `request`. A report-file suggestion is no longer made for `generate`, whose `--output` is a folder; `bundle run --format github` is not suggested a file.
- **What guards it:** the parity test now covers all 14 commands against the real command tree (it accepts a repeatable flag stored as a slice, which `bundle run --scenario` is); the examples test parses each entry; build tests for each new command, including each warning and the folder-not-file check; the service test checks every command's heading and formats.
- **Not done:** not released; batch 3 (`init`, `init github-actions`, `config show`, `import`, notes for `mcp` and `telemetry`); the repeatable flags (`--var`, `--report`, `--scenario`) are not offered; a bundle has no workspace picker (browse only); screenshots, tips and course still show three commands.
- **Risk:** the warnings are text, not a lock; a copied `coverage reset` still deletes.

### 2026-12-02 — CLI Command Builder, batch 3: init, config show, import, and the notes

- **What:** four more entries (`init`, `init github-actions`, `config show`, `import`), so the builder now covers every command except `mcp` and `telemetry`; those two are explained under **Also exists** (a goal, why there is no form, and example lines to copy), as the proposal decided. 18 commands under four headings.
- **Core changes:** `clispec.Notes()` and a service method `GetCliNotes` (the generated binding files were extended by hand; `models.ts` is generated and ignored). `import` is the first command whose first argument is a choice (`postman` or `insomnia`), and `config show` the first with an optional choice; both work with the existing input kinds, so no new kind was needed.
- **What guards it:** the parity test now counts optional arguments (`[folder]`, `[command]` of `config show`) and still skips `[command]` where it means sub-commands; examples of the four entries and of both notes are parsed with the real command tree; build tests for each new command (argument order, choice errors, `--output` only with `--write`); Vitest and Playwright for *Also exists*.
- **Not done:** not released; the repeatable flags; screenshots, tips and the course still show three commands (the next step is to regenerate `13`, `14`, `19` and look at them); several scenario files in one argument.

### 2026-12-02 — CLI builder screenshots from the real catalog

- **What:** the builder screenshots (`13`, `14`, `19`, dark and light) were regenerated and looked at: they show the 18 commands under four headings and *Also exists*. They are made from the real catalog now: `apps/desktop/e2e/fixtures/cli-catalog.json` is written by a Go test (`TestCliCatalogFixtureIsCurrent`) and loaded by the screenshot specs, instead of from the hand-written test-double catalog with three commands.
- **Guard:** the same test fails when the file no longer matches the catalog, with the command to refresh it. The ordinary Playwright tests still use the small test-double catalog.
- **Not done:** the tips pictures (the one tip image of the builder shows only the command box, which did not change), the course and the website screenshots; the other gallery images are untouched.

### 2026-12-02 — Tips when a workspace opens; light theme by default

- **What changed (owner's request):** the Tips window no longer opens on the landing page; it opens the first time a workspace is open after the app starts, once per run, and its checkbox reads "Don't show tips when a workspace opens". The default theme is light (core `DefaultSettings`, the app's initial state, the user guide). A saved choice is kept; **Reset** in Settings now returns to light.
- **What guards it:** Vitest: no Tips on the landing page, Tips when a workspace opens and not again once switched off, light defaults; the Tips Playwright spec; the domain default test.
- **Not done:** the page's first paint is still styled dark before settings load, so a first launch may flash dark for a moment (not measured); the tips pictures follow the theme setting and were not recaptured; the course and website still describe tips at start.
- **Sandbox, same day (release check for 0.23.0):** `conform-fail` shows one mismatch, `seeded-jitter-repeats`, with clrsig built from `main` (three runs, a different pattern each time) and also with clrsig built from the `v0.22.0` tag (one run), on this Windows computer. The other expectation files and the 60 fuzzed specs came out as expected. So the mismatch is not caused by this release; why it did not appear for 0.22.0 is not known (timing is the likely cause, not proven).

### 2026-12-02 — Released v0.23.0

- Tag `v0.23.0` on `c2e56fd`, after CI (8 jobs) and the vulnerability scan passed on that exact commit. The release workflow (15 jobs) and every post-release smoke job passed. The commit has the same code as `b872d76`, which CI had also passed, plus the README fix and the Linux packages proposal.
- **In the release:** the CLI Command Builder for every command (batches 1 to 3), tips when a workspace opens instead of on the landing page, a light first-run theme, the README's Linux download fix. No `clrsig` command or file format changed.
- Checked after publishing: 13 release files, not a draft, not a pre-release; the bot bumped the Homebrew formula and the Scoop manifest to 0.23.0 (`734d39c`); the Docker image `v0.23.0` and, after a forced pull, `latest` report `v0.23.0`.
- **Before the tag (this time in the right order):** the whole pre-release list on `8fee6d3` (gofmt, Go tests in four modules, CLI build, bindings and script checks, both type checks, 1,772 Vitest tests, 199 Playwright tests, 40 screenshot tests with the changed gallery images restored as rendering noise), then the focused tests for the last two changes on `b872d76`. The sandbox ran against `main` before the tag.
- **Sandbox result, not fully explained:** `ok`, `ok-31`, `ok-features`, `contract-fail`, `diff` and 60 fuzzed specs came out as expected. `conform-fail` had one mismatch, `seeded-jitter-repeats`, in three runs with `clrsig` built from `main` and in one complete run with `clrsig` built from the `v0.22.0` tag, all on this Windows computer, with a different pattern each time. The sandbox's own notes say timing expectations are verified in the Docker container, not on a Windows host, so timing is the likely cause; that was not proven. One earlier `v0.22.0` attempt was killed by a `timeout` of mine (exit 143) and counts for nothing. The sandbox repository is pinned to `v0.23.0` in a local commit; its Linux CI run with the released binary is the check, and is not yet seen.
- **Not checked:** the installers and desktop downloads of the release on Windows, macOS and Linux; `scoop update` and `brew install` here; the released app in a real window (light first run, Tips when a workspace opens); a first-launch flash of the dark theme.
- **Not done:** the website and the course still describe tips at start and three builder commands; older course screenshots (20 to 40) and the Tips window picture; Linux packages (proposed, B-207).
- **Follow-up, same day:** the sandbox's CI run on Linux with the released `clrsig` v0.23.0 passed (`pytest` and `expectations (clrsig released)`, run `46837899085`), `conform-fail` included. So the one mismatch seen on the Windows computer did not come from the release. That it is a Windows timing effect is now the explanation that fits, not a proven cause.

### 2026-12-02 — Linux packages (phase 2 of the Linux packages proposal)

- **What:** `scripts/package-linux.sh` builds `clear-signal_<version>_amd64.deb` and `clear-signal-linux-amd64.tar.gz` from the Linux desktop app and the Linux CLI. The `.deb` installs the app as `clear-signal` (`/opt/clear-signal`, a link in `/usr/bin`), the CLI as `clrsig`, a launcher entry and the 256-pixel icon, depends on GTK 3 and WebKitGTK 4.1, and has no maintainer scripts. The `.tar.gz` holds the app, icon, launcher entry and `install.sh` / `uninstall.sh`, which install for one user under `~/.local` and remove exactly that. Source files are in `packaging/linux/`. `release.yml` has a `package-linux` job and `publish` attaches both files with `.sha256` files; `smoke.yml` installs the published packages in clean Ubuntu 22.04 and 24.04 containers; `ci.yml` has a `Linux packages` job that runs `scripts/test-package-linux.sh` with stand-in programs on every push.
- **Tested by hand, in containers, with the released v0.23.0 binaries:** the `.deb` installs with its dependencies on Ubuntu 22.04 and 24.04 (on 24.04 the GTK package is `libgtk-3-0t64`, which the `libgtk-3-0 | libgtk-3-0t64` dependency covers); `clrsig --version` says v0.23.0; the app is still running after 12 seconds under a virtual display; removal leaves `/opt/clear-signal` and the launcher entry gone. On Ubuntu 20.04 `apt` refuses the install because `libwebkit2gtk-4.1-0` is not available: the minimum is Ubuntu 22.04. The smoke job's own scripts were run against a local server in both containers; with a wrong checksum the step fails.
- **A defect found by the test:** `install.sh` ran `update-desktop-database`, which wrote a `mimeinfo.cache` file that `uninstall.sh` left behind. Neither script runs it now: the launcher entry names no MIME type, so the cache does not need it.
- **Not done:** not released; the README and the user guide do not mention the packages yet (they will at release, so they do not point at files that do not exist); not tried on a real Ubuntu desktop (launcher entry, icon, window-to-icon matching); Wayland not tried; the packages are not signed and there is no APT repository; the `Maintainer` field uses a placeholder address `noreply@clrsig.com` (set `MAINTAINER` to change it); AppImage and Flatpak not built; other distributions not tried for the `.tar.gz`.
- **Risk:** the release workflow cannot be run without a tag, so the new `package-linux` job and the changed `publish` step are tested only by their YAML parsing and by running the script on the released binaries. The first release with packages is therefore to be a pre-release tag.

### 2026-12-02 — Pre-release tags made safe; release candidate 0.24.0-rc.1 prepared

- **Found while preparing the rc:** a tag with a hyphen would have been treated like a release by the workflow. The Docker image would have been pushed as `latest`, `update-tap` would have pointed Homebrew and Scoop at it (so `brew upgrade` and `scoop update` would have installed it), and the Homebrew smoke check would have passed on it. The app's version parser (`changelog.ts`) and three document tests also accepted only `x.y.z`, so an `-rc.1` heading would have been skipped and its notes attached to the release before it.
- **Changed:** `release.yml` pushes `latest` only for a tag without a hyphen, skips `update-tap` for one, and `smoke` still runs when `update-tap` is skipped; `smoke.yml` skips the Homebrew check for one. The app reads `0.24.0-rc.1`-style headings. The documents' Action references must name the newest **stable** release, and the user guide's version must equal the newest entry, whatever its label. `docs/process/release-process.md` has a "Pre-releases" section.
- **What guards it:** `TestAPreReleaseDoesNotReachLatestOrTheTaps` fails if the conditions on `update-tap`, the `latest` tag step, `smoke` or the Homebrew smoke check are removed; a Vitest case reads a pre-release heading, and the ordering test knows that a pre-release comes before its release.
- **The rc itself:** release notes `## 0.24.0-rc.1 — 2026-12-02` and the user guide version are set; the content is the Linux packages only. The README and the user guide do not mention the packages yet: `releases/latest` does not point at a pre-release, so they would point at files that are not there. They get the text with the final 0.24.0.
- **Not done:** the workflow changes cannot run without a tag, so they are tested only by the YAML guard test and by reading; the first rc tag is their first real run (watch the `docker`, `update-tap` and `smoke` jobs, and confirm after it that Docker `latest` still reports 0.23.0 and the tap files still name 0.23.0). The rc is not tagged.

### 2026-12-02 — Pre-release 0.24.0-rc.1: what the first run found; 0.24.0-rc.2 prepared

- **The run, in order:** tag `v0.24.0-rc.1` on `d70a724` (CI on that commit had seven of eight jobs green; the eighth, a macOS job, was waiting for a runner and was cancelled at 15 minutes). In the release run the macOS desktop job was cancelled the same way, before running a step, so `publish` was skipped; re-running the failed jobs (attempt 3, after one attempt I cancelled by mistake about a minute after it queued) got a runner and everything built.
- **What worked:** the Docker image for the tag was pushed and **`latest` still reports v0.23.0**; `update-tap` and the Homebrew smoke check were skipped, so the tap files still name 0.23.0; the release is marked pre-release and has 17 files; the Docker and Action smoke checks passed; the published `.deb` and `.tar.gz` match their `.sha256` files. Run against the published rc.1 files, in clean Ubuntu 22.04 and 24.04 containers, the smoke scripts pass (install, `clrsig` v0.24.0-rc.1, the app starts, removal leaves nothing, the tarball installs and uninstalls).
- **What failed, and why:** the new Linux packages smoke job failed on both Ubuntu versions. GitHub renamed the published file from `clear-signal_0.24.0~rc.1_amd64.deb` to `clear-signal_0.24.0.rc.1_amd64.deb` (a `~` is not allowed in a release file name), so the job's download got a 404. I had flagged the risk before tagging and had not tested it, because it could only show on a real release. The package was not at fault.
- **Fix forward (0.24.0-rc.2):** the file name keeps the tag's hyphen (`clear-signal_0.24.0-rc.2_amd64.deb`); the version inside the package stays `0.24.0~rc.2`. `TestTheSmokeJobAsksForTheDebTheScriptNames` fails if the script and the smoke job name the file differently, or if the smoke job uses a `~` in a file name. rc.1 stays published as it is, a pre-release whose `.deb` is named with dots; its release notes in the app name the file with a `~`, which is wrong for that release, and the rc.2 notes say so.
- **Not done:** rc.2 is prepared and not tagged. The website is not updated. The release page of rc.1 was not edited to say it is superseded.
- **Process lesson:** a file name or path that a later job constructs by itself is a contract with the job that creates the file, and a test of that contract was missing. Also: a re-run of a queued job cannot be restarted in place; I cancelled attempt 2 without looking at the clock first.

### 2026-12-02 — Small UI fixes from the 2026-12-01 check (B-198)

- **Changed:** the request tree shows the method as `DEL`, `PATCH` or `OPT` where it showed `DELE`, `PATC` and `OPTI` (`methodLabel`, shared); Check Conformance's lit rail icon is orange, where it had the same sky blue as Requests (my slip when I moved it in B-190); the per-request timeout box is `w-20` instead of `w-16`.
- **What guards it:** Vitest for the labels and for the rail (no two lit icons share a colour; it fails if they do, checked by putting the sky blue back); the light-theme contrast spec already covers the orange (it has a light-theme rule).
- **Not reproduced:** the cut-off word "default" in the timeout box. Measured here, the old box had 46 px of room for 40 px of text. The report saw it in screenshots from another machine (fonts differ); the wider box is a precaution, not a proven fix. A test I wrote for it passed with the old width too, so it was removed rather than kept as a test that cannot fail.
- **Not done:** the status bar's pencil without a label (U12); the larger consistency pass over method labels, headers and accents (B-199, after the new-user test): the tabs still abbreviate `POST` as `PST`, the tree writes `POST`.
- **No release:** the changes wait for the next release (0.24.0).

### 2026-12-02 — Small backlog items: B-197, B-195 (part), B-198, B-204 (part)

- **The real-desktop check of the Linux package (owner, Ubuntu):** installed fine, launcher entry and icon present, and the icon matches the window. From the running app under a virtual display: the window class is `clear-signal` (the name of the launcher file), which is what desktops match on; `StartupWMClass=clear-signal` is now in the entry as well, and the package test checks it. The Ubuntu version and Wayland versus X11 were not recorded.
- **B-197 (the CLI's words for a missing file):** `readNamedFile` says `scenario file not found: x.yaml` (also spec, environment, request, bundle, export, baseline and `--setup` files) instead of the operating system's text, which differs between systems. Exit code 2 as before. Two tests; an older `import` test and the troubleshooting guide were updated for the new wording. `mcp` keeps its own wording.
- **B-195 part 1 (dark theme):** the "every text color class" check, which only ran for the light theme, runs for both. In the dark theme it found 26 failures; fixed by raising the dark secondary text (`--color-muted-foreground`), using the muted color instead of the border color for the left bar's Collapse label, replacing the faded `/60` texts, and one violet badge. The light-theme rules for the removed classes were dropped or renamed. **Left, and recorded:** red text on a hovered row, 4.40:1, because the same red fills buttons with white text (4.4:1 as well) and needs its own text color; the check carries an exception of 4.4 with that reason. Part 2 (opacity fading, non-class colors) is not done. The visible effect: secondary text in the dark theme is a little lighter.
- **B-198 rest and B-204 part:** the status bar says "Environment", the pencil has an accessible name, the workspace name has a folder icon; the Requests panel header shows the word "Import" next to its icon and every icon button has an accessible name. A first version of the status bar change broke a rail test whose selector matched any labelled button (it counted nine rail names); the selector is now scoped to the left bar.
- **Not done:** the response bar's icons, the empty Contracts text; the gallery screenshots are not regenerated (the dark theme and the status bar changed slightly); the other items of B-195 part 2.
- **Backlog housekeeping:** the stale statuses of B-015 (released in 0.23.0) and B-207 (pre-releases, real-desktop check, accepted) were corrected.

### 2026-12-02 — Release 0.24.0 prepared

- **What it is:** the Linux packages (a `.deb` and a `.tar.gz`, first released as the pre-releases 0.24.0-rc.1 and rc.2), the pre-release safeguards of the workflow, and the small items of this day: the CLI's words for a missing file, the dark theme's contrast, the status bar and Import labels, method labels, the Check Conformance colour, `StartupWMClass` in the launcher entry. No file format changed.
- **Prepared:** release notes `## 0.24.0 — 2026-12-02` above the two rc entries, the user guide version and a new part "The app on Linux", the README's Linux download rows and note, the Action references in the current documents (`@v0.24.0`).
- **Checked before the tag:** see the release record that follows the tag. The real-desktop check by the owner on Ubuntu (installs, launcher entry and icon, icon matches the window) is in the notes; the Ubuntu version and Wayland versus X11 were not recorded.
- **First time on the stable path:** this is the first stable release whose workflow runs `package-linux` and `publish` with the packages, then `update-tap` (Homebrew and Scoop move to 0.24.0) and the full smoke job including the Linux package checks. Watch those jobs, and afterwards check Docker `latest`, the tap files and the 17 release files.
- **The sandbox, before the tag:** with `clrsig` built from this code, `ok-31`, `ok-features`, `contract-fail`, `diff` and 60 fuzzed specs came out as expected; `ok` had **one mismatch** and `conform-fail` would have had two, because three expectations quote the old file-error wording (`PARSE ERROR: reading file`, `reading spec: open `, `reading baseline`). That is the intended change of B-197, but visible to anyone who matches on that text, and the release notes say so. The three expectations are edited in the sandbox's working tree and **not committed**: the sandbox CI runs the released v0.23.0, so they go in together with the pin to 0.24.0, after the tag. With them, `ok` and `conform-fail` came out as expected on this Windows computer (the timing sequence that was flaky there passed this time).
- **Not done:** the gallery screenshots are not regenerated (the dark theme, the status bar and the Requests panel changed slightly); the website and the course are not yet updated; the sandbox is not yet pinned to 0.24.0.

### 2026-12-02 — Two test-speed items: a changed-files test runner and a gate for the macOS Action self-test

- **Measured first:** a green CI run takes about 3 minutes (the longest job 169 s) because the jobs run in parallel. The delay that cost us was the **macOS Action self-test waiting for a runner**: 29 s of work, but 15 minutes of queue in one run and a cancellation (which turned green changes red) in two. Locally, the slow part was my habit of running everything with `-count=1` (no Go test cache) after every change.
- **`scripts/test_changed.py`:** maps the changed files (since `origin/main`, plus edited and new) to the tests that read them and runs those: Go modules with the test cache (correct by construction), `tsc -b`, `vitest --changed`, the browser tests only for frontend or browser-test changes, document and script tests, the package test where its tools exist. A path it does not know is reported, never ignored. `--list` shows the plan, `--all` runs everything, and the document says it is the fast loop, not the gate. 13 unit tests of the mapping (they run in CI with the other script tests).
- **CI: the macOS leg of the Action self-test is gated:** a `changes` job decides whether `action.yml`, `clrsig-action/action.yml`, `examples/` or `ci.yml` changed since the push's base commit; only then does the matrix include `macos-latest`. Anything undecidable (a new branch, an unknown base commit) runs everything. Checked by running the job's script for six base commits, and by `TestTheMacOSActionSelfTestRunsOnlyWhenTheActionChangesAndOtherwiseWhenUnsure` (it fails if the default is narrowed; checked by doing that).
- **Deliberately not done:** path filtering of the other CI jobs (they take 20 to 170 s; skipping them is how nine red commits went unnoticed, and a hand-made selection once passed everything with a type check that checked no file).
- **Not verified yet:** the dynamic matrix has not run on GitHub; the first push after this is its first real run (watch the `What changed` job and the self-test legs). The tag-time release workflow is unchanged: it still builds on macOS, and the post-release smoke job still runs the Action on all three systems.

### 2026-12-02 — Show in the left bar (rail only), and two bugs it showed

- **What:** Settings has a section **Show in the left bar**: five checkboxes (Requests, Scenarios, Check Conformance, Contracts, CLI Command Builder) and four presets that only tick them (Everything, Requests only, Contract Validation, Spec Conformance). Design and the owner's agreement: `docs/enhancements/2026-12-02-show-in-the-left-bar.md`. The setting is `hiddenSections` in the app settings; `domain.CleanHiddenSections` keeps known names, once each, in the bar's order, when settings are saved and when they are read (a file from a newer version, or a name that cannot be hidden, is dropped). The rail takes a `hidden` prop; **a hidden section is still drawn while it is the active page**, so a link that opens it never dead-ends. Workspace, Settings and Help cannot be hidden. The Workspace page and the empty states are unchanged; the left bar changes on Save, not as a preview.
- **What guards it:** Go tests for the cleaning and for the service (saved, restarted, a foreign file, reset); Vitest for the rail (hidden, the always-shown three, active-but-hidden, nothing hidden), for the section and the presets (ticking, saving, Cancel saves nothing); a browser test at 900 x 600 that hides the CLI Command Builder and brings it back with Everything.
- **Bug 1, mine, from the light-theme change:** the Settings dialog's own copy of the defaults still said `theme: 'dark'`, so a light theme was shown as "modified from default". Fixed; the three tests that encoded the old default now say light.
- **Bug 2, mine, found by the browser test:** with the new section the dialog was taller than a 600 px window and its footer (Save, Cancel) was off screen. The dialog is capped at 90% of the window height and its body scrolls. The browser test fails without the cap (checked by removing it).
- **A side effect to know:** `domain.Settings` holds a slice now, so it can no longer be compared with `==`; four tests use `reflect.DeepEqual`.
- **Not done:** the Workspace page's "What do you want to do?" cards and the empty states still mention every section; the tips, the course and the website do not mention the setting; no live preview of the bar while the dialog is open. To revisit after the new-user test (decision 4 of the proposal).

### 2026-12-02 — Automatic GitHub Actions turned off (owner's request); releases still start from a tag

- **Why:** there are no users yet, and waiting for a macOS runner (a job was cancelled after 15 minutes, three times that day) turned green changes red and stalled two releases. The owner asked to switch off macOS, Linux and other Actions "for some time". I checked what that would mean: every CI job, the release's publishing, the Docker image and the checksums run on Linux, and CI has no Windows job, so switching off everything but Windows would leave no CI and no way to release. The owner chose **automatic runs off, on demand only**.
- **What changed:** `ci.yml`, `vuln.yml` (push, pull request and the weekly schedule), `demo.yml` (push) and the sandbox's `ci.yml` (push, pull request, nightly) now have only `workflow_dispatch`. `release.yml` still starts from a `v*` tag; `smoke.yml` is still called by the release and can be started by hand. Nothing was deleted. Start one with `gh workflow run CI --ref main`.
- **The process now:** `release-process.md` and the developer README say to run `python scripts/test_changed.py --all` locally, start CI and the vulnerability scan by hand on the commit to tag, and tag that commit. The `changes` job of CI works on a manual start: with no base commit it runs every system.
- **What is given up, said plainly:** nothing checks a push unless someone runs it, so a break can sit on `main` until the next full run (the lesson of the nine red commits); the demo GIF is no longer regenerated by itself; the weekly vulnerability scan and the sandbox's nightly check against `main` no longer run. The local full check (`--all`) is the replacement, and it is as good as it is remembered.
- **Not changed:** the release workflow still builds the macOS app on a macOS runner, so a release can still wait for one; the v0.24.0 run is stuck in that state at the time of writing. Switching the macOS app build off would need a decision about the macOS downloads on the README and the website.
- **Backlog:** B-210 turns automatic runs back on.

### 2026-12-02 — Released v0.24.0

- **The tag, twice:** the first tag on `61e88d1` started a release run whose macOS app build waited 15 minutes for a runner and was cancelled, so `publish` was skipped. A re-run was accepted, but GitHub never created the new attempt: the run stayed `queued` with no jobs for over 20 minutes, `cancel` said it was completed and `rerun` said it was running, so it could be neither cancelled nor re-run from here (it still shows as queued). With the owner's go-ahead, the tag was deleted and created again on the same commit (no release page existed, so nothing was lost); the new run succeeded on its first attempt, all 18 jobs, including the macOS build.
- **Checked after publishing:** the release is not a pre-release and holds the Latest badge; 17 files, with `clear-signal_0.24.0_amd64.deb` (the name keeps no `~`); Docker `latest` and `v0.24.0` report `v0.24.0` (forced pull); the bot bumped Homebrew and Scoop to 0.24.0 (`1485bd8`); the `.deb`, the Linux CLI and the Windows CLI match their published checksums; the post-release smoke jobs passed, including the new Linux package checks on Ubuntu 22.04 and 24.04.
- **Before the tag:** the whole pre-release list on the release commit (gofmt, four Go modules, the CLI build, the bindings and script checks, both type checks, all Vitest tests, all browser tests), CI (9 jobs, macOS leg included) and the vulnerability scan green on `61e88d1` (started automatically, just before automatic runs were switched off). The sandbox, with `clrsig` built from that code, found **three expectations that quoted the old file-error wording**; they were changed with the pin, not before, because the sandbox CI runs the released binary.
- **After:** the sandbox with the **released Windows `clrsig` v0.24.0**: `ok`, `ok-31`, `ok-features`, `contract-fail`, `diff`, `conform-fail` and 60 fuzzed specs as expected (the timing sequence that was flaky on this computer passed). The pin and the three expectations are committed in the sandbox, not yet pushed; its Linux run with the released binary has to be started by hand and was not yet seen.
- **Not checked:** installing the Windows and macOS apps from the release; `scoop update` and `brew install` here; the released desktop app in a real window (the owner installed the `.deb` on Ubuntu: installs, launcher entry and icon, icon matches the window); the gallery screenshots, which are not recaptured (the dark theme's lighter secondary text and the status bar labels are in 0.24.0 and not in the pictures).
- **Not in 0.24.0 (committed after the tag, not released):** the left-bar setting (B-208), the changed-files test runner and the macOS gate in CI, the on-demand switch for automatic Actions, and two proposals (Settings in groups, B-209).
- **Lessons:** the release workflow still needs a macOS runner for the macOS app, so a release can stall on a queue; the first attempt and the stuck re-run cost most of an hour. `gh run list --commit <sha>` returned nothing for a commit that had runs, so runs are found by listing the branch. A re-run is cheap, a cancel is not undoable: look at the clock first.
- **Follow-up, same day:** the sandbox's Linux run with the released `clrsig` v0.24.0, started by hand after the push (run `46935396915`), passed, so the pin and the three changed expectations hold on Linux too.

### 2026-12-02 — Settings in groups, and 0.25.0 prepared

- **What:** Settings is a list of five groups on the left (Appearance, Left bar, Network, Dev servers, Privacy) and one group at a time on the right; a fixed height (the smaller of 520 px and 90% of the window), one Save and one Cancel for all, the last group remembered (`ui.settingsGroup`), a dot on a group whose settings differ from the defaults, and the arrow keys, Home and End move between groups (a vertical tab list). The panels of the groups that are not shown stay in the page, so typed values and errors are kept; Save opens the group that has a problem. Proposal and the owner's agreement: `docs/enhancements/2026-12-02-settings-in-groups.md`. Frontend only: no Go, no stored setting, no format changed.
- **What guards it:** 8 new Vitest tests for the groups and 6 existing ones rewritten to show their group first; checked by removing the error switch and the panel hiding (each is caught). A browser test at 900 x 600 goes through every group and fails if one scrolls or Save, Cancel or Reset leave the window; checked by shrinking the dialog to 260 px. The left-bar browser test opens its group first.
- **Pictures:** `09-settings` and `09-settings-light` were regenerated and looked at; they show the Network group (the group with most controls). The dark picture shows a dot beside Theme because the screenshot runs in the dark theme and the default is light, which is correct.
- **Prepared for 0.25.0:** release notes `## 0.25.0` (the Left bar section, the groups, the fix of the light-theme default mark, one line for people who work on the project), the user guide (a paragraph on the groups; version), the Action references (`@v0.25.0`). What is in it: everything committed after the 0.24.0 tag: the left-bar setting (B-208), Settings in groups (B-209), the changed-files test runner and the macOS gate in CI, and the switch of automatic Actions to on demand.
- **Before the tag:** `python scripts/test_changed.py --all` on the release commit; CI and the vulnerability scan started by hand on it (they no longer start by themselves); the sandbox's expectation files with a build of this code (no `clrsig` command changed since 0.24.0); tag that commit. The release still needs a macOS runner for the macOS app: if its job is cancelled while it waits, re-run the failed jobs and look at the clock first.
- **Not done:** the website, the course and the sandbox do not mention 0.25.0 yet; the gallery screenshots other than `09` are not recaptured.

### 2026-12-02 — Released v0.25.0, and a mistake of mine that turned the release into a draft

- **The tag and the run:** `v0.25.0` was tagged on `85643b3` (manual CI of 10 jobs and the vulnerability scan green on it, and the full local check). GitHub **created the release run 16 minutes late** (19:06 for a tag pushed at about 18:50), and its run list showed nothing for that whole time. The run itself was normal: all builds and packages, `publish`, `update-tap` and the smoke checks passed, except the post-release macOS Action check, which was cancelled in the macOS runner queue (so the run shows as failed).
- **My mistake:** I read the empty run list as a lost trigger, asked to delete and re-create the tag (as for 0.24.0), and ran a command that **printed the existing release page and deleted the tag in the same step, without reading the first before doing the second**. The release was already published. Deleting its tag turned it into a **draft** (`untagged-…`), and the re-created tag started a second run, which I cancelled before any job ran. I re-published the original draft against the re-created tag (same commit `85643b3`; `published_at` is now 20:41 instead of 19:14).
- **Checked afterwards:** one release for `v0.25.0`, not a draft, not a pre-release, Latest, 17 files from the first run; the tag on `85643b3`; Docker `latest` and `v0.25.0` report `v0.25.0`; the tap files name 0.25.0 (the bot's `184bf1f`); the `.deb`, the Linux CLI and the Windows CLI match their published checksums. The cancelled macOS smoke job was re-run on its own.
- **Lessons:** (1) GitHub's run list can be 15 minutes or more behind; before concluding that a tag did not start a run, look at the releases page and the tag's state, and wait 20 minutes. (2) A check and a destructive step are separate commands: read the check's result first. (3) Deleting a tag orphans its release. (4) For 0.24.0 the stuck run really had no new attempt (no release page existed); that is not the same situation and the same fix was wrong here.
- **What 0.25.0 contains:** the left-bar setting, Settings in groups, the fix of the light-theme mark in Settings, and tooling for people who work on the project. No `clrsig` command, file format or release file changed.
- **Not done at the time of writing:** the sandbox pin, the website and the course are not updated for 0.25.0; the gallery screenshots other than `09` are not recaptured; the released apps on Windows and macOS were not installed here.
- **Follow-up, same day:** every post-release smoke job of the first run passed after the cancelled macOS Action check was re-run on its own (attempt 2), and the sandbox's Linux run with the released `clrsig` v0.25.0, started by hand after the push (run `46968935308`), passed. The sandbox pin to v0.25.0 and its Windows check with the released binary are recorded in its task list.

### 2026-12-02 — Faded text and method colors measured (B-195 part 2), the response bar and the empty Contracts text (B-204)

- **Measured first:** the normal text colors faded by opacity: the muted color at 60% is 2.5:1 in the dark theme and 2.9:1 in the light one, at 80% 3.6:1 and 4.7:1 (dark, light), and even 90% fails in the dark theme; the text color itself stays above 4.5:1 from 50% (dark) and 60% (light).
- **Changed:** about twenty texts that were faded by opacity (empty-state lines, the Contracts counts and hints, the "Ctrl+F" hint, the workspace paths on the landing page, the sticky History header, the autocomplete hints, the Contracts rows that are not covered) are now in the full color; the size and the grouping carry the hierarchy. Unchanged lines of the response diff are the text color at 60% instead of 20 and 30%. The light theme's colors of GET, POST, PUT, PATCH, DELETE and OPTIONS are one Tailwind shade darker (`#047857` to `#065f46` and so on); the dark colors and the Go report code did not change.
- **What guards it:** a source scan (no browser) that fails on a plain `opacity-10..90` on a line that also sizes or colors text, with a short list of reasons for exceptions (icons, disabled things, two measured fades); a browser test per theme that measures every method as a badge and as text, the five JSON syntax colors and the 60% text, on the page, card and muted backgrounds. Checked: the scan fails when one faded text is put back, and the method test failed with the old light colors (16 cases).
- **B-204:** the Copy button of the response bar says Copy (the other icon buttons keep their tooltips), "Copy all headers" and "Collapse response panel" have accessible names, the empty Contracts text is two short paragraphs, and a test pins that it says a scenario without a spec is not a problem and never calls a spec required.
- **Not done:** a button in the empty Contracts state; the gallery screenshots (the method colors in the light theme and the faded rows changed slightly); the red text on a hovered row (4.40:1 in the dark theme) still has its documented exception. Not released: these go out with the next release.

### 2026-12-02 — Gallery screenshots recaptured; the Workspace cards left as agreed

- **Changed:** all screenshots were recaptured with the existing suites (`npx playwright test --grep "@screenshot"` in `apps/desktop/e2e`): `docs/images/` (both themes) and the in-app tips pictures in `apps/desktop/frontend/public/tips/`. They now show the darker light-theme method colors and the unfaded text (for example the not-covered rows in Contracts).
- **Not done, on purpose:** the Workspace page's "What do you want to do?" cards and the empty states are not changed for hidden left-bar sections. The agreed proposal (`2026-12-02-show-in-the-left-bar.md`, decision 4) says to revisit them after the new-user test.
- **Not done:** the website and course copies of these pictures (they use the released ones, and change with the next release); `09-settings.png` (dark) came out byte-identical.

### 2026-12-02 — The main pages at 900 px with long names (B-203, part 1)

- **Found by a new test:** `apps/desktop/e2e/tests/frontend/narrow-window.spec.ts` loads a spec, an environment and an operation with real-looking long names (mock data `conformContext` is now settable) at 900 x 600 and measures widths. Three faults that the short mock names had hidden: in Check Conformance the Spec and Environment lists were 56 px wide (they read "Che" and "Act"); in Contracts the spec title ran under the Export and Refresh buttons and the table lost its right columns; in the CLI Command Builder the command was 40 px wide (a letter per line), which needs no long names at all.
- **Changed:** these three pages put their two columns side by side only when the page area is 48rem or wider (a container query, Tailwind 4, no new dependency); below that the columns stack and the page scrolls. The Contracts table keeps its column widths and scrolls sideways when narrow (the sticky header stays sticky when wide), the title is cut with a tooltip and the "(path)" hint is hidden when narrow. Wide layouts are unchanged: the screenshots at their normal size did not change.
- **What guards it:** the three tests (Spec/Environment at least 160 px, the command at least 300 px, the title ends before Export, the path at least 150 px, no sideways page scroll); checked by taking the three fixes out: each test fails (40 px, 56 px, title not visible).
- **Not done:** Requests, Scenarios, Workspace and Settings with long names; "Query Params" wrapping; the Last result card. B-203 stays open for them. Not released.

### 2026-12-02 — Coverage per environment: proposal written (B-188 phase 3)

- **Written:** `docs/enhancements/2026-12-02-coverage-per-environment.md`: store each operation's last result per environment (an additive `environments` field in the same coverage file, plus a `schemaVersion`), read "All environments" as failing if the latest result in any environment failed, and a selector on Contracts. The stored file, the CLI, MCP and three report formats are involved, so it is a proposal.
- **Not built.** Recommendation in the proposal: wait (no users yet; the pages already say that Passing and Failing combine all environments). CS-RUN-044 stays a **gap**.

### 2026-12-02 — MCP tools read only inside one root (B-167 phase 2a, CS-RUN-045)

- **Changed:** `clrsig mcp` has a `--root <folder>` (default: the folder it starts in). Every file a tool is given (`scenario`, `envFile`, `specFile`, `spec`, `baseSpec`, `revisionSpec`), a request file named by a step, and the coverage `workspace` must lie inside it; otherwise nothing is read and nothing is sent, and the reply says so and names `--root`. The reply is the same whether the file exists or not, so an agent cannot map what is outside. A server started in a home folder, a folder that contains it or the top of a drive refuses to start unless `--root` names the folder. The tools have no argument that could widen the root.
- **How:** `executor.ReadInside` and `executor.DirInside` open through `os.Root` (a link or a Windows junction that leads out is refused when opened; the first version of the folder check used `EvalSymlinks`, which does not follow a junction, and the test found it); `scenario.ResolveRequestRefsWith` reads through a given reader (the CLI and the app still use `os.ReadFile`, so they are not limited); `fetchSpecWith` and `readSpecWith` do the same for specs. The multipart attach rule (0.20.1) now uses the same root.
- **What guards it:** `TestMCPToolsReadOnlyInsideTheirRoot` (each argument of each tool, `..`, an absolute path, a link, the same reply for an existing and a missing file, nothing reaches the test server, the private text never appears), `TestMCPServerStartsWithARootAndRefusesABroadOne`, `TestMCPToolListHasNoWayToChangeTheRoot`; checked: with the two limit functions turned off, five sub-tests fail. The CLI guide test requires `--root` in `mcp.md`.
- **Behaviour change (risk):** an MCP user who passes files from outside the folder the server starts in now gets a refusal and must add `--root`. A server that agent apps start in a home folder will no longer start without `--root`. Documented in `mcp.md`, the user guide and CS-RUN-045; the help changelog gets a line at release.
- **Not done:** `--allow-env` (2b), `--allow-host` and spec addresses (2c), untrusted server text (phase 3); the project file looked up beside a scenario for `readOnly` is still read from outside the root (it can only make the rules stricter); `clrsig run` and the app are not limited. Not released.

### 2026-12-02 — MCP: allowed hosts and process variables (B-167 phases 2b and 2c, CS-RUN-046 and 047)

- **Changed:** `clrsig mcp` connects only to this machine (`localhost`, loopback addresses) and to hosts named with `--allow-host host[:port]`, without a proxy; `${NAME}` reads only process variables named with `--allow-env`. Both closed by default, startup flags only, no off switch.
- **How:** `executor.Destinations` checks where a connection is opened (so redirects, retries, sign-in steps and spec downloads are covered); a name that is not allowed is refused before any DNS lookup; `localhost` is connected to the loopback addresses that were checked. The limit on variables travels with the environment (`domain.Environment.AllowedProcessVars`, never saved; nil, as in `clrsig run` and the app, is no limit), and MCP always supplies an environment, so a scenario's own `variables` are covered too. A refused variable reads the same whether it is set or not.
- **What guards it:** `TestMCPReadsOnlyAllowedProcessVariables`, `TestMCPConnectsOnlyToAllowedHosts` (a listener on a non-loopback address of the machine counts connections: step, redirect, spec address, conform base address, unlisted name, wrong port, allowed forms; it is skipped on a machine with no such address), `TestMCPServerRefusesLimitsItCannotRead`; checked: with both limits off, nine sub-tests fail.
- **Behaviour change (risk), the largest in this release:** an MCP user who tests a server on another machine, or uses a token through `${NAME}`, must add `--allow-host` and `--allow-env` after upgrading, or the requests are not sent. Said in the help changelog, the MCP guide and the user guide.
- **Not done:** text from a tested server is still passed to the agent as it is (phase 3); an allowed host receives whatever the agent sends; not tried with a real agent app on this version.

### 2026-12-02 — The local gate said "passed" while a catalog test was failing

- **What happened:** CI on the 0.26.0 preparation commit failed `TestListAndCatalogDocumentAgree`: CS-RUN-045 to 047 were not registered in the test's documentation-only list. The local gate had passed three times, and `417f3d8` was pushed with the test already failing (automatic CI is off, so nothing told us).
- **Cause:** the test reads `what-we-check.md`, outside its module, and Go's test cache does not watch such files, so `go test ./...` answered `ok` from the cache. The changed-files runner also ran only `./doccheck` for a document change, not the other packages that read documents.
- **Fix:** the three IDs registered; every Go step of `scripts/test_changed.py` runs with `-count=1`; a document change runs the core packages that read documents and the CLI and desktop tests. Two new script tests pin both.
- **Cost:** a document-only change takes longer in the fast loop (about the time of the CLI tests).

### 2026-12-02 — 0.26.0 released

- **Released** from tag `v0.26.0` on `b1f80de` after CI and the vulnerability scan passed on that commit (started by hand; the first CI run, on `9b26fe6`, failed on the catalog test above). All release jobs passed, the post-release smoke included (Docker image, Linux packages on Ubuntu 22.04 and 24.04, the Action on three systems, Homebrew); 17 release files; `releases/latest` is `v0.26.0`; the tap and Scoop were bumped.
- **Checked with the released Windows `clrsig`:** checksum and version; the sandbox's six expectation files and 60 fuzzed specs; four MCP calls over stdio (outside the root, an unlisted host, an unlisted variable: refused; a scenario on this machine: passed).
- **Followed up:** sandbox pinned to `v0.26.0` and its CI started; website updated and pushed (the owner deploys it); course chapter on MCP and verification log updated.
- **Not done:** no real agent app was tried on this version; the desktop app was not run by hand.

### 2026-12-02 — `clrsig mcp` v0.26.0 tried with Claude Code; one wording fault fixed

- **Tried:** the released Windows v0.26.0 from Claude Code 2.1.334 (headless, a throwaway MCP configuration, throwaway folders, a local stand-in for "another host" on the machine's own network address). Limits closed: a scenario outside the root, a step and a spec address on the other host (nothing reached it), an unlisted variable (value never in a reply), a `DELETE`, and a coverage folder outside were refused; a local scenario passed and `conform` ran read-only. With `--root`, `--allow-host`, `--allow-env`: the other host and the variable worked, the outside file stayed refused. Started in the home folder, the server did not start; Claude Code shows only "failed".
- **Fault found and fixed (not released):** a scenario step refused for a variable that is not allowed ended with "set it, or give the value with --var or in the environment"; setting it would not help and `clrsig mcp` has no `--var`. That advice is now added only for variables that are really not set (`variables.UnsetAdvice`); the MCP test requires that the refusal does not mention `--var`.
- **Not tried:** other agent apps, macOS and Linux, `--allow-writes`.

### 2026-12-02 — Start from a spec, phase 1 (B-205)

- **Added, in the app:** File > Start from a Spec… (also on the first screen and on an empty workspace's page): a spec (file or address), a server and a folder give a workspace with a copy of the spec, `clrsig.yaml` (read-only conformance), local and CI environments, a `scenarios/` folder and one request per operation using `{{baseUrl}}`. Preview before Create; nothing existing is replaced; nothing is sent to the API; the values still needed are listed. No scenarios are made (phase 2).
- **How:** new `packages/core/startspec` builds the plan and writes through `scaffold.Apply` (never replaces, never leaves the folder). Moved into core so there is one rule: request file naming (`importer.RequestStem`, used by Import OpenAPI too) and the list of needed values (`startspec.Needed`, used by `clrsig init`). `openapi.Spec.ServerURLs` offers only full addresses (server variables take their defaults; a relative one is resolved only against the address the spec came from). Desktop: `SpecStartService` (spec at most 10 MB) and a dialog with no logic of its own. No file format changed.
- **What guards it:** core tests (the acceptance: a made workspace passes a read-only conformance run against a test server with nothing else set up, and only `GET` is sent; preview writes nothing; existing files kept, a second run makes nothing; a password in a server address refused and a token in a spec address never written; a hostile spec cannot write outside the folder; every shipped spec becomes files that read back), service tests (the folder opens with the local environment and Check Conformance has the spec and project defaults), dialog unit tests (Create only after a preview of exactly what is in the fields) and a browser test at 900 x 600.
- **Behaviour change:** `clrsig init --spec` is unchanged in output; Import OpenAPI names files as before.
- **Not done:** smoke scenarios (phase 2), the CLI (phase 3), Swagger 2.0 (refused, with a pointer to Import OpenAPI); the dialog was not tried in the real desktop window, only against the test double; no gallery screenshot or tip yet. Not released.

### 2026-12-02 — Server text going to an AI agent: measured, and a proposal (B-167 phase 3)

- **Measured** with a local server built to misbehave, through the real MCP handlers: failed assertions quote the actual value with no limit (3,000 characters gave a 3,090-character line), extracted values and response property names are printed as read (a 600-character name gave a 2,684-character line), errors quote values taken from the server, and `Content-Type` and redirect hosts appear. Line breaks arrived escaped in the cases tried.
- **Written:** `docs/enhancements/2026-12-02-mcp-server-text.md` (a notice that quoted values are data, a 300-character line limit and a 20,000-character reply limit keeping the verdict; marking at the source later). Nothing built.

### 2026-12-02 — The scenario and request editors at 900 px with long names (B-203, part 2)

- **Found** with screenshots of long names: in the scenario editor the step list showed only "1 POST" (the row's five buttons were invisible until hover but still took about 100 px, leaving the label 0 px); the toolbar's environment selector could not shrink, so a long environment name pushed it past the window (to 1009 of 900 px) and Run with it; on the request editor "Query Params" wrapped onto two lines. The Workspace page held up.
- **Changed:** the step row's buttons (and "from here") now lie over the row's corner on hover or keyboard focus and take no room; the scenario toolbar wraps and its environment selector is at most 12rem and can shrink; the request tabs stay on one line and scroll sideways.
- **What guards it:** three tests in `narrow-window.spec.ts`; checked: without the fixes each fails (label 0 px, tabs 49 px tall, selector ending at 1009 px).
- **Not done:** the gallery screenshots; the Last result card of Check Conformance. Not released.

### 2026-12-02 — MCP replies mark and shorten what a tested server says (B-167 phase 3a, CS-RUN-048)

- **Changed:** every reply and tool error of `clrsig mcp` starts with a fixed notice that quoted values come from the tested server or the files under test and are data; a line over 600 characters keeps its first 400 and last 200; a reply over 20,000 characters keeps its start and its last lines (the verdict); control characters and direction overrides are written as escapes. One function (`forAgent`) in the tool dispatcher, so a new tool cannot skip it (a test goes over the tool list).
- **Changed from the proposal, with the owner:** the proposed line limit was 300 and cut the end. Measured while building: 13 of 702 lines of the sandbox's normal reports are longer than 300, and ordinary explanations end with where the fault is and how to fix it. Now 600, cutting the middle.
- **What guards it:** a server built to misbehave through the real protocol (long value, long property name, long header, escape sequence, direction override, 60 failing steps), all four tools with and without errors; edge tests of both limits.
- **Behaviour change (risk):** an MCP reply no longer begins with `READ-ONLY`: the notice comes first. Long values are cut for the agent; `clrsig run` shows all.
- **Not done and not claimed:** nothing detects sentences meant to steer an agent; marking at the source (3b) is not agreed. Not released.

### 2026-12-02 — A web page given as a spec is said to be one (CS-SPEC-004)

- **Reported by the owner:** Start from a spec with `https://github.com/go-api-libs/freepublicapis/blob/main/api/openapi.json` answered "yaml: line 46: mapping values are not allowed in this context". That address returns GitHub's HTML page about the file (line 46 is page styling); the file itself, `raw.githubusercontent.com/…`, parses (OpenAPI 3.1, 3 operations).
- **Changed:** `openapi.ParseBytes` refuses an HTML page with a message that says so and what to do, so every command and dialog that reads a spec gives it; Start from a spec also gives the exact file address for a GitHub page address. The address is not rewritten silently: the user gives the one clrsig names.
- **Guarded by** `TestAWebPageIsSaidToBeOne`, `TestRawFileAddress`, `TestAGitHubPageAddressIsAnsweredWithTheFilesAddress`. Not released.

### 2026-12-02 — 0.27.0 released

- **Released** from tag `v0.27.0` on `cbfc04c` after CI and the vulnerability scan passed on that commit (started by hand). All release jobs and the post-release smoke passed; 17 release files; `releases/latest` is `v0.27.0`; the tap and Scoop were bumped.
- **Checked with the released Windows `clrsig`:** checksum and version; the sandbox's six expectation files and 60 fuzzed specs; four MCP calls over stdio (each reply starts with the notice); the reported GitHub page address (named as a web page).
- **Followed up:** sandbox pinned and its CI started; website updated and pushed (the owner deploys it); course updated.
- **Not done:** Start from a spec was not tried on the released desktop build; no agent app was tried on this version.

### 2026-12-02 — Start from a spec: smoke scenarios and `init --smoke` (B-205 phases 2 and 3)

- **Why:** asked by the owner, without waiting for the new-user test. Nothing created scenarios from a spec.
- **Changed:** `openapi.SmokeOperations` and `startspec` make one scenario per tag in `scenarios/smoke/`, one step per `GET`/`HEAD` that can be sent with the values at hand: declared status plus the response against the spec (`specFile` relative to the scenario, now said in the Format Spec). Every other operation is listed with the reason. Left out too: a response that could not be matched to its operation (otherwise the step would pass unchecked), an example that reads as a variable or changes the path. The desktop dialog has a checkbox (on), the list, and "Open and run the smoke scenarios", which runs only files made just then. `clrsig init --smoke --spec` makes the same workspace; spec reading moved into the core (`startspec.Read`) so both read alike.
- **Guarded by** `startspec/smoke_test.go` (real local servers; only reads are sent; every step is matched against the spec; a broken response fails), `TestSmokeScenariosAgainstTheShippedServers` (demo: 11 steps pass; conformance server: the five faults on reads fail), `TestStartFromASpecAndInitSmokeMakeTheSameFiles`, `init_smoke_test.go`, dialog and hook tests, the 900 x 600 browser test.
- **Behaviour change / risk:** the dialog now makes scenarios unless unticked. `init --smoke` with a URL fetches it; `init` without the flag is unchanged. A `GET` that changes data cannot be told apart; the guide says so.
- **Not done:** not tried in a desktop build; tips, screenshots, website and course do not mention it. Not released.

### 2026-12-02 — Coverage results per environment (B-188 phase 3, CS-RUN-044)

- **Why:** an operation that failed against one environment read as Passing after a run against another.
- **Changed:** the coverage file gained `schemaVersion` and `environments` (described in the Format Spec, new section). Across all environments an operation fails if its latest result anywhere failed; worked out in `packages/core/coverage` when the file is read, so the app, `clrsig`, MCP and every report agree. One `Record` method replaces the two copies of the merge in the app and the CLI. Contracts has an Environment choice (shown when more than one has results); exports follow it; the contracts CSV gained `Environment` and `Failing In` columns at the end.
- **Guarded by** `coverage/environments_test.go` and `TestCoveragePerEnvironmentFromTheAppAndTheCLI` (a real `clrsig` run and an app run), Contracts tab tests.
- **Behaviour change:** numbers can show more Failing than before. A failure under a renamed or deleted environment stays until Reset data. **Risk:** an earlier release recording into a new file drops the per-environment results.
- **Not done:** no `--env` choice on `clrsig coverage`; screenshots not remade. Not released.

### 2026-12-02 — 0.28.0 prepared; 0.27.0 went out without its version and notes

- **Found:** the `chore: prepare v0.27.0 release` commit changed the README and screenshots only. `help/changelog.md` and the user guide stayed at 0.26.0, so the released 0.27.0 desktop app reports 0.26.0 and the documents named the Action at `@v0.26.0`. `clrsig`, the Docker image and the packages take their version from the tag and were right. `TestDocumentedActionRefsNameThisVersion` passed because the notes and the references agreed with each other.
- **Done:** notes for 0.28.0, and 0.27.0's added after the fact (saying so); version and Action references at 0.28.0; a line in the release checklist. The 0.27.0 files are not rebuilt.
- **Not done:** nothing automatic compares the tag with the notes.

### 2026-12-02 — 0.28.0 released

- **Released** from tag `v0.28.0` on `c7f9024` after CI and the vulnerability scan passed on that commit (started by hand). All release jobs and the post-release smoke passed; 17 release files; `releases/latest` is `v0.28.0`; the tap and Scoop were bumped.
- **Not checked:** the desktop apps and the Scoop install; smoke scenarios and coverage per environment have not been tried in a running desktop build.

### 2026-12-02 — A release now checks that the tag is the version the documents name

- **Why:** 0.27.0 was tagged without its notes and version, and nothing could see it.
- **Changed:** `release.yml` starts with `check-notes` (`scripts/check_release_notes.py`): the first entry of `help/changelog.md` must be the tag's version and list a change, and the user guide must name it. Every other job waits for it.
- **Guarded by** `scripts/test_check_release_notes.py` and `TestNothingIsReleasedBeforeTheNotesAreChecked`.
- **Not tried** in a real release run: the first will be the next tag. It does not check that CI passed on the tagged commit.

### 2026-12-02 — The sandbox with the released 0.28.0: a smoke scenario gap (CS-RUN-049, B-211)

- **Checked:** the released Windows `clrsig` v0.28.0 against the sandbox container: every expectation file and 60 random specs as expected.
- **Found:** `init --smoke` sends an array path parameter in `label` or `matrix` style as plain text, so a correct API answers 400 and the step fails. The tests of B-205 had no styled parameter. Recorded as a gap; **not fixed**.
- **Also:** CS-RUN-048 now says "from 0.27.0" instead of "the next release".

### 2026-12-03 — Smoke scenarios write path parameters in their style (B-211, CS-RUN-049); 0.28.1 prepared

- **Changed:** `openapi.pathText` writes `simple`, `label` and `matrix` path values (single, array, object, exploded or not). A value holding the style's own separator, a nested or empty one, or one that would change the path leaves the operation out. A simple-style array now has literal commas.
- **Guarded by** `TestSmokeStepsWritePathParametersInTheirStyle` (a real local server compares what arrives). Tried on the sandbox with a locally built `clrsig`: the `label` and `matrix` steps pass.
- **Found and not fixed:** a whole number of a million or more from a spec is sent as `1e+06` (CS-RUN-050, B-212).
- **Not done:** scenarios made by 0.28.0 are not corrected.

### 2026-12-03 — Large numbers are written in full (B-212, CS-RUN-050)

- **Why:** a number read as floating point was written with Go's default, `1e+06`. Found in smoke addresses; measured also in `conform` queries, generated form bodies, and assertions of JSON scenario files, where a correct response failed `eq` and passed `ne`.
- **Changed:** one rule, `domain.ScalarText`, used for spec values (path, query, header, cookie, form), assertion expected values, found JSON values and assertion labels in reports.
- **Guarded by** `scenario/large_numbers_test.go` (real local server) and two cases in the smoke style test.
- **Behaviour change:** assertions with such numbers can now give the opposite result, which is the correct one. Request and scenario files already written with `1e+06` in an address are not rewritten.
- **Not fixed:** above 2^53 digits are still lost reading a spec or a JSON scenario (CS-RUN-051, B-213). Format Spec unchanged. Not released.

### 2026-12-03 — The AI prompt starts with links to its documents

- **Why:** the owner asked for links first, and downloading as the fallback; the copied prompt carried the whole Format Specification and Example Scenario.
- **Changed:** **Copy AI Prompt** gives links to the two documents at this build's release tag (from the first entry of `help/changelog.md`), what to do when they cannot be opened (stop, do not guess, ask for the file), then the instructions. **Download** gives one file with both included, as the copy did before. The tab's page shows the addresses first (as text: a link would navigate the app's window).
- **Guarded by** `ai_prompt_test.go` (both texts, the tag, the linked files exist).
- **Risk:** an assistant may claim to have read a page it did not; it is told to stop, which cannot be enforced. A build between releases links to the last release's documents. **Not tried** with any AI assistant. Not released.

### 2026-12-03 — A published spec with harmless faults loads; a refused run no longer blanks the screen

- **Why:** the owner ran an AI-made bundle against GitHub's public spec. Nothing ran (a number as the example of a string; then bad `uri` defaults; then two pairs of paths differing only in a parameter name), **Details in Setup** went blank, and the scenario page did not say why.
- **Changed:** `openapi/tolerate.go`: a wrong example or default, and twin paths with no method in common, are accepted and reported by lint (CS-SPEC-003, new CS-SPEC-005). A layered router keeps the second twin matchable: the library's router would have passed its requests as "not in the spec". Anything else still refuses the document. A run that cannot start returns `steps: []`, also from saved results; the banner shows the reason.
- **Reverses** the 0.9.0 rule that a wrong-typed example refuses the spec (its two tests now expect acceptance).
- **Guarded by** `openapi/tolerate_test.go`, `scenario_refused_test.go`, a viewer test.
- **Tried** with the owner's bundle against api.github.com: all five scenarios run; 2 pass; the failures are GitHub differing from its spec (`homepage: ""` as a uri, `pull_request.merged_at: null` not nullable) and the bundle asking `/zen` for `text/plain` (415).
- **Behaviour change:** `validate --spec` passes such specs with warnings. Only the first wrong example or default is reported. `diff` was not tried with this spec. Not released.

### 2026-12-03 — Four faults found checking Course 2 (B-216 to B-219)

- **A failed `{{$function}}` in an environment value** was one error list on the resolver: `conform` gave it to whichever operation came first and sent the users of the value with the literal text. The resolver now keeps failures per variable, inherited by values built from it (as unset `${NAME}` references are). `TakeErrors` reports what the filled-in text used; `TakeAllErrors` keeps `run`, `request`, `bundle run`, `mcp` and setup scenarios sending nothing on any bad value. Negative probes that use one are skipped.
- **A baseline from a run nothing answered** is refused (CLI exit 2, and the app), the file untouched. A run in which only some operations got no answer still records them: waiting for the owner.
- **No answer fixes nothing** in a baseline comparison, for operations and probes (`CheckedOperations`, `WithoutUnchecked`). The other report formats list no fixed entries, so only the comparison changed.
- **Sample password** of the Contract Validation Server changed; masking itself is unchanged.
- **Guarded by** one new test per fault, each seen to fail without its fix.
- **Behaviour change:** `--write-baseline` can now exit 2. Not tried by hand in the app's screens. Not released.

### 2026-12-03 — No more Windows firewall prompts from this repository

- **Why:** the owner kept getting them. Windows asks when a new program listens beyond this computer, and every `go run` and `go test` builds a new program.
- **Changed:** the example server listens on `localhost:8080` instead of every address. The one test that needs a network address (`TestMCPConnectsOnlyToAllowedHosts`) is skipped on a Windows machine outside CI unless `CLRSIG_TEST_LAN=1`; CI still runs it.
- **Behaviour change:** the example server can no longer be reached from another computer or a container.

### 2026-12-03 — 0.28.2 released

- Tagged `44ca704` after CI and the vulnerability scan passed; the release and every post-release smoke job passed (17 files). It is the release of B-212, B-214 to B-216, B-218, B-219, the unanswered case of B-217, and the AI prompt change; entries above that say "not released" are in it.
- The published Windows program ran the owner's GitHub bundle: all five scenarios run.
- Not updated: `api-workbench-sandbox` and the course notes.

### 2026-12-03 — Baselines keep what was not checked; masking leaves variable names alone (B-217, B-221)

- **Why:** owner decisions after 0.28.2.
- **Baselines:** `conformance.BaselineToRecord` records a run in which only some operations or probes got no answer, keeps the earlier file's entries for them and returns a warning that `clrsig` prints and the app shows. An earlier file that cannot be read stops the recording.
- **Found on the way:** an entry of an unanswered probe was still listed as fixed when the baseline had been read from its file, because the file does not say an entry is a probe's. `WithoutUnchecked` now matches by description.
- **Masking:** `redact.HideValues` replaces secrets by value but leaves a variable name that contains one, when it stands as a whole word. Reports, response explanations, baselines and the scenario run log use it.
- **Not changed:** the request-as-sent view and the quoting in response hints mask as before.
- **Guarded by** `TestRecordingKeepsTheEntriesOfWhatGotNoAnswer`, `TestAProbeWithoutAnAnswerFixesNothingInABaselineFile`, `TestWriteBaselineKeepsWhatDidNotAnswer`, `TestHideValuesLeavesVariableNamesAlone`, `TestASecretInsideAVariableNameLeavesTheNameReadable` and one component test.
- **Behaviour change:** text that used to show `***` inside a variable name now shows the name. A baseline entry whose wording held such a name differs from one recorded before. Not tried by hand in the app's screens. Not released.

### 2026-12-03 — Spec report, phase 1 (B-220)

- **Why:** a refused spec named one fault per run, and of the wrong examples only the first.
- **Changed:** `openapi.Inspect` reports on any document; `validate --spec` prints a count (below the findings of a spec that loads: the sandbox showed that scripts match `OK` followed by the first note), every finding (20 of each check in text, all in JSON) and a line number. New ID CS-SPEC-006. Whether a spec loads is still decided by `ParseBytes`, and exit codes are unchanged.
- **Line numbers:** the library gives no place, so the operation, path or component is read from its message and looked up in the document. The line is where that part starts.
- **Tried:** GitHub's published spec: 3 errors and 607 warnings in about 4 seconds.
- **Guarded by** `TestInspectListsEveryFaultOfARefusedSpec`, `TestInspectOfASpecThatLoads`, `TestInspectOfWhatCannotBeRead`, `TestValidateSpecListsEveryFaultOfARefusedSpec`.
- **Behaviour change:** the text and JSON of `validate --spec` have more findings and fields; "why" and "fix" are printed once per check in text. Not released.
### 2026-12-03 — Spec report, phase 2 (B-220)

- **Added:** the **Spec report** dialog (Check Conformance, and a scenario that could not start), with HTML and Markdown download; `clrsig validate --spec … --format html|markdown`. The app reads a scenario’s spec from the saved scenario, as a run does, and only files of the open workspace otherwise.
- **Guarded by** `TestSpecReportInHTMLAndMarkdown`, `TestValidateSpecWritesAPage`, `TestSpecReportInTheApp`, component tests and one browser test.
- **Not done then:** phase 3, below.
- **Not done:** the CLI Command Builder does not offer the two page formats (it cannot say that they exclude scenarios). Not tried by hand in the desktop app. Not released.

### 2026-12-03 — Spec report, phase 3: possible problems (B-220)

- **Added:** CS-SPEC-007 (component nothing refers to), 008 (success response without a schema), 009 (secured operation without 401 or 403), with severity `possible`: they may or may not be errors, are listed apart, and change neither the verdict nor an exit code, also with `--strict`. Only the spec report has them; Spec health does not.
- **Guarded by** `TestInspectListsPossibleProblemsApart`, `TestPossibleProblemsNeverFailValidate` and the dialog test.
- **Limit:** a schema reached only through a discriminator without a mapping is listed as unused; the text says so.

### 2026-12-03 — Masked names: also a name nothing defines (B-221, before the 0.28.3 tag)

- **Fixed:** `{{shopToken}}` that nothing defines was still printed `{{***Token}}`. The names now include every `{{name}}` the scenario or an environment value refers to. Found by the new sandbox case, which stopped the release before the tag.
- **Guarded by** `TestANameNothingDefinesStaysReadableToo`.

### 2026-12-03 — Spec report on any file or address (B-222)

- **Why:** GitHub’s spec (about 15 MB) is not in the app’s spec list (4 MB) and the app took no address for a report. Missed when the report was built: it was tried only on the command line.
- **Added:** **Report on another file or address…** on Check Conformance. A file outside the workspace is read only after it was chosen in the file dialog; an address is fetched as typed; up to 64 MB (`startspec.ReadUpTo`). The download renders the report on screen without reading the spec again.
- **Guarded by** `TestSpecReportOnAPickedFileOrAnAddress`, a dialog test and a browser test.
- **Not done:** the lists’ 4 MB and Start from a spec’s 10 MB limits (B-223). Not tried by hand in the desktop app. Not released.

### 2026-12-03 — The Spec Report page (B-224)

- **Why:** the owner could not find the report on another file or address: two small links under a list. [Proposal](../enhancements/2026-12-03-spec-report-page.md); the owner chose a page of its own.
- **Changed:** **Spec Report** in the left bar, with a sidebar listing the workspace specs. The link on Check Conformance and the one beside a scenario that could not start open it. The window (`SpecReportDialog`) and the second link are gone. The left-bar section `specreport` can be hidden; the **Requests only** and **Contract Validation** buttons tick it too.
- **Guarded by** `SpecReportTab.test.tsx`, the rail, Check Conformance and scenario tests, two browser tests and a screenshot.
- **Behaviour change:** whoever hid sections before sees the new icon until they hide it. Not tried by hand in the desktop app. Not released.

### 2026-12-03 — JSON scenarios keep large whole numbers (B-213, part of CS-RUN-051)

- **Why:** an `expected` above 2^53 in a JSON scenario was rounded when read: the assertion failed on the number itself and passed on its neighbour.
- **Changed:** `serialization.ParseScenario` reads such a whole number of a JSON file as a 64-bit integer, as YAML does. Other values are read as before.
- **Guarded by** `TestWholeNumbersAbove2To53InJSONScenarios` (real local server; also writing the file back).
- **Behaviour change:** such an assertion can now give the opposite result, which is the correct one.
- **Not done:** values from a spec are still rounded (inside kin-openapi; keeping them means reading the document a second time beside the library). Numbers beyond 64 bits are unchanged. The visual editor was not measured. Not released.

### 2026-12-03 — The app reads specs up to 64 MB (B-223, CS-SPEC-010)

- **Why:** GitHub’s spec (15 MB) was missing from the app’s spec lists without a word, and Start from a Spec refused it.
- **Measured first** with a raised limit: Check Conformance loads that spec in about 2 s; Start from a Spec previews and creates in about 7 s each (1288 requests); Go heap about 1 GB.
- **Changed:** one limit, `startspec.MaxSpecBytes` (64 MB), for the lists, Start from a Spec, `clrsig init --spec` and the Spec Report. A larger spec in a workspace is named under the list on Check Conformance and Spec Report.
- **Guarded by** `TestLargeSpecsAreListedAndRead` and two component tests.
- **Risk:** a spec near the limit would need several GB of memory (extrapolated, not measured).
- **Not done:** the lists still stop at 40 specs without saying so. Not released.

## 2026-12-03: three desktop findings recorded, none fixed

- **What:** walking the desktop steps of the course on v0.28.5 found B-225 (stopping a dev server does not reopen the previous workspace), B-226 (passed assertions show no text) and B-227 (scenario cookies: replayed in the app, not in `clrsig`; the cookie gap, closed as CS-RUN-056).
- **Guarded by:** `TestScenarioCookies_AppReplaysThemTheCommandLineDoesNot_KnownGap` for the cookie difference.
- **Not done:** no behaviour changed; the three wait for the owner.

## 2026-12-03: B-225, B-226, B-227 fixed

- **Behaviour change (B-227):** scenario runs in the app no longer keep cookies; `executor.Options.WithCookies` and the cookie jar are gone. The owner chose this over cookies in both, or a scenario setting. A scenario that logged in through an automatic cookie now needs a `Set-Cookie` extraction and a `Cookie` header.
- **B-225:** starting a dev server closes the workspace's tabs but not the workspace, so the server's stop can reopen it. The Demo Server item is unavailable while another dev server runs, as the other two already were.
- **B-226:** the app shows a passed assertion's label (`reporting.AssertionLabel`, credentials redacted).
- **Guarded by** `TestRunScenario_SendsACookieOnlyWhenAStepSetsIt`, `TestSetCookieIsNotReplayed` and two app tests. Not released.


## 2026-12-04: the landing page no longer cuts off its top in a short window

- **Why:** the owner could not scroll to the app icon in a small window: the scrolling box centred its content with `items-center`, so content taller than the window overflowed above it, out of scroll reach.
- **Changed:** `LandingPage` centres with auto margins, which fall to zero when the content does not fit.
- **Also (owner):** each recent workspace shows its full folder path as stored, not the parent folder; a long one is cut at its start.
- **Also (owner: one path style):** recent and opened workspace paths are cleaned to the system's own separators (also in the File menu); two spellings of one folder become one entry and keep its remembered environment. Guarded by `TestRecentWorkspacePathsUseOneSpelling`.
- **Also (owner: avoid scrolling):** recent workspaces are in three columns, and below 760 px of height the spacing, icon and buttons are tighter.
- **Guarded by** four tests in `narrow-window.spec.ts`: no scrolling needed at 900 x 560, 700 and 900; both ends reachable at 900 x 360. Not released.

## 2026-12-07: macOS downloads are signed and notarized in the release (B-035, phase 1)

- **Why:** macOS blocks unsigned downloads. Design: `docs/enhancements/2026-12-07-macos-signing.md`.
- **Changed:** `macos-sign.yml` builds, signs, notarizes and checks both desktop apps and both macOS `clrsig` binaries; `release.yml` calls it and no longer builds for darwin itself. The bundle identifier is `com.clrsig.desktop` (`build/darwin/Info.plist`); `clrsig` is signed as `com.clrsig.cli`.
- **Behaviour change:** a release fails if a signing secret is missing. The macOS app's identifier changes from the Wails default, so macOS treats it as a new app.
- **Guarded by** `TestMacOSDownloadsComeOnlyFromTheSigningWorkflow`; the Wails and action version tests now also read `macos-sign.yml`.
- **Not done:** the certificate and secrets do not exist yet, so the workflow has not run; signing, notarization and a first launch of a download are unverified. The documents keep the unsigned-binary workarounds until a signed release is out. Not released.

## 2026-12-07: the landing page fits the smallest window without scrolling

- **Why:** CI failed on `narrow-window.spec.ts` at 900 x 560, and so did a Mac: the content was 16 px taller than its space. It had passed where it was written (2026-12-04); a different default font is the likely reason, not confirmed.
- **Changed:** below 760 px of height the `LandingPage` gaps, padding and demo text lines are a little tighter, which leaves about 12 px spare.
- **Guarded by** the existing tests in `narrow-window.spec.ts`. Not released.

## 2026-12-08: the first macOS signing run passed (B-035)

- A hand-started `macos-sign.yml` run built, signed, notarized, stapled and checked all four macOS files; the downloads were checked again on a Mac. This closes phase 1.
- **Seen:** the account's first notarization took over 60 minutes, and two runs got no macOS runner from GitHub.
- **Not done:** no signed release yet, so the documents keep the unsigned-binary workarounds.

## 2026-12-08: the app's file properties name its version and owner

- **Why:** `wails.json` had no `info`, so macOS and Windows showed version 1.0.0 and a placeholder copyright for the app.
- **Changed:** `wails.json` sets the product name, version and copyright. The version is now bumped in three files; a pre-release is written without its suffix there.
- **Guarded by** `check_release_notes.py`, which refuses a tag `wails.json` does not name, and its tests, one of which reads the tree. Not released.

## 2026-12-08: a missing spec under a linked folder is reported as missing

- **Why:** the pre-release check failed on a Mac: `workspaceinfo.within` could not resolve a missing file, so under a linked folder (`/var`, `/tmp`) it counted as outside the workspace, an information item instead of a problem.
- **Changed:** the nearest existing folder is resolved. **Guarded by** `TestWithin_AMissingFileUnderALinkedFolder`.
- **Also:** `clrsig diff --against` and `conform --changed-against` failed under a linked folder, comparing git's real top folder with the linked path. They now ask git for the folder inside the repository (`rev-parse --show-prefix`). Guarded by `TestDiff_AgainstThroughALinkedFolder`.
- **Also:** the app's `pathInside` had the same fault, so a new baseline could not be recorded under a linked folder; it now uses `workspaceinfo.Within`, which also judges a new file behind an outward link as outside. The sandbox runner now removes the real form of its temporary folder from the output too.

## 2026-12-08: Windows signing workflow written, not yet used (B-035)

- **Why:** the owner chose Azure Artifact Signing. Design: `docs/enhancements/2026-12-08-windows-signing.md`.
- **Changed:** `windows-sign.yml` builds in one job and signs, packages and checks in another that alone has `id-token: write` and runs in the `signing` environment. New actions, approved by the owner and pinned to commits: `azure/login`, `azure/artifact-signing-action`.
- **Guarded by** `TestTheWindowsSigningWorkflowIsInTheRightOrder`.
- **Not done:** the Azure account, identity validation and settings do not exist, so the workflow has not run. `release.yml` still publishes unsigned Windows files.

## 2026-12-08: Azure side of Windows signing set up (B-035)

- **Done:** Pay-As-You-Go subscription (billing account Individual), `Microsoft.CodeSigning` registered, resource group `clrsig-signing`, Basic account `clrsigsigning` (West US 2; billing started), role `Artifact Signing Identity Verifier` to the owner and `Artifact Signing Certificate Profile Signer` to app `clrsig-github-signing`, whose only credential is the federated one for environment `signing`. The three IDs are secrets and the endpoint, account and profile name are variables of that environment.
- **Not done:** identity validation (owner, in the browser), the certificate profile `clrsig-public`, the first signing run, and wiring `release.yml`.

## 2026-12-09: Windows signing works on a hand-started run (B-035)

- **Done:** identity validated (Individual, Public), certificate profile `clrsig-public` created, `windows-sign.yml` run 48251964389 produced an installer, a portable app and a CLI, all `Valid` with a timestamp, subject `CN=Fuat Yazar`. Downloaded files: `unsigned-windows` is also uploaded by design.
- **Changed:** the login step uses `allow-no-subscriptions` and no subscription id (the app's role is on the account only); the `AZURE_SUBSCRIPTION_ID` secret is removed. A signing 403 was a missing role assignment, re-created.
- **Not done:** `release.yml` still builds unsigned Windows files; check on a real Windows PC (5.9); the SmartScreen reputation builds slowly.

## 2026-12-09: the release publishes only signed Windows files (B-035)

- **Changed:** `release.yml` job `release-windows` now calls `windows-sign.yml` (with `id-token: write` on that job only and `secrets: inherit`); its own Windows desktop build, installer and the Windows entry of the CLI matrix are gone. `publish` still waits for it and takes the same artifact names. A signing failure fails the release; nothing unsigned can be published.
- **Guarded by** `TestWindowsDownloadsComeOnlyFromTheSigningWorkflow`.
- **Not proved:** a reusable workflow cannot be started by hand from a tag, so the permissions and the `signing` environment on a tag run are first exercised by the next release (the environment allows tags `v*`). Not done: documents and the check on a Windows PC (phase 3).

## 2026-12-09: documents say the downloads are signed (B-035)

- **Why:** macOS signing shipped in v0.28.7 and Windows signing in the pre-release v0.28.8-rc.1 (checked: the installer shows the publisher Fuat Yazar).
- **Changed:** `README.md`, `README-DEVELOPER.md` and `docs/guides/cli/getting-started.md` no longer send readers to `xattr` or right-click; they say which releases are signed, that macOS asks once for a browser-downloaded `clrsig`, and that SmartScreen may still warn about a little-downloaded file. `docs/process/manual-steps.md`, `path-to-1.0.md`, `new-user-test.md`, the backlog and the macOS proposal's status follow.
- **Not done:** the stable v0.28.8 (until then the latest stable Windows files are unsigned, and the README names the versions); the check of the Windows reputation over time; the website (`api-workbench-web`) was not looked at.

## 2026-12-09: release 0.28.8 prepared, the first with signed Windows downloads (B-035)

- **Changed:** release notes, user guide and `uses:` references name 0.28.8; the signing notes in the documents say 0.28.8 instead of the pre-release. `v0.28.8-rc.1` proved the signing on a tag; the installer shows the publisher on a Windows PC.

## 2026-12-09: automatic CI is back on (B-210)

- **Why:** with signed builds the next risk is a release built from an unchecked commit; the owner asked to proceed with the engineering items. The reason it was off (a macOS runner queue turning green changes red) is already handled: the macOS leg only runs when the Action's files change.
- **Changed:** `ci.yml` runs on push to `main` and on pull requests, with a concurrency group that cancels a superseded run; `vuln.yml` on push, pull requests and weekly. `demo.yml` stays manual (it commits a file), and so does the sandbox's CI (another repository). `scripts/test_changed.py` runs its steps with the Python that runs it, since this Mac and some systems have only `python3`.
- **Risk:** the push that changes `ci.yml` starts the macOS leg once. A run that waits long for a macOS runner can be cancelled, but a cancelled required job reads as red.

## 2026-12-09: the core and CLI Go tests run on Windows in CI

- **Why:** path 1.0 item 9; the released `clrsig.exe` is a Windows program that was only ever tested on Linux. Tried on a branch first (a failure would turn `main` red); all passed.
- **Changed:** job `windows-tests` in `ci.yml` (`go test ./...` in `packages/core` and `apps/cli`, on every push and pull request).
- **Not done:** macOS (scarce runners) and a test of the installed desktop app.

## 2026-12-09: proposal for a frozen command-line surface and JSON reports

- **Why:** 1.0 criteria 2, 3 and 5 are promises nothing tests. `docs/enhancements/2026-12-09-frozen-cli-surface.md`: a snapshot of the command tree and of each JSON report's shape, with `-update`, exit codes tied to the reference, and the new-check-at-warning rule.
- **Not done:** nothing is built; waiting for the owner to accept the proposal and answer its three open decisions.

## 2026-12-11: the command-line surface and the JSON reports are frozen by tests (1.0 criteria 2, 3, 5)

- **Why:** the 1.0 promise (a script that works keeps working) was a sentence nothing tested. Proposal `docs/enhancements/2026-12-09-frozen-cli-surface.md`, accepted by the owner with its recommended answers.
- **Changed:** `TestSurface` compares the Cobra tree (every command, flag, shorthand, type, default) with `apps/cli/testdata/surface.json`; `TestExitCodeTableMatchesTheTest` ties the exit-code table in `reference.md` to a table in the test; `TestReportShape_*` reduce each JSON report (`conform`, `conform --list`, `run`, `validate`, `diff`, `impact`, `coverage list`, `coverage quality`, `generate`, `import`, `request`, `bundle run`) to key paths and types, over a passing and a failing fixture, and compare with `apps/cli/testdata/reports/*.shape.json`; `TestStableFieldsTableMatchesShapes` keeps the table in the new "Stable in 1.x" section of `reference.md` equal to the shapes. `go test -update`, in `apps/cli`, rewrites the snapshots. `release-process.md` has the checklist lines (a snapshot diff is read; a new check ships at warning level first).
- **Behaviour change:** none; tests and documents only.
- **Not done:** a deprecation warning in the CLI (built with the first deprecation); `bundle validate` has no JSON report, so none is frozen; the shapes are the first ones and are to be reviewed with the owner before 1.0 for fields that should not be promised. Shapes only hold for fixtures: a field that appears for an input no fixture has is not frozen until one is added.
- **Also:** the owner checked the signed app on a real Windows PC: fine (path 1.0 criterion 6, manual steps).
- **Local note:** Go was not installed on this Mac; it was installed with Homebrew (1.27.5) to run these tests.

## 2026-12-11: owner decisions on the path to 1.0

- **Decided:** the schema migration policy is accepted as written (criterion 1); a retired check is removed from the catalog and its ID is never reused, a baseline naming it shows it as fixed (criterion 4); the frozen report shapes stay as they are (criterion 3); the moving `v1` tag for the GitHub Action is published at 1.0, not before (criterion 7).
- **Changed:** documents only: `path-to-1.0.md` (criteria 1, 3, 4, 7 and the retired-check rule), `schema-migration-policy.md` status.
- **Not done:** nothing is built for retired checks; the rule is written, and the next retirement should add a test that a baseline naming a removed ID loads and reports it as fixed.

## 2026-12-11: known-gaps review for 1.0 (criterion 11)

- **Changed:** `what-we-check.md` section 3 gains CS-GAP-020 (a spec of several files is refused), CS-GAP-021 (GraphQL, WebSocket and gRPC are not covered; OpenAPI 3.0 and 3.1 only) and CS-GAP-022 (unsigned Linux packages); the README says which APIs it is for. The other 14 gaps were checked against their tests and stand.
- **Not done:** pagination and Swagger 2.0 coverage are not stated anywhere and were left out on purpose; the three new gaps have no test (they are not checks), so they cite "no check exists".

## 2026-12-11: proposal for macOS tests and a desktop smoke test (criterion 9)

- **Why:** the core and CLI tests have never run on macOS, and nothing tests the installed desktop app. `docs/enhancements/2026-12-11-macos-tests-and-desktop-smoke.md`: part A, a `macos-tests.yml` called by the release (not on every push, because macOS runners queue); part B, a `--self-check` start-up mode of the desktop app and smoke jobs on three systems.
- **Not done:** nothing is built; waiting for the owner to answer three open decisions.

## 2026-12-11: the core and CLI tests run on macOS before a release (criterion 9, part A)

- **Changed:** `macos-tests.yml` (by hand or called) runs `go test -count=1 ./...` in `packages/core` and `apps/cli` on `macos-latest`; `release.yml` job `macos-tests` runs it after `check-notes` and `publish` waits for it; `release-process.md` has the checklist line. Not in `ci.yml`, so a queued macOS runner cannot turn a normal push red.
- **Guarded by** `TestTheReleaseWaitsForTheMacOSTests` (also: `ci.yml` must not call it).
- **Risk:** a release now waits for a macOS runner for one more job (it already waited for the macOS build); a failing macOS test blocks publishing.
- **Not done:** part B (`--self-check` and the smoke jobs).

## 2026-12-11: smoke test of the installed desktop app (criterion 9, part B)

- **Changed:** the desktop program answers `--self-check [file]` before it opens a window: the interface is inside the program (`frontend/dist/index.html`), the HTTP engine sends a request to a listener on `127.0.0.1` (random port, closed afterwards) and reads the answer, the history database can be created in a temporary folder; it prints `self-check ok <version>` (and writes it to the file, for Windows) and exits 0, or says which step failed and exits 1. Nothing of the user's is read or written. Every desktop build (`release.yml` Linux, `macos-sign.yml`, `windows-sign.yml`) gets the tag with `-ldflags "-X main.version=..."`. `smoke.yml` gains `desktop-macos` (checksum, Gatekeeper, stapled ticket, self-check) and `desktop-windows` (checksum, installer signature with timestamp, silent install, app signature, self-check), and the Linux `.deb` step runs the self-check. `ci.yml` builds the app and runs the self-check on Linux on every push, so that system is proved now.
- **Guarded by** `TestSelfCheck_*` (`apps/desktop/wails`), `TestDesktopBuildsCarryTheVersionAndTheSmokeChecksIt`; the smoke test's bash syntax test skips the PowerShell job.
- **Not proved:** the macOS and Windows smoke jobs and the version in the three signed builds run for the first time after the next release; a failure turns that release run red, it cannot stop the release. A headless runner cannot show that the window draws.
- **Behaviour change:** none for users; the desktop program has one more start-up argument.

## 2026-12-11: proposal for signing the Linux downloads

- **Why:** the `.deb`, `.tar.gz` and Linux binaries have only `.sha256` files, which prove no damage but not who built them (CS-GAP-022). `docs/enhancements/2026-12-11-linux-signing.md`: Sigstore keyless signing from the release workflow (a `sign-linux` job, one `.sigstore.json` bundle per file, verified by the smoke), with a signed APT repository as a later phase.
- **Not done:** nothing is built; waiting for the owner to answer four open decisions (the pipeline tool, the public log entry, per file or one checksum file, cosign or `gh attestation`).

## 2026-12-11: the Linux downloads are signed with Sigstore (built, not yet proved)

- **Changed:** `release.yml` job `sign-linux` (after the Linux build jobs; `contents: read` and `id-token: write` only) signs the `.deb`, the `.tar.gz`, `clrsig` and `clrsig-linux-amd64` with `cosign sign-blob --bundle` (cosign v3.1.6 from `sigstore/cosign-installer`, pinned by commit hash); `publish` waits for it and attaches the `.sigstore.json` bundles. `smoke.yml` job `linux-signatures` verifies each file with the command in `release-process.md` and checks that a changed copy fails. The proposal's four decisions were accepted as recommended.
- **Guarded by** `TestTheLinuxDownloadsAreSignedAndVerified`; `TestWindowsDownloadsComeOnlyFromTheSigningWorkflow` now expects exactly two jobs with `id-token: write` (`release-windows` and `sign-linux`).
- **Risk:** signing goes through Sigstore's public service (an outage fails the release; the job can be re-run); each signature is a public, permanent entry in Sigstore's transparency log with the repository and workflow name; renaming `release.yml` breaks users' verify commands.
- **Not done:** the README, user guide, getting-started and CS-GAP-022 still say the Linux files are unsigned, on purpose, until a release carries the signatures; the first run is a pre-release tag (a tag run cannot be started by hand); the APT repository (a later proposal).

## 2026-12-12 — v0.28.9-rc.1: first run of the new release machinery

What happened: the tag `v0.28.9-rc.1` ran every new job. Proved by it: the macOS tests inside the
release, the version in the three signed desktop builds, Linux signing (`sign-linux`, and the
"Smoke — Linux signatures" job that verifies each file), the macOS desktop smoke (Gatekeeper accepts
the notarized app, the ticket is stapled, `--self-check` prints the tag), and the Linux package smoke
on two Ubuntu versions (`self-check ok v0.28.9-rc.1`).

Found by it, two things:
- The desktop smoke asked for `.sha256` files for the macOS zip and the Windows installer. The
  release does not publish them (the downloads are signed, and the smoke checks the signature, which
  is the stronger check). Removed from `smoke.yml`; both jobs had stopped at a 404.
- A real bug in the app: on Windows the build has no console, `os.Stdout` is not a usable handle, and
  `io.MultiWriter` stops at the first failed write, so `--self-check <file>` left the file empty.
  Standard output is now best-effort and the file is always written. Guard:
  `TestSelfCheck_WritesTheFileWhenThereIsNoConsole` (fails without the fix, with the same empty file).

Not done: the Windows smoke is proved only by a release built after the fix (the next pre-release).
The `v0.28.9-rc.1` assets stay as published; they are a pre-release.

## 2026-12-12 — v0.28.9-rc.2 proves the release machinery

Pre-release `v0.28.9-rc.2` (built from the fix of the entry above) ran green end to end: macOS tests, signed builds with the version inside, Linux signing and its verification, and the smoke of the installed desktop app on macOS (notarized, `self-check ok v0.28.9-rc.2`), Windows (signed installer, install, signed app, `self-check ok v0.28.9-rc.2`) and Ubuntu 22.04 and 24.04. Homebrew and Scoop were skipped, as designed for a pre-release. The proposals for macOS tests and desktop smoke and for Linux signing are Done; criterion 9 is closed.

Not done: the documents that say "the packages are not signed" (README, getting-started, user guide, CS-GAP-022) change in the first stable release that carries the signatures; the next stable release must also be the one the docs name.

## 2026-12-12 — v0.28.9 prepared: the Linux signatures reach the documents

- **Changed:** `help/changelog.md` has a `0.28.9` entry (Linux Sigstore signatures, desktop `--self-check`, macOS tests in the release, the frozen command-line surface); the user guide and `wails.json` name 0.28.9; every `uses:` reference names `v0.28.9`. The README (Linux paragraph, Signed downloads, and a `cosign verify-blob` command), getting-started, the user guide's install section and README-DEVELOPER no longer say the Linux packages are unsigned. CS-GAP-022 is now "No APT repository for Linux" (same ID; the signing half is done, `apt upgrade` still does not update the app).
- **Guarded by:** `check_release_notes.py`, `TestDocumentedActionRefsNameThisVersion`, the release guard tests, and the post-release smoke job `linux-signatures`, which verifies each Linux file.
- **Not done:** the tag. Homebrew and Scoop update only after the tag; the Homebrew smoke runs for the first time on a stable release with the self-check.

## 2026-12-12 — Proposal for pictures in the user guide; script for the outside read of the documents

- **Added:** `docs/enhancements/2026-12-12-pictures-in-the-user-guide.md` (Proposed: ten of the existing `docs/images/` pictures shown in the in-app guide, dark or light by theme, one source, a sync script and guard tests; B-013) and `docs/process/outside-docs-read.md` (the script and form for a reader who has not built the app: install, a first check, check their own API, run it in CI; 1.0 criterion 8).
- **Guarded by:** the Markdown link test covers the new links.
- **Not done:** nothing is built; the proposal waits for the owner's answers to its four open decisions, and the outside read waits for a reader.

## 2026-12-12 — Pictures in the user guide (B-013)

- **Changed:** the in-app user guide shows nine pictures from `docs/images/` (Requests page, Workspace page, response panel, a scenario that passed, Contracts overview, quality signals, Check Conformance, CLI Command Builder, Settings). `HelpPanel.tsx` has an `img` handler (`helpPicture`) and a `theme` prop from `App.tsx`; it loads `public/help/NAME-dark.png` or `-light.png` for the app's theme and shows any other picture as written. `scripts/sync_help_images.py` copies the pictures the guide names (`--check` to verify). The mock bridge can take a guide text (`bridge.userGuide`) for browser tests.
- **Guarded by:** `TestGuidePicturesExistInBothThemesAndAreCopiedIntoTheApp` (alt text, both themes, identical copies, no unused copy), unit tests of `helpPicture` and of the rendered picture in both themes, a browser test that a picture loads in both themes and fits the panel, and the Markdown link test (the path also works on GitHub).
- **Found:** a recapture of all screenshots on a Mac changed every file but not a single screen: the existing set was captured on Windows and the fonts differ. The recapture was discarded; capture on Windows (`README-DEVELOPER.md`).
- **Not done:** pictures for other sections (environments, import); the Download button still saves text only; a light version of `08-scenario-editor`. The guide's pictures reach users with the next release (changelog entry at release time, about 1.7 MB more in the app).

## 2026-12-12 — v0.28.10 prepared

- **Changed:** `help/changelog.md` has a `0.28.10` entry (pictures in the user guide); the user guide and `wails.json` name 0.28.10; every `uses:` reference names `v0.28.10`. Nothing else changed since v0.28.9 (the proposal and script documents are not part of the app).
- **Guarded by:** `check_release_notes.py`, `TestDocumentedActionRefsNameThisVersion`, the guide-pictures test, the release guard tests, and the post-release smoke jobs.
- **Not done:** the tag.

## 2026-12-17 — Agent Readiness, slice 1: `clrsig agent-readiness` (experimental)

- **Changed:** new package `packages/core/agentready` reads a parsed spec (`openapi.Spec.Document()` is new) and reports findings per operation: ten checks `CS-AGENT-001` to `CS-AGENT-010` (generic operationId, missing summary or useful description, parameter without description or type, free-form object input, and four heuristic notes: page size without a maximum, loose identifier, deep nesting, operations that look alike). The verdict is not ready, needs work, or ready as far as a spec can show. New command `clrsig agent-readiness <spec>` with `--format text|json`, `--output`, `--fail-on failure|warning`; it reads the spec only (no request, no language model). A missing `operationId` stays CS-SPEC-001. Proposal: `docs/enhancements/2026-12-17-agent-readiness.md` (slice 1; status In progress).
- **Guarded by:** `packages/core/agentready` tests (a faulty and a clean fixture, exact findings by ID, operation and place; heuristic findings are notes; deterministic output), `apps/cli/agentreadiness_test.go` (a server named in the spec gets no request, exit codes, JSON keys), `TestListAndCatalogDocumentAgree` (the ten rows in `what-we-check.md`), `TestDetailedGuideCoversEveryCommandAndFlag` and the guide examples in `examples/server`, `TestSurface` (the new command is in `surface.json`).
- **Not done:** the other formats (markdown, html, sarif, junit, github), `--baseline` and `--operation`; output, safety and authentication checks and the safety classes (slice 2); the desktop panel and the website and course pages (slice 3 and the pages plan). The JSON report has no shape snapshot and is not in the 1.x promise while the command is experimental.
- **Behaviour change or risk:** none for existing commands. New checks start at warning or note. Rules are untuned: they need a run over real specs before the first release that carries them.

## 2026-12-17 — Agent Readiness slice 1: rules tuned on real specs

- **Changed:** the ten rules were run over the Petstore, Twilio (197 operations) and Stripe (612 operations) specs from their public repositories, and over the sandbox, failure-catalog and example specs. Changes from what that showed: an object that allows no property (`additionalProperties: false`) is no longer "free-form" (Stripe sends one for every `GET`: 298 false findings); a limit written in a parameter's description ("between 1 and 100") is not reported as a missing maximum; operations look alike only when summary and description are both the same; nesting is flagged past five levels, not four (Stripe's form bodies nest five); path parameters moved out of CS-AGENT-004 into a new note, CS-AGENT-011, and are skipped when the path names them (`/accounts/{account}`). On Stripe the findings fell from 1,100+ to about 250, and the 69% rate of CS-AGENT-004 to 1%.
- **Guarded by:** one test per change in `packages/core/agentready` (a case the rule must leave alone and one it must still catch).
- **Found:** the first commit of slice 1 added a row for `agent-readiness` to the exit-code table of `reference.md`, which `TestExitCodeTableMatchesTheTest` treats as a promise to scripts; the test failed in that commit. The row is removed: the exit codes of an experimental command are on its guide page only.
- **Not done:** the GitHub REST description and the OpenAI spec could not be read at all: the spec parser refuses their regular expressions (`(?<![\s\S])`, a lookbehind that Go's `regexp` does not support), so every command that loads a spec refuses them. That is the existing loader's behaviour, not this feature's, and is worth its own look. Thresholds beyond these three specs are still untuned.

## 2026-12-17 — Workspace page: fewer borders, more open space

- **Changed:** the Workspace page's sections have no outer border or heading underline (a white card on the page background is enough in the light theme); more space between and inside them; Needs attention is hidden when nothing needs attention, on the page and in the sidebar; an empty Specs or Last results is one muted line, not a card; the page's Contents card is gone (the sidebar has it); the two columns are equal, so Spec Conformance, Project File and Environment share one width. Buttons keep their borders.
- **Guarded by:** the component tests of `WorkspaceTab` and `WorkspaceSidebarPanel` (hidden when empty, one-line empty sections, no repeated contents) and `workspace.spec.ts`.
- **Not done:** the other screens (the owner wants the same treatment everywhere, to be done screen by screen); the dark theme not looked at (the card colour is only slightly lighter than its background there); the picture `17-workspace-page` in the user guide shows the old layout until it is recaptured on Windows.

## 2026-12-17 — Borderless, open layout on the pages of the desktop app

- **Changed:** the Check Conformance, CLI Command Builder, Contracts, Spec Report, Runner, Request and Response pages and the scenario editor lose their section borders, header underlines and coloured status borders; sections use the new `--color-section` colour (white in the light theme, a lifted grey in the dark one) and more space; status boxes keep a tint. `FindingView` has no border (it is also used in scenario results). The Workspace page's outer padding is 24px, not 32px: at 32px the Check Conformance button was 2% outside the viewport at 900 x 600, which `workspace.spec.ts` checks (the first Workspace restyle, `1d7e37e`, was pushed with that test failing).
- **Guarded by:** the Vitest suite (1,822) and every Playwright frontend spec except the screenshot ones (221).
- **Not done:** dialogs (Settings, Environment editor, Help, API Sandbox, template gallery), the shared frame (sidebars, menu bar, tab bar, activity rail) and the Workspace sidebar lists keep their lines; not looked at on screen in either theme; the in-app guide pictures show the old layout until recaptured on Windows. A Playwright run that matches `screenshots-*.spec.ts` rewrites `docs/images` and `public/tips`: run the specs by name with `$`, and revert any PNG.

## 2026-12-17 — Borderless frame: menu bar, toolbar, rail, sidebars, tab bar

- **Changed:** the frame of the desktop app has no dividing lines: the menu bar, toolbar, activity rail and sidebar column use the new `--color-chrome` colour (white in the light theme; 0.165 lightness in the dark one, against 0.098 for the page); the tab bar has no underline and its active tab takes the page colour; the header and toolbar underlines and the red notice borders of the sidebar panels (Workspace, Scenarios, Coverage, Explorer) are gone; the Check Conformance sidebar's last-result box is a tinted box. Menus and popups keep their borders, and so do the separators between list rows, between the rail's icon groups, and the accent edge of a selected item.
- **Guarded by:** the Vitest suite (1,822) and every Playwright frontend spec except the screenshot ones (221).
- **Not done:** dialogs keep their borders; not looked at on screen in either theme (the dark `--color-chrome` is the value to change if the frame blends into the page); the in-app guide pictures show the old frame until recaptured on Windows.

## 2026-12-17 — Borderless dialogs; the activity rail has its own shade

- **Changed:** the dialogs (Confirm, About, Tips, Start from a spec, Bundle and Workspace import, Import report, Scenario YAML, Scenario stats, Template gallery, Settings, Environment editor, Help, API Sandbox, Quick open, Response timing) lose their outer border and the lines under headers and above footers; they use `--color-section` and a shadow. Inner boxes, chips and notices lose their borders (tint or page colour instead). The activity rail has its own shade (`--color-rail`), darker than the sidebar (`--color-chrome`, lifted from 0.165 to 0.19 in the dark theme), because the two could not be told apart once the line between them was gone; the selected rail icon takes the sidebar colour.
- **Kept:** borders on controls (buttons, inputs, selects), dropdown menus and popups, table lines and picture borders in Help text.
- **Guarded by:** the Vitest suite (1,822) and every Playwright frontend spec except the screenshot ones (221).
- **Not done:** not looked at on screen in either theme (`--color-rail` and `--color-chrome` in `index.css` are the values to tune); the in-app guide pictures show the old dialogs until recaptured on Windows.

## 2026-12-17 — Agent Readiness slice 2a: output and safety rules, safety classes

- **Changed:** `CS-AGENT-012..022` in `packages/core/agentready` (rules in `rules_output_safety.go`), registered in `checks.All()` and `what-we-check.md`: no error response (warning), date without a format, list without paging, destructive without its effect described, file transfer, bulk operation, POST without idempotency information, `202` without a status route (notes), an address input (warning), a data change without security, and a method that contradicts its body or status (failures). Each operation has a safety class (read-only, changes data, destructive, cannot tell) and `NeedsReview` for the last two; the text report has a `Safety:` line and the JSON has `safetyClass` and `needsReview` per operation. Verdict: a failure now means *not ready*.
- **Tuned on the Petstore, Twilio and Stripe specs:** a first version took 49,276 findings on Stripe (a date-name pattern that matched `format` and `update`, and the same property reported once per operation) and ran past two minutes (every route through shared schemas was walked); now a schema is visited once, the same property is reported once with a count of the others, and Stripe gives 13 of that finding and runs in seconds. A `GET` body that allows no property is not a finding (Stripe writes one on every `GET`).
- **Guarded by:** `TestRiskySpecGivesExactlyTheExpectedFindings`, the safety class, public-on-purpose and global-security tests, the verdict test with one spec per verdict, the catalog tests, and a CLI test of the `Safety:` line and the JSON fields. The "clean" fixtures and `agent-good.yaml` now document an error response.
- **Not done:** the other report formats and `--baseline` (slice 2b); the desktop panel (slice 3); "error structures differ", "several actions in one operation" and "security differs within a resource" rules; heuristic notes are noisy on big specs (Stripe: 290 for POST without idempotency information), they do not change the verdict. Experimental, unreleased.

## 2026-12-17 — Agent Readiness slice 2b: report formats and baseline

- **Changed:** `clrsig agent-readiness --format` takes markdown, html, junit, github and sarif besides text and json (`packages/core/reporting/agent_report.go`, which reuses the HTML and Markdown renderer of the other reports; SARIF 2.1.0 is written as plain JSON, no new dependency). `--baseline` accepts the findings recorded in a file and counts only new ones; `--write-baseline` records the current findings (YAML or JSON by extension, written atomically through a temporary file, no timestamp so an unchanged baseline is byte-identical) and exits 0. The baseline is in `packages/core/agentready/baseline.go`: a finding is named by check, operation and part of the operation, so moving an operation in the file does not bring it back. With a baseline the report holds only the new findings, says how many were accepted, and the verdict says "(new findings only)"; entries that no longer match a finding are reported on the error output. The JSON report has `baselined` and `acceptedByBaseline`.
- **Guarded by:** core tests of the baseline (accepts only what it records, entries that no longer match, a moved operation, round trip in both formats, strict reading), reporting tests of each format (SARIF structure, rule list sorted, levels and locations; GitHub commands; JUnit failures; HTML and Markdown content; a credential in evidence is redacted), CLI tests of every format, the baseline flow and its errors, the guide test for the new flags, and the surface snapshot.
- **Not done:** the desktop panel and Download (slice 3); `--operation`; a project file entry for a default baseline; the website and learning pages. Experimental, unreleased.

## 2026-12-17 — Agent Readiness slice 3: the page in the desktop app

- **Changed:** an **Agent Readiness** page: `AgentReadiness` and `ExportAgentReadiness` in `apps/desktop/wails/agent_readiness.go` (one call to `agentready.Analyze`, the exports through `reporting.AgentHTML` and `AgentMarkdown`, so the page, the downloads and `clrsig agent-readiness` show one report), `AgentReadinessTab` and its sidebar list in the frontend, an icon in the rail below Contracts, set apart by a line (apart from the two purposes), tab kind `agentreadiness`, and `agentreadiness` among the sections of the left bar a user may hide (`domain.LeftBarSections`; the Contract Validation and Spec Conformance buttons hide it). `ConformanceService.readSource` now holds what `inspect` did to read a spec (workspace file, Browse, address, scenario spec), shared by the Spec Report and this page. The generated `wailsjs` bindings are updated.
- **Guarded by:** a Go test on the service (the page counts and verdict equal the command's, 100 items of a check on the page and all in the download, no request to the server named in the spec, files outside the workspace refused, a spec that does not load points to the Spec Report), Vitest for the page and its sidebar, the rail test (Agent Readiness is last in the Activity nav, after a separator), and a Playwright path (open it from the rail, choose a spec, see the verdict, the safety classes and a check).
- **Not done:** a link from the Spec Report or Check Conformance pages; Download as JSON or SARIF in the app; a picture in the user guide (to be captured on Windows); the website and learning pages. The look has not been seen on screen in either theme. Experimental, unreleased.

## 2026-12-17 — Rail order, and the Spec Report and Agent Readiness pages read when asked

- **Changed:** the Activity Rail lists Workspace, then Requests, Scenarios, Check Conformance and Contracts, then Spec Report, then Agent Readiness, each of the last two set apart by a line (Spec Report was between Check Conformance and Contracts); the left-bar settings and `domain.LeftBarSections` follow that order. On the **Spec Report** and **Agent Readiness** pages choosing a spec (in the list, in the sidebar, or with Browse…) reads nothing: the button (**Show report**, **Check readiness**) reads the address typed, else the chosen workspace spec; choosing or typing again takes the shown report away, as it is no longer about what is chosen. The links from other pages (the Spec report link on Check Conformance and on a scenario) still read at once, as they are an explicit ask.
- **Behaviour change:** before, choosing a workspace spec on the Spec Report page, or clicking one in its sidebar, read it at once, and Browse… did too. That is a change to a released page (0.28.5).
- **Guarded by:** Vitest for both pages (nothing is read until the button, the sidebar only chooses, a new choice takes the report away), the rail test (order and separators) and the Playwright paths.
- **Not done:** not seen on screen; the user guide pictures of the rail show the old order until recaptured on Windows.


## 2026-12-18 — Agent Readiness: website pages, failure-catalog specs and course track (other repositories)

- **Changed (no code in this repository):**
  - `api-workbench-web`: an `/agent-readiness/` area: a landing page, "Agent Readiness vs MCP readiness", "How to read a report", "Agent Readiness in CI", and one page for each of `CS-AGENT-001..022` (collection `agentRules`, template, list), each with a sample report from the real command. `npm run agent:check` compares the pages with the Agent Readiness part of `what-we-check.md` (title, severity, detection) and enforces the headings, the version token, "experimental" and the wording rules; it runs first in `npm run build`, and is skipped for the catalog comparison when the hosted build has only that repository. `npm run agent:record` re-records the samples. The plan is `docs/agent-readiness-pages-plan.md` there.
  - `api-workbench-failure-catalog`: `agent-readiness/`, a faulty and a fixed spec for each check, with `check.sh`.
  - `clrsig-project-notes`: `course-agent-readiness/` (six chapters, two labs, a verification log) and decision D-013.
- **Found by running a spec for every check:** two page texts were wrong and were corrected: `CS-AGENT-011` is not reported when the path already names the parameter, and `CS-AGENT-021` looks for the word "idempotent" or "idempotency", not for "safe".
- **Guarded by:** `agent:check` in the web build; `check.sh` in the failure catalog (a faulty spec raises its own check, a fixed one does not). The catalog's CI workflow runs against the released clrsig, which has no `agent-readiness`, so it does not run `check.sh`.
- **Not done:** the pages are not live (the site goes live only when the fork is synced, and this feature is unreleased); the nav link and the home teaser wait for the release; the samples and the verification log are recorded with an unreleased build and must be re-recorded at the release (`npm run agent:record -- --bin ... --version ...`); the app picture page needs a Windows capture; the pages have not been seen in a browser; no Learn-style cards or videos. The CLI wording quoted in samples and labs will change if a check is reworded.

## 2026-12-18 — Prepared v0.29.0-rc.1 (Agent Readiness)

- **Changed:** version 0.29.0-rc.1 (a pre-release; the documented Action references keep naming 0.28.10) in `help/changelog.md` (the Agent Readiness notes moved there from `release-process.md`), the user guide header and its `uses:` references, `wails.json` and the documented Action references; the user guide calls the Agent Readiness page "from 0.29.0". Not changed: `packages/core/conformance/baseline_unanswered_test.go`. The local `gofmt` (Go 1.27) wants it formatted differently, so the local formatting gate fails on it, but CI uses Go 1.26 and passes the file as it is; formatting it locally made CI fail, so that change was reverted. Run the formatting check with the CI Go version.
- **Checked:** `scripts/test_changed.py --all` passes (Go, frontend, browser, document and script tests), and `check_release_notes.py v0.29.0-rc.1`. Not run: the screenshot tests, the macOS workflow, the visual checks (2c), recapturing pictures on Windows.
- **Not done:** the screenshot tests, the macOS workflow run before the tag, the visual checks (2c) and the Windows picture recapture were skipped for this pre-release (the release workflow runs the macOS tests again); the website (version, nav link, home teaser, re-recorded samples) and the fork sync wait for the final 0.29.0. The two failure-level checks (CS-AGENT-015, 016) were kept as failures: the first-minor-release warning rule is read as applying to checks in existing commands, not to a new experimental command; decided by the owner on 2026-12-18: they stay failures.

## 2026-12-18 — Release v0.29.0 (Agent Readiness)

- **Changed:** the final release after `v0.29.0-rc.1` (same code; the release workflow, the smoke tests and the released macOS CLI were checked on the pre-release). `help/changelog.md` has a `0.29.0` entry above the pre-release's, the user guide names 0.29.0, and the documented `uses:` references name v0.29.0 again.
- **Checked:** `check_release_notes.py v0.29.0`, `TestDocumentedActionRefsNameThisVersion`; the full test run and CI before the tag.
- **Not done:** the user guide, README and website pictures still show the old rail order and look (they must be recaptured on Windows; a patch release will carry them with a picture of the Agent Readiness page); the visual checks on the real desktop app (only the browser rendering with the mock bridge was looked at). The website version, nav link, home teaser and re-recorded samples follow the release, then the fork sync.

## 2026-12-18 — v0.29.0 released; the Agent Readiness website is live

- **Done:** v0.29.0 was tagged on `a31aabd` after CI and the vulnerability scan passed; the release workflow and all post-release smoke jobs passed (the three macOS smoke jobs waited about 20 minutes for a runner); the Homebrew formula and Scoop manifest moved to 0.29.0. The website (`api-workbench-web` `3b6323f`) was synced to the deploy fork and checked live: the Agent Readiness pages, the home teaser and the 0.29.0 version references return the new content. Pictures recaptured on Windows (`0407223`) are in the user guide, the README set and the website; the 22 check-page samples and the course outputs were re-checked against the released binary and are identical to the pre-release.
- **Website beyond Agent Readiness:** the version references there had stayed at 0.28.8 through 0.28.9 and 0.28.10; they now name 0.29.0, with an upgrade note (Agent Readiness, the Spec Report button, Sigstore-signed Linux downloads). `action.yml` is unchanged since 0.28.8.
- **Not done:** the real desktop app was not opened (the browser rendering with the mock bridge was looked at, and the smoke test starts the app with `--self-check`); the live site was checked by address and text, not in a browser; Learn-style cards and videos for Agent Readiness are on hold; no ACP or A2A checks (ACP is merging into A2A; not planned). Old releases were kept on purpose: people may pin them.

## 2026-12-18 — Agent Readiness cards: pilot of five (website)

- **Done (website repo, `api-workbench-web`):** five Learn-style cards for Agent Readiness (AR-001 to AR-005, for CS-AGENT-001, 004, 012, 015, 017) in their own collection, with pages under `/agent-readiness/learn/`, a glossary, a series brief and the NotebookLM export (`npm run agent:export`). `npm run agent:check` checks them (layout, check ID against the catalog, link to the check page, "illustration, not a reported incident", version tokens, wording rules); `npm run agent:record` writes the output blocks from the real command. Each check page that has a card links to it. Proposal: `docs/proposals/2026-12-18-agent-readiness-learn-cards.md` in that repo (pilot chosen by the owner).
- **Why a pilot:** the 22 check pages already hold the problem, the report and the fix; a card adds the story and the view for a developer, a manager and DevOps. There is no user feedback on Agent Readiness yet, so 22 cards and videos would be early.
- **Not done:** the other 17 cards; every video. The pilot video (AR-001) is the owner's, by the recipe in `docs/learn-videos.md` in the website repo. Learn is untouched.
- **Risk:** the stories are illustrations; if the wording of a card drifts toward "an API failed because of this", the checker only catches the fixed sentence and the forbidden words, not the meaning.

## 2026-12-18 — Agent Readiness: cards for all 22 checks, Learn menu entry, shorter footer (website)

- **Done (website repo):** at the owner's request the pilot of five cards became cards for **all 22 checks** (AR-001 to AR-022), each with its video brief; the glossary and the NotebookLM export cover them. A menu entry "Agent Readiness cards" is under Learn (and in the footer). The footer is about half as high (tighter spacing, Product in two columns, one row of columns at desktop width: 302 px instead of 655 at 1280). The video instructions in `docs/learn-videos.md` cover every card.
- **Why it differs from the proposal's advice:** the proposal recommended a pilot of five and waiting for the first video; the owner decided otherwise the same day. The proposal keeps its recommendation as written and notes the change.
- **Not done:** every video (the owner's, later; AR-001 first as a pilot). The checker verifies the fixed illustration sentence, the layout, the catalog titles, the output block and the wording rules; it cannot judge whether a story is fair, so the 17 new stories (illustrations, written from each check page) are worth one reader's pass.
- **Risk:** 22 cards are 22 more pages for a feature with no user feedback yet; D-014's review of page views still applies.

## 2026-12-18 — Agent Readiness LLM probe: proposal, and the phase 0 kit

- **Done:** a proposal (`docs/enhancements/2026-12-18-agent-readiness-llm-probe.md`), criticised first. The owner decided that **only phase 0 goes ahead**, as a hand-run experiment in a chat screen (no key, no API). The kit is in `api-workbench-failure-catalog/agent-readiness/probe/`: one 14-operation ticket spec in eight variants (GOOD, POOR and six single-defect ones), 14 tasks, prompts to paste, the tool lists to upload, a scorer (`score.py`) with a self-test, a cross-check with `clrsig agent-readiness` (each variant raises the intended checks), and a stop rule (GOOD against POOR: 15 points or more is a signal, under 10 is a stop).
- **Not done:** no model has been run; the owner runs it and records the result in the proposal's decision log. Nothing in `clrsig`, the desktop app or the website changed. The public text "no language model" stays true. Phases 1 to 4 (prompt export, a provider package with key handling, desktop, a native Anthropic adapter) are not planned.
- **Risk:** a ceiling effect (strong models may score near 100% on both GOOD and POOR with 14 tools); the README says how to read that and that a larger tool list is a deliberate choice.

## 2026-12-18 — Agent Readiness demo from a local server: README only; the sandbox option is parked

- **Done:** `api-workbench-failure-catalog/agent-readiness/probe/README.md` shows how to serve the probe kit's specs with `python3 -m http.server` and run `clrsig agent-readiness` on the addresses: GOOD is "ready as far as a spec can show" (exit 0), POOR is "needs work" (50 warnings, exit 1 with `--fail-on warning`; exit 0 at the default `--fail-on failure`, as it has no failure-level finding). `clrsig agent-readiness` reads a spec from a URL (verified with v0.29.0).
- **Not done (option, parked):** serving an Agent Readiness pair from `api-workbench-sandbox` (for example `/agent-ready/openapi.yaml` and `/agent-poor/openapi.yaml`). It would change the sandbox invariant "three API families", add expectations and tests, move the sandbox's clrsig pin from 0.28.6 to 0.29.0 or later (re-verifying every existing expectation and the Learn outputs), and need a new Docker image. A failing demo at the default setting also needs one failure-level defect in the poor spec (a write without security, or a GET with a body). Do it as its own proposal when the course or the website needs a live URL.

## 2026-12-18 — Agent Readiness targets in the sandbox (owner chose option 2)

- **Done (`api-workbench-sandbox`, commit `dd89a30`):** two spec-only targets in the same process: `/agent-ready/openapi.yaml` (the probe kit's good ticket spec: "ready as far as a spec can show", 5 notes, exit 0) and `/agent-poor/openapi.yaml` (the poor spec plus one deliberate failure-level defect, a GET that declares a request body, CS-AGENT-016: "not ready", 1 failure, 51 warnings, 15 notes, exit 1 at the default `--fail-on`). Each has `/health` and `/openapi.yaml` only. The specs are hand-written YAML in `specs/agent-readiness/`, converted from the probe's JSON; `clrsig` gives the same findings for the YAML and the JSON. Expectations: `expectations/agent-readiness.yaml` (exact findings per check and level, verdict, exit at each `--fail-on`, read from the served address and from the file). A runner branch in `scripts/check_expectations.py`, 9 new pytest tests (777 pass), a CI step and readiness polling for the two paths. A changed expectation is detected (tried with a wrong count).
- **Decisions:** the sandbox invariant "three families" stays; invariant 11 names the targets as spec-only, not families (no operation, store, reset or `__admin` route; the specs' operations answer 404). The pin stays at v0.28.6 for every existing expectation; only the new file needs v0.29.0 or later, and CI downloads that release for one step. This avoids re-verifying every existing expectation and the Learn outputs, which the parked option had counted as the main cost.
- **Not verified:** the Docker image (no Docker on this machine); the CI run (`workflow_dispatch`, started after the push) is the check. Not deployed anywhere; Cloud Run is still a later target.
- **Risk:** two files named `poor` exist (the probe's `p2-poor.json` stays unchanged for the experiment; the sandbox's has the extra defect), documented in both READMEs.

## 2026-12-18 — Sandbox showcase guide (step by step)

- **Done (`api-workbench-sandbox`, commit `fc29151`):** `docs/showcase.md`, a seven-step demo script: start the server; an API that matches its spec; one that breaks it (Spec Conformance); a scenario without a spec and a spec-against-spec diff with impact (Contract Validation); the Agent Readiness pair (experimental, separate); the pinned expectations. Every command was run with clrsig v0.29.0 and the quoted results are from those runs. The README and the problems guide point to it.
- **Not done:** no video or website page uses it yet; it is written for a person at a terminal. The Docker route in step 1 was not run here (no Docker on this machine).

## 2026-12-18 — Website: "Try it on a practice server" page, and the walkthrough video instructions

- **Done (`api-workbench-web`, commit `2457dc6`; fork synced, live):** a page `/try-it/` that condenses the sandbox showcase into seven steps with the verified commands, a Learn menu entry (also in the footer), and instructions for one screen-recorded walkthrough video in `docs/learn-videos.md` (the owner records it later). Wording keeps the two purposes by name and says without a spec only the scenario's assertions are checked; Agent Readiness is marked experimental and spec-only.
- **Not done:** the video; the page is not linked from the home page. The page repeats commands from `docs/showcase.md` in the sandbox, so a change to a command must be made in both.

## 2026-12-18 — Website: the CLI guide under Learn (copied from this repo's guide)

- **Done (`api-workbench-web`, commit `0deb769`; fork synced, live):** the existing command-line guide (`docs/guides/cli/`, `ci-integration.md`, `authed-conform.md`: 28 pages) is published at `/learn/cli/` with a menu entry "CLI guide" under Learn. This repository stays the source. `npm run cli:sync` in the website repo copies the pages, adds front matter and rewrites links (links into the help files and example files go to this repository at the released tag); `npm run cli:check` runs first in the website build (links, wording rules, same page set as the source). Proposal in the website repo: `docs/proposals/2026-12-18-cli-guide-on-the-website.md`. Chosen by the owner over writing a new guide or generating pages from `--help`.
- **What it asks of this repo:** a change to a guide page here reaches the site only after `npm run cli:sync` and a push there. Do the sync at each release. The guides keep their relative links to the help files; do not change the file layout without updating the sync script.
- **Not done:** the sync is manual (nothing reminds us when this guide changes); the pages are as good as the source (not re-read for this change); the guide describes the released version named on each page, with no older versions.

## 2026-12-18 — CLI guide: accuracy check, release-process step, links from Agent Readiness

- **Accuracy check of the published CLI guide (v0.29.0):** every flag in `clrsig <command> --help` is documented on its page and none is documented that the command lacks (15 commands, subcommands included; the three flags found in a page that are not the command's own are `--env` and `--spec` of `run`, and the MCP Inspector's `--protocol-era`). The 86 `run:`/`output` examples in the pages are executed by `examples/server/cli_guide_test.go` and pass. About 25 exit codes of the table in `reference.md` were spot-checked against the binary and agree. No correction was needed. Not done: the prose was not re-read line by line.
- **Release process:** `docs/process/release-process.md` section 4 has a new part "The website": the version file, `npm run cli:sync`, `agent:record`, the build, the fork sync and the live check, so the published guide does not fall behind (commit `83f6df2`).
- **Website (`api-workbench-web`):** the Agent Readiness pages that show the command (the landing page, "reading a report", CI, "vs MCP readiness") and the footer of the 22 check pages now link to the `clrsig agent-readiness` page of the CLI guide. Live after the fork sync.

## 2026-12-18 — Animated product map (learning aid)

- **Done:** `docs/product/product-map.html`, one self-contained HTML file (no dependencies, no network) that opens in any browser: a mind map of the product (the two purposes, Agent Readiness, the ways to use it, the Go core, the sibling repos, the learning pages) with a guided tour of 27 stops, the `clrsig conform` flow as a chain of five bubbles, arrows from parent to child, and links from each bubble to the website pages, the CLI guide and the code folders on GitHub. Made for the learning phase (owner: "we need to know the product in and out"). Checked in a browser: clicks, Next, Back, arrow keys, narrow and wide windows, no console errors, no sideways scroll.
- **Not done:** the text comes from the docs and a listing of `packages/core`, not from reading the code; the page says so. The next step is to check each bubble against the code and add file paths. It is a copy of nothing else, so it needs editing by hand when the product changes. Three of the linked repositories are private (website, project notes, enterprise).

## 2026-12-18: product map, Spec Conformance branch checked against the code

**What changed.** Each bubble of the Spec Conformance branch of `docs/product/product-map.html` (negative probes, `clrsig conform` and its five steps, coverage) was read against `apps/cli/conform.go`, `packages/core/application/conform.go`, `packages/core/openapi` (`bodystub.go`, `probe.go`, `swagger2.go`), `packages/core/conformance`, `packages/core/checks` and `packages/core/coverage`, and run against the v0.29.0 binary where a claim could be run. Three claims were wrong and are corrected: step 2 said values come from "examples, enums, formats" (formats are not used; it is example, else default, else first enum value, otherwise a `{{name}}` placeholder filled from the environment file or an override, and an operation with an unfilled one is not sent); step 5 said reports include SARIF (SARIF is `agent-readiness` only; `conform` writes text, JSON, JUnit, HTML, Markdown and GitHub annotations); the probe bubble said "no password" (the probes are a required field or parameter left out, a wrong field type, and missing credentials). Step 5 now also says exit 1 covers an operation that could not be checked. The page's footnote says which branch is verified.

**What guards it.** Nothing automated; the map is a hand-written HTML file.

**Not done.** The other branches (Contract Validation, Agent Readiness, interfaces, the core, repositories, docs) are not checked yet. The copy of the map in the private design artifact still has the old text.

**Found while checking, not fixed.** `clrsig conform` on a Swagger 2.0 file exits 2 as it should, but the message is "invalid OpenAPI spec: value of openapi must be a non-empty string", which does not say that Swagger 2.0 is not supported. Candidate small fix: detect `swagger: "2.0"` and say so (the `IsSwagger2` helper already exists in `packages/core/openapi/swagger2.go`).

## 2026-12-18: a Swagger 2.0 spec now gets a message that says so

**What changed.** `openapi.ParseBytes` now checks `IsSwagger2` first and returns `ErrSwagger2`: "this is a Swagger 2.0 spec, and Clear Signal reads OpenAPI 3.0 and 3.1. Convert it first ... and use the converted file". Before, `clrsig conform` (and `validate --spec`, `diff`, `impact`, `agent-readiness`, which share the parser) gave "invalid OpenAPI spec: value of openapi must be a non-empty string", which did not say the file was Swagger 2.0. Found while checking the product map (see the entry above).

**What guards it.** `TestParseBytesNamesSwagger2` (YAML and JSON). `go test ./...` passes in `packages/core` and `apps/cli`.

**Behaviour.** Exit code stays 2; only the message changes. Request-stub generation (`generate`, the desktop import) still reads Swagger 2.0 through its own path and is not affected. Not done: the message names two converters but does not run one.

## 2026-12-18: `impact` no longer skips steps that use requestRef; Contract Validation branch of the map checked

**What changed.** Checking the Contract Validation branch of `docs/product/product-map.html` against the code and the binary found a false "safe" in `clrsig impact`: a scenario step written with `requestRef` (a request file) was skipped without a word, so a scenario made of such steps was reported as not affected (exit 0) even when it called a removed endpoint. `impact` now loads those request files first (next to the scenario, then the `requests/` folder beside `scenarios/`, as `run` does) and checks the steps. A file that cannot be loaded gives a warning on stderr and that step is not checked. The map now says scenarios are YAML or JSON files; the other Contract Validation claims (diff levels, no server needed, no spec required) were right.

**What guards it.** `TestImpact_ChecksStepsThatUseRequestRef` (a ref that resolves is reported with exit 1; one that cannot be loaded is named). `go test ./...` passes in `apps/cli`. The limits section of `docs/guides/cli/impact.md` says it.

**Behaviour change.** `impact` can now exit 1 where it exited 0 before, for a project whose scenarios use `requestRef`: that is the fix, not a regression. The workspace `requests/` folder (`run --workspace`) is not searched by `impact`, which has no workspace option. The map footnote now names both verified branches.

## 2026-12-18: product map, Agent Readiness branch checked against the code

**What changed.** The four Agent Readiness bubbles of `docs/product/product-map.html` were read against `packages/core/checks`, `packages/core/agentready`, `packages/core/reporting/agent_report.go` and `apps/cli/agentreadiness.go`, and run with the v0.29.0 binary on a small spec: 22 checks CS-AGENT-001 to 022 (counted in the catalog); verdict words "not ready", "needs work" and "ready as far as a spec can show"; a spec with only warnings exits 0 and exits 1 with `--fail-on warning`; `--write-baseline` records the findings and exits 0 and `--baseline` then shows none of them as new; the report says "The spec was read; nothing was sent". No correction was needed. The footnote of the map now names three verified branches (Spec Conformance, Contract Validation, Agent Readiness).

**Not done.** Interfaces (CLI, desktop app, MCP, GitHub Action), the core packages, the repositories and the docs branch are not checked. The four question names (discoverability, input, output, safety) were confirmed in `agentready.go`, but which check belongs to which question was not compared with the map's wording, which does not state it.

## 2026-12-18: product map: fixed a script error that left the map empty

**What changed.** My correction of the Spec Conformance branch (commit c126d81) put an apostrophe ("the spec's example") inside a single-quoted JavaScript string in `docs/product/product-map.html`. The script stopped at load ("Unexpected identifier 's'"), so the page showed no nodes or edges. The wording is now "the example in the spec". Found when the owner saw an empty map on the unlisted copy on the website. The map was broken from c126d81 until this fix.

**What guards it.** Nothing automated. I checked the page with the script syntax checked by `node --check` and a headless-browser run through all 27 tour stops with no page errors. After editing the text in the map, run both again.

**Not done.** No automated test for the map page.

## 2026-12-18: product map: `?motion=on` keeps the animation when the system asks for reduced motion

**What changed.** The map turns its transitions off when the browser reports `prefers-reduced-motion: reduce` (an accessibility rule I added). On the owner's company laptop that setting is on and cannot be changed, so the map jumped instead of gliding. Opening the map with `?motion=on` after the address now keeps the animation; without it the rule still applies. The unlisted notes page links the map with that option.

**What guards it.** Nothing automated. Checked in a headless browser with reduced motion forced on: without the option the view does not animate, with it the view animates, no page errors.

## 2026-12-18: product map: remaining branches checked; public page on the website

**What changed.** The interfaces, the core and the docs branches of `docs/product/product-map.html` were checked against the code and the binary (command list, the four MCP tools, the GitHub Action's commands, no Wails, Cobra or React in the core, SQLite history, the Learn pages). Three corrections: the CLI list lacked `config`; the GitHub Action runs `run`, `conform`, `diff`, `request` or `validate` (not "the same commands"); and "credentials redacted everywhere" became "masked in reports and history (a secret that nothing marks as one can still slip through)". The footnote now says every branch was checked. A layout fault was also fixed: with six child chips the side panel's rows were squeezed and the "Pages and code" label overlapped them.

The website now serves the map at `/learn/map/` (Learn menu, "Product map"). The website repo copies the map with `npm run map:sync` and drops the three private repositories and the commercial edition from the public copy; `npm run map:check` in the build checks that the script parses and nothing private is in it.

**What guards it.** `map:check` (script syntax, no private words). Headless-browser runs through all 27 stops, no page errors, no panel overlap at 1366x900 and 1280x640.

**Not done.** No automated test for the map's behaviour in the app repo; the copy is not synced automatically at release (it is in the website's `CLAUDE.md`). The map's text will drift as the product changes.


## 2026-12-25: calm interface: proposal accepted, element audit, backlog reviewed

**What changed.** Documents only; no app code. A design proposal for a calmer interface ([2026-12-25-calm-interface.md](../enhancements/2026-12-25-calm-interface.md)): one headline and one main action per screen, details one step away in a detail panel, a Tools entry on the rail, the Workspace page without a side panel, light theme reviewed first, base text 13 to 14 px, and one look per kind of element. Devin's review is in the file; the owner accepted the direction on 2026-12-25 after a static mock-up (kept outside the repository). A companion [element audit](../enhancements/2026-12-25-calm-interface-element-audit.md) measured the dark and light tokens: in dark a field is the same lightness as the page (1.00:1), a field edge is 1.51:1 and a button fill 1.06:1, against the 3:1 that WCAG asks for; one fill (`bg-muted`) is used 198 times for different kinds of element.

**Backlog review.** B-199, B-200, B-201 and B-202 were folded into the proposal's phases; B-190, B-034, B-015, B-017, B-091, B-168, B-192 and B-033 got a dated note where the new look touches them; B-207 was ticked (the Linux packages are assets of the published v0.24.0 release). New items B-230 to B-234 are the phases. The decision logs of the 2026-11-21 rail proposal and the 2026-12-02 left-bar proposal say what the new proposal replaces.

**What guards it.** Nothing yet: the contrast numbers come from the tokens, not from a screen. Phase 1a is to extend `light-contrast.spec.ts` to fields, buttons and focus rings in both themes, and to fail when two kinds of element share a style.

**Not done.** No code, no setting changes, no push. Open owner decisions: whether the new-user test runs on today's app first (proposal decision 9, proposed), and whether the name "Workspace" stays (proposed: yes). The new-user test itself is not run.

## 2026-12-25: calm interface, phase 1a (B-230): visible layers, inset fields, one accent, 14 px

**What changed.** The look only; no behaviour, file format or core logic changed. (1) **Surfaces**: the order is now rail, side panel, stage, card, darkest to lightest in dark (before, the stage was the darkest surface and the navigation was lifted above the work). In light the stage is white and the side panel and rail are tinted. (2) **Fields are inset**: dark field edge 4.4:1 on the stage and light 3.9:1 (before 1.5:1 and 2.45:1; WCAG asks 3:1). (3) **Buttons are raised**: a lighter fill and, for the 13 secondary buttons that used the shared pattern, a visible edge (`--color-button-border`). (4) **Type**: the 283 fixed 9, 10 and 11 px sizes in 57 files became `text-label` and `text-caption`, which follow the font-size setting and never go under 11 and 12 px; the default font size is 14 (`DefaultSettings`, the frontend fallbacks, the CSS fallback; saved settings keep their value). (5) **One accent for the rail**: the five per-icon colours are gone; the lit icon uses `--color-accent-text`. (6) **Text tokens**: `--color-accent-text` and `--color-destructive-text` (a step lighter in dark), because the fill colours carry white text and the lighter surfaces would otherwise make them too pale as text. Two faded classes (`text-amber-400/60`, `text-red-400/80`) became solid. (7) The dark colours of POST, DELETE, HEAD and other methods are lighter in `packages/core/httpmethod/colors.json` (shared with the HTML reports); the light colours are unchanged. (8) The landing page rows tighten in a short window, and `narrow-window.spec.ts` now checks "one line", not 32 px.

**What guards it.** `light-contrast.spec.ts`: every text colour class on every background in both themes (it caught the accent, destructive and method colours above), and a new test for the field edge (3:1), button fill, layer steps and border in both themes. `ActivityRail.test.tsx` now asserts one accent. The whole browser suite (268) and the 1829 unit tests pass.

**Not done in phase 1a.** One named style per kind of element (`buttonCls`, `chipCls`, `tagCls`, `badgeCls`, `tabCls`) and the test that fails when two kinds share a style; only the secondary button pattern was given its edge. The 75 uppercase labels were not reduced. The published pictures (`docs/images`, the tip pictures, the user guide) are not regenerated: that happens once, for the release. Long names in the side panel clip a little earlier at 14 px (seen in the Check Conformance "Last result" row); not fixed yet. Dialogs, context menus, toasts and the response toolbar were not audited.

**Behaviour change.** Everyone who has not saved a font size sees 14 px instead of 13, and the whole app looks different. Phases 1b to 4 are not built.

## 2026-12-25: calm interface, phase 1b (B-231), part 1: the Tools entry and the Workspace page without a side panel

**What changed.** (1) **Tools entry.** Spec Report, Agent Readiness and CLI Command Builder are under one **Tools** entry at the bottom of the rail (a menu: arrow keys, Escape, click away; the entry is lit and names the tool while one of its pages is open). A new setting `pinnedTools` (Go `domain.Settings`, cleaned by `CleanPinnedTools`, saved by `SettingsService`) keeps a tool on the bar itself; Settings, Left bar has an **On the bar** box beside each tool. `hiddenSections` is unchanged and wins: a hidden tool is in neither place. No existing settings file needs migrating: nothing is pinned by default, so existing users find the three tools under Tools. (2) **The Workspace page has no side panel** (a deliberate reversal of "every rail icon has a sidebar"). `WorkspaceSidebarPanel`, the page's opening banner (`openSummary`, the dismissal memory) and the scroll-to-card code that only the panel used were deleted. The counts the panel showed (requests, scenarios, specs) moved to one line under the workspace name. The environment choice stays in the status bar.

**What guards it.** `ActivityRail.test.tsx` (the Tools menu, keyboard, pinned, hidden, lit with the tool's name), `SettingsPanel.test.tsx` (pinning), `TestCleanPinnedTools`, `WorkspaceTab.test.tsx` (counts, no banner), and the browser tests `workspace.spec.ts`, `app-shell.spec.ts`, `conformance.spec.ts`, `cli-builder.spec.ts` and `narrow-window.spec.ts`, which reach a tool through the new `openTool` helper. The browser suite (224 without the screenshot specs) and 1826 unit tests pass.

**Not done in phase 1b.** The shared side panel header (title or switch, Run all, `+`, a menu) is not built yet. The published pictures and the tip pictures still show the old rail. The user guide is updated; the website and course notes are not checked.

**Behaviour change.** Everyone sees a Tools entry instead of three tool icons until they pin them. The Workspace page loses its side panel.

## 2026-12-25: calm interface, phase 2 (B-232), part 1: Check Conformance after a run

**What changed.** After a successful run the Check Conformance form folds into one line (spec, environment, address, reads only or reads and writes) with **Change what is checked**; the run button reads **Run again**. A failure is one line in the list (status, operation, first thing wrong, "+N more"); clicking it opens the full explanation (`ProblemCard`: expected, got, where, why, fix, copy as issue) in the right-hand panel above the totals, and **Close** hides it. Blocked and not-answered operations are in the same list, tagged as such. Nothing that was visible is hidden: the verdict, every failing line, the reason counts, the skipped count, the missing-values notice, warnings, and the active environment and write mode (in the folded line) stay on the page. Only the detail text of each failure moved behind a click.

**What guards it.** `ConformanceTab.test.tsx` (fold, Run again repeats the same choices, Change restores the form, one line per failure with its reason, details open on click) and `conformance.spec.ts`.

**Not done.** The same detail panel for the Workspace page and other pages; "Run again" as a second button is not duplicated near the verdict (it is the run row above the results). The generic detail panel component is not extracted yet: it is used once, in this page. The published pictures still show the old page.

**Behaviour change.** The failure cards no longer all show open; the detail of one failure shows at a time.

## 2026-12-25: calm interface, phase 3 (B-233), part 1: the request bar

**What changed.** The request bar had five controls in one row (method, URL, a timeout box, a No redirects tick, Send). The timeout and No redirects now sit under one **Options** button in a small popover (Escape or a click outside closes it). A value that differs from the default is written on the button (`Options 5000 ms · no redirects`), so a closed popover hides nothing that was set. Method, URL and Send stay in the row; the URL keeps the width.

**What guards it.** `RequestEditor.test.tsx` (summary on the button, popover opens and closes, timeout and redirect change callbacks), `request-editor.spec.ts`, `app-shell.spec.ts` (narrow window).

**Not done in phase 3.** Save and a `…` menu in the request header, the response header's hover-only controls, and the unresolved-variable warning review. The pictures of the request page still show the old bar.

## 2026-12-25: calm interface, phase 3 (B-233), part 2: the request header

**What changed.** The request header had five buttons (open file, Save, New, duplicate, code) before the response was even asked for. Save is now a raised button with an edge; the code button stays; **Open request file…**, **New request** (Ctrl+N) and **Duplicate tab** moved into a `…` menu (Escape or a click outside closes it). New request is still one click away on the tab bar's `+`, and Ctrl+N works as before.

**What guards it.** `AppToolbar.test.tsx` (every menu item calls its action and closes the menu; none on scenario and runner tabs) and `tabs.spec.ts`.

**Findings, not done.** The response header has no hover-only controls. The hover-only controls are in the file and scenario tree rows (`WorkspaceFileTree`, `WorkspaceScenarioSection`), the tab close button and a few small rows; they also have context menus, but a keyboard user cannot reach the icons. That is a separate item for phase 4. The unresolved-variable warning under the URL is unchanged on purpose (it is on the never-hidden list).

## 2026-12-25: calm interface, phase 4 (B-234), part 1: hover-only icons reachable by keyboard

**What changed.** Ten places show an icon only while the pointer is over a row (file and folder rows, scenario rows and their step list, the scenario run log, the tab close button, key-value rows, the request history row). Each now also shows it while focus is inside, so a keyboard user who tabs onto the icon sees it. Nothing changes for a pointer user.

**What guards it.** `hoverOnlyControls.test.ts` scans every component and fails if a class list shows an icon on hover without `focus-within:opacity-100`.

**Not done.** The rest of phase 4 (the other pages), the shared side-panel header and the Workspace page's calmer shape.

## 2026-12-25: calm interface, phase 1b (B-231), part 2: one header for the side panels

**What changed.** The Requests and Scenarios panels each had a row of four or five small icons. Each now has its main actions in view and the rest in a shared `…` menu (`PanelMenu`, one component: Escape or a click outside closes it). Requests: **New request** and **Import** stay; New folder, Paste here (workspace root), Refresh file tree and Switch workspace folder are in the menu. Scenarios: **Run all** and **New scenario** stay; New scenario from template, New folder and Refresh scenarios are in the menu. The header's **New request** button shows only when the workspace has files (an empty workspace has its own large button).

**What guards it.** `PanelMenu.test.tsx`, `WorkspacePanelHeader.test.tsx`, `WorkspaceScenarioSection.test.tsx`, `ScenariosPanel.test.tsx`, `WorkspacePanel.test.tsx` and `App.test.tsx` (through the `pickFromMenu` test helper), and the browser suite.

**Not done.** The title row ("Requests / History", "Scenarios / Run Log") is unchanged; the search icon of the original idea was not added (the filter box is already visible). The Contracts, Check Conformance and tool panels have no header actions to fold.

## 2026-12-25: calm interface, phase 2 (B-232), part 2: the Workspace page header

**What changed.** The Workspace page header had three equal buttons: Refresh, Show in file manager and Close workspace. Refresh stays in view; Show in file manager and Close workspace moved into the shared `…` menu (`PanelMenu`), so the one destructive-looking action no longer sits beside a harmless one. The page's order and content are unchanged: the questions card, Needs attention, Specs, Last results, Project file and Environment all stay on the page (none is on a click), so nothing on the never-hidden list moved.

**What guards it.** `WorkspaceTab.test.tsx` (Refresh in view, menu items work), `workspace.spec.ts`.

**Not done.** Merging Project file and Environment into one card, and a one-line verdict at the top of the page, were considered and not built: they change what the page says, which needs the owner's look at the running app first.

## 2026-12-25: calm interface, phase 4 (B-234), page 1: Scenarios

**What changed.** A scenario tab had a band above its title that held only the file path, which the status bar at the bottom right already shows. The band is gone for scenario tabs, and `AppToolbar` (now for request tabs only) lost its scenario branch and its runner/scenario guards. Its `…` menu is the shared `PanelMenu`, which gained an optional shortcut hint. The rest of the page (step list, definition and result tabs, one Run button) was already one focus and is unchanged.

**What guards it.** `scenarios.spec.ts` (the path appears once; no Save button on a scenario tab), `AppToolbar.test.tsx`.

**Behaviour change.** The scenario file path is read in the status bar, not above the title.

## 2026-12-25: calm interface, phase 4 (B-234), page 2: Contracts

**What changed.** (1) The operation table lost its **Coverage** column: every row said "✓ Covered" under a group header that already says COVERED, or "—" under NOT COVERED. The grouping carries the fact. (2) The two **quality-signal** groups (Error responses never triggered, Secured, never tested with auth) start closed. Each header still shows its title and its count, and the "N operations with gaps" total above them is unchanged, so the gaps are counted on the page; the rows open on a click. The export files are unchanged (the CSV still has the coverage column).

**What guards it.** `QualityPanel.test.tsx` (closed with count, opens and closes), `CoverageTab.test.tsx`. The screenshot spec for the quality-signals picture opens both groups first.

**Not done.** The four totals tiles keep their sentences; the sidebar list of specs repeats the same numbers as the tab, which is deliberate (it is the way to switch spec).

## 2026-12-25: calm interface, phase 4 (B-234), page 3: Settings

**What changed.** Settings was already one group at a time. One rough spot was mine: the Left bar group put the three tools and their **On the bar** boxes in the same two-column grid as the main pages, so labels wrapped. The four main pages stay in the grid; the tools have their own short list under a **Tools** heading, one row each (show it, and whether it is on the bar). The other four groups are unchanged.

**What guards it.** `SettingsPanel.test.tsx` (names and behaviour of the boxes are unchanged) and the browser suite.

**Not done.** The Network group's placeholders are cut off at the narrowest window; they are examples, not content.

## 2026-12-25: calm interface, phase 4 (B-234), pages 4 and 5: Spec Report and Agent Readiness

**What changed.** Both pages kept their spec form (list, address, Browse, button) above the report after a report was showing. Like Check Conformance, the form now folds into one line (the spec that was read, **Show report again** or **Check again**, **Change spec**) while a report shows, and returns when the spec is changed. The report, the verdict, the counts and the downloads are unchanged.

**What guards it.** `SpecReportTab.test.tsx` and `AgentReadinessTab.test.tsx` (the line, the form gone, Change spec brings it back) and the browser suite.

**Looked at and left alone.** The CLI Command Builder: the command appears in the side panel's list and again in the page's "What do you want to do?" chooser, and every field has a hint sentence under it. Folding the chooser changes the page's main control, and the hints are backlog item B-201, which the owner has to decide. Both are in the proposal's open list, not changed here.

## 2026-12-25: calm interface, phase 4 (B-234), dialogs and menus: one look per kind

**What changed.** The audit of the 17 dialogs found small differences between them: the backdrop was 50% or 60% black, some blurred and some did not; the corners were large or extra-large; one dialog (Snippet) was a bordered card where the rest use the section surface; the shadow was large or largest. Every dialog now has the same backdrop (60% black, no blur) and the same panel (section surface, large radius, largest shadow). Menus are a separate kind, now also uniform: card surface with an edge, large radius, the smaller shadow (the menu bar, the rail's Tools menu, the `…` menus, the context menu, the import menu, the request Options popover). The app has no toast component: messages are inline, so there was nothing to unify.

**What guards it.** `dialogLook.test.ts` scans every component and fails if a dialog backdrop is another colour or blurs, if a file with a dialog uses the extra-large radius, or if a menu is not the card-with-an-edge look. This is the first of the checks that "one kind of element, one look" needs; the named styles for buttons, chips, tags, badges and tabs are not done.

**Not done.** Dialog content (headings, button rows) was not changed.

## 2026-12-25: calm interface, phase 1a leftover (B-230): one named style for the secondary button

**What changed.** The secondary button now has one definition, `buttonCls` in `lib/styles.ts` (the button edge, a hover fill, a disabled look), with size and layout added by `cn()`. Seven file-local button constants (Spec Report, Agent Readiness, Sandbox, Start from a spec x2, Tips, Workspace start) were rebuilt from it, and 24 inline secondary buttons that still had the faint panel edge (about 1.2:1 against the panel) got the button edge. Before this, a secondary button could look like a flat panel.

**What guards it.** `buttonLook.test.ts` fails if the shared style uses the panel edge, or if any component draws a rounded, padded, hover-filled button with the panel edge. Together with `dialogLook.test.ts` (dialogs and menus) and `hoverOnlyControls.test.ts`, three kinds of element are now held to one look each.

**Not done.** Chips, tags, badges and tabs do not have named styles or guard tests yet; the primary (accent) button is still written inline in about thirty places; about 75 uppercase labels remain.

## 2026-12-25: calm interface, phase 4 (B-234), CLI Command Builder: the command on one line

**What changed.** The page's own "What do you want to do?" list repeated the command list of the sidebar and took the top of the form. Once a command is chosen (the default is `clrsig run`), the page shows it on one line with **Change command**, which opens the grouped list; choosing a command, in the list or in the sidebar, folds it again. **Also exists** (the commands with no form) moved out of the list and stays on the page either way. The fields, their hints and "Part by part" are unchanged.

**What guards it.** `CliBuilderTab.test.tsx` (one line, no radios until Change command, every goal still reachable), `cli-builder.spec.ts` (headings, the narrow window) and `workspace.spec.ts` (the sidebar choice shows on the line).

**Not done.** The one-sentence hint under every field and the "Part by part" list repeat each other; shortening them is backlog item B-201 and needs the owner's decision, because the owner's rule for failures is what, where, why and how to fix.

## 2026-12-25: calm interface, backlog B-201, part 1: field hints in the CLI Command Builder

**What changed.** Each field under the command shows the first sentence of its hint; the rest is behind a small **More** under it (only for hints longer than one sentence). `splitHelp` (`lib/helpText.ts`) splits after a full stop followed by a space and a capital letter, so abbreviations, paths and `{{placeholders}}` stay whole. Nothing is removed: the full text is one click away on every field, which matters for fields that are not filled in (the **Part by part** list explains the parts of the finished command, so it only holds the full hint of a field once the field is used). Failure and problem messages are not touched.

**What guards it.** `helpText.test.ts` and `CliBuilderTab.test.tsx`.

**Not done.** A hint whose second sentence starts with a lowercase word (for example the report format list) is kept whole. The failure cards of Check Conformance (the other half of B-201) are not changed: they already show one line each, with the full what, where, why and fix one click away.

## 2026-12-25: calm interface, phase 1b: one title style for the side panels

**What changed.** The seven side panels spelled their titles in four paddings and three letter-spacings. A title that switches views (Requests / History, Scenarios / Run Log) was a tab; a panel with one title (Contracts, Specs, Commands) was a plain grey label. Now one definition in `lib/styles.ts` (`panelTabCls`) is the tab, and a panel with a single title shows that same tab, lit and underlined, so every panel starts with the same kind of title (`panelTitleCls`). Later sections of a panel (Environments, Last result, the command groups, the date groups of the request history) use one smaller heading (`panelHeadingCls`, same type, less padding) and the same letter-spacing.

**What guards it.** `panelTitleLook.test.ts`: the type, the padding and the single-title-is-a-tab rule are fixed in `lib/styles.ts`, and the seven panels may not spell their own uppercase labels (the request history's date headings keep their own edge but must use the same letter-spacing).

**Behaviour change.** Single titles now have an underline and sit about 2 px higher or lower than before, depending on the panel.

## 2026-12-25: calm interface: Settings is a page, not a dialog

**What changed.** Settings opens as a tab (kind `settings`, one at a time, a page tab like Workspace) from the rail's Settings entry and from View → Settings…. The content is unchanged (five groups, live preview, Save, Cancel, Reset to defaults); the dialog frame and its close icon are gone, and the page is left-aligned with a headline. With no workspace open the page takes the whole window (there are no tabs on the landing page) and Cancel returns to it. The rail's Settings entry lights up while the page is shown and the side panel is hidden, as for Workspace. `useSettings` lost `showSettings`; `handleResetSettings` returns whether it worked, so a failed reset keeps the page open.

**Why.** Every other large surface is a page; Settings was the only large modal. It needed the space (the Left bar group barely fitted 900×600) and blocked the app while open.

**What guards it.** `SettingsPanel.test.tsx`, `App.test.tsx` (View menu, landing page, Cancel), `useSettings.test.ts`, `app-shell.spec.ts` (every group fits 900×600 with Save, Cancel and Reset in view; Left bar round trip).

**Not done.** No "discard changes?" question when the tab is closed with edits: closing is Cancel, as the dialog's close icon was, and the edits survive switching to another tab but not closing. The screenshot `09-settings.png` is regenerated at the release.

**Behaviour change.** Settings no longer covers the window; the tab can stay open while other tabs are used. A saved or cancelled page closes its tab.

## 2026-12-25: calm interface: Settings has a side panel like the other pages

**What changed.** The list of groups moved from inside the Settings page to a side panel titled **Settings**, in the same title style as the other panels (`SettingsSidebarPanel`); the page shows the chosen group only, without a headline of its own. The chosen group is held in one small store (`lib/settingsGroups.ts`) that both read and that remembers it in `ui.settingsGroup`. With no workspace open, the landing window shows the same side panel beside the page.

**Behaviour change.** A group's dot in the list follows the saved settings, not the unsaved edits (the page is the owner of the draft); the dot beside a single setting still follows the edit.

**What guards it.** `SettingsPanel.test.tsx` (renders the list and the page together), `app-shell.spec.ts`, `App.test.tsx`.

## 2026-12-25: calm interface: CLI Command Builder side panel, smaller explanation

Each command in the side panel is one unit: the `clrsig` name in the full text colour, semibold and one size larger, the one-line explanation under it in the named small size (`text-caption`) and muted, and a thin divider between commands. The owner could not tell the commands apart in the list. No behaviour change.


## 2026-12-25: calm interface: names that are cut short, and the History panel

**Names.** A name cut short with an ellipsis in a side panel now always carries its full name as a tooltip: scenario rows and scenario folders (the tooltip said only "Click to open · Double-click to rename"), request folders (said only "Double-click to rename"; the root had none) and the URL line of each history entry. File rows already had it. The panel can also be widened by dragging its edge.

**History panel.** "Clear history" moved from a bare text link into the `…` menu that the other panels use (the confirmation "Clear all history?" is unchanged, so it is still two steps); the note "Restores method, URL, headers, and body · auth not stored" is no longer italic and uses the caption size; the URL line of an entry uses the caption size instead of the smallest label size.

**What guards it.** `Sidebar.test.tsx` (menu, confirmation, tooltip), `WorkspaceFileTree.test.tsx`, `WorkspaceScenarioSection.test.tsx`.

**Not done.** The history rows keep their layout (method, status, time, URL); not seen on a screenshot because the mock app has no history entries.


## 2026-12-25: calm interface: one style for the main action button

**What changed.** The filled accent button (Send, Save, Run, Create, Import, Close of the tips) was spelled in 22 places with different weights, hover and disabled looks (some faded 40 %, some 50 %, some had no disabled look at all). It is now one definition, `primaryButtonCls` in `lib/styles.ts` (accent fill, white text, semibold, hover fade, disabled 40 % and not clickable); a place adds only its size and layout. The four buttons that faded themselves by hand when their action was unavailable now rely on the button's `disabled` state. Buttons that are only selected or not (shell choice, source choice, snippet language, template choice, the colour of an option in a dialog) are a different kind of element and keep their own look.

**What guards it.** `buttonLook.test.ts`: no component may spell the accent fill with white text, except the five files that hold selected-state toggles.

**Behaviour change.** Several buttons that had a weaker disabled look now fade the same way; the Conformance "Run" button has the same bold weight as the others (it was medium).


## 2026-12-25: calm interface: clearing the request history asks in a dialog

**What changed.** "Clear history…" (in the History panel's `…` menu) opens the same kind of dialog as the delete dialogs, naming how many requests go and saying what is not touched (saved requests, the scenario run log), instead of two small text links in the panel strip. `ClearHistoryDialog` in `ConfirmDialogs.tsx`; guarded by `Sidebar.test.tsx` and `dialogLook.test.ts`.

**Open question, decided the same day (owner: "yes, let's do it").** The scenario run log had no clear action; nothing recorded a reason, `Store.Clear` was written for the request history only. See the next entry.

## 2026-12-25: the scenario run log can be cleared

**What changed.** Run Log has **Clear run log…** in its `…` menu (only when there are runs). A dialog names how many runs go and what happens: the Workspace page then shows no last results and no "changed since that run" notes until the scenarios run again. It also says what is **not** cleared: coverage, the Contracts page, Check Conformance results and the scenario files. Go: `Store.ClearScenarioRuns(workspacePath)` (one workspace; an empty path is refused so it can never clear every workspace) and the `ScenarioService.ClearScenarioRunHistory` binding (generated Wails files updated by hand in the same form the generator writes).

**Why the dialog can say that.** Only the Run Log list and the Workspace page's last results read the `scenario_runs` table. Coverage is kept in its own store, conformance runs in `conform_runs` and `conform_coverage`, and the request history in `history`; none is touched. `TestClearScenarioRuns_OneWorkspaceOnly_NothingElse` proves it: it clears one workspace's runs and checks the other workspace's runs, the request history and the conformance coverage are still there.

**What guards it.** that test, `ScenarioRunLog.test.tsx` (dialog, cancel, failure message, no action on an empty log), `bridge.test.ts`.

**Not done.** No retention limit (the log still only grows until it is cleared); the saved full results of single scenario runs (shown when a step is opened) are a separate cache and are not removed.

## 2026-12-25: calm interface: one style for badges and for count pills

**What changed.** Short status words ("Latest", "experimental", "development only", "temporary", "Warning", the failure status of an operation, a spec's found / missing, the tags of a template) were drawn 12 ways: with and without a border, uppercase or not, bold or medium, three padding sizes, tints from 5 to 20 %. Now one `badgeCls(tone)` in `lib/styles.ts`: one shape, sentence case, six tones (neutral, info = accent, good, warn, bad, dev). The small numbers in a pill (steps, variables, the step editor's sections) are one `countCls`. The tooltip "Copied!" and the error strips are not badges and keep their own look.

**What guards it.** `badgeLook.test.ts`: the tones share one shape without border or uppercase, and no component may draw a tinted `<span>` badge or a count pill by hand.

**Behaviour change.** The words that were uppercase are now sentence case ("Latest", "experimental", "development only", "temporary", "Warning"); the failure status keeps the text it had in the code. The "No data leaves your device" pill is a rounded rectangle like the other badges. The pale green uses the 400 shade like the other results so it is readable in the light theme.

**Not done.** The 66 other uppercase labels (section captions) are not touched; tabs are still drawn by `panelTabCls` and a few page tab bars of their own.


## 2026-12-25: calm interface: one style for section captions

**What changed.** The small uppercase captions above a group of settings, fields or results were spelled in about a dozen ways: three sizes (`text-label`, `text-caption`, `text-xs`), three letter-spacings, two or three weights. They are now one definition in `lib/styles.ts`: `sectionCaptionCls` (size `label`, semibold, widest spacing, muted) and `sectionCaptionTypeCls` (the same type without a colour, for the places where the colour means something: covered, not covered, a tone, a failure). 61 places moved; the side panel titles already used the same type (`panelTitleTextCls`).

**What guards it.** `captionLook.test.ts`: the type is fixed in one place and no component may write `uppercase` itself.

**Behaviour change.** Captions that were `text-xs` or `text-caption` are now the `label` size (11 px at the default setting, still scaled by the font size setting) and use the same letter-spacing; the three captions of the Workspace page that were foreground colour are muted like the rest; the template gallery's category tag is sentence case.

**Not done.** The number of uppercase captions is the same, only their look is one; reducing them (sentence-case headings inside pages) is a separate decision for the owner after seeing the running app.


## 2026-12-25: B-228 phase 1: the web-page error says how to find the spec's link

**What changed.** The error for an address that is a web page (`ErrWebPage`, CS-SPEC-004) now also says how to find the spec behind a documentation page: look for a link under the page's title, or reload with the browser's developer tools open and filter the Network tab by json or yaml. The GitHub Raw-button advice stays. One message, so the app (Start from a spec, Spec Report, Agent Readiness, Check Conformance), `clrsig` and the MCP server all say it.

**Why.** First phase of [find the spec behind a docs page](../enhancements/2026-12-25-find-spec-behind-a-docs-page.md), accepted by the owner the same day: it helps now, before the discovery of the next phases exists.

**What guards it.** `TestAWebPageIsSaidToBeOne` checks both pieces of advice; `what-we-check.md` CS-SPEC-004 updated.

**Not done.** Phases 2 to 4 (discovery in the core, the list in the app, candidates in `clrsig`).


## 2026-12-25: B-228 phase 2: the core finds the spec behind a documentation page

**What changed.** `openapi.FindSpecCandidates(ctx, client, pageAddress)` (`packages/core/openapi/discover.go`). It reads the page and up to three of its scripts from the page's own host for Swagger UI's `url` / `urls` and ReDoc's `spec-url`, follows a `configUrl` (Springdoc's `swagger-config`), then tries seven usual addresses (`/openapi.json`, `/v3/api-docs`, `/swagger.json` and so on) on the page's host. A candidate on the page's host is fetched and kept only when it is an OpenAPI 3 or Swagger 2 document; it carries title, version and the number of operations. A candidate on another host is listed, marked `OtherHost`, and **never fetched**; the Petstore example is marked `Example`. `Discovery.Tried` lists every request and its result, for the message when nothing is found. It never picks one.

**Limits, as in the proposal.** GET only, no cookies or credentials; page and scripts read up to 2 MB; at most 12 requests and 30 seconds in all; at most 5 redirects; http and https only. A page on a public host cannot make it connect to a private or loopback address (checked when the connection is made, so a name that resolves to one is refused too); a page that is itself private may.

**What guards it.** `discover_test.go` against local servers that play Swagger UI (inline, `urls` list, `swagger-initializer.js`), ReDoc, Springdoc, FastAPI and a page that names nothing; another host is listed and not fetched; nothing found says what was tried; the request, size and private-address limits; a redirect off the host is shown; no credentials are sent.

**Not done.** Nothing calls it yet: the list in the app (phase 3) and the candidates in `clrsig` (phase 4). A spec embedded in a script and Stoplight Elements are out of the first version.


## 2026-12-25: B-228 phase 3: the app finds the spec behind a documentation page

**What changed.** `SpecStartService.FindSpecBehindPage(address)` (Wails) calls `openapi.FindSpecCandidates`; `bridge.findSpecBehindPage`. One component, `SpecPageFinder`, shows under a spec address that was refused as a web page (the error mentions `(HTML)`, as the core's message does; a test keeps the two in step): a button, then the candidates with title, version and operations, marks for another host (not read) and the Petstore example, and **Use this address**, which only fills the field. Used in Start from a spec, Spec Report and Agent Readiness: the three screens with a typed address. (Check Conformance only picks from the workspace's specs, so it has none.) If nothing is found it lists what was tried and says how to find the link by hand.

**What guards it.** `SpecPageFinder.test.tsx` (looks only when asked, chooses nothing, marks, nothing found, a failed search), `SpecReportTab.test.tsx` (the screen path), `TestFindSpecBehindPageListsCandidatesAndPicksNone` (service). Bindings generated with `wails generate module`.

**Not done.** Phase 4: `clrsig` lists candidates for a page address and stops.


## 2026-12-25: B-228 phase 4: `clrsig` lists the spec files behind a documentation page

**What changed.** `fetchSpecWith`, which every command and the MCP tools use to read a spec by web address, now notices that the answer is a web page and returns `pageSpecError` (`apps/cli/specpage.go`): it looks for the spec behind the page with the same core function as the app and lists the candidates (title, version, number of operations; "not read: on another host"; "Swagger's example (the Petstore)"), saying that `clrsig` does not choose and the command is to be run again with the address the person chooses. Nothing found: the list of what was tried, and the advice from phase 1. A GitHub page address gets the file's address without any search. The error still satisfies `errors.Is(err, openapi.ErrWebPage)`; no new flag, and the exit code is that of any failed spec read.

**What guards it.** `specpage_test.go`: candidates listed and nothing returned as data; nothing found; another host and the Petstore marked; the GitHub address; a real spec address read as before.

**Notes.** The MCP tools take the same path, so an agent that gives a page address gets the list too; the discovery sends at most 12 plain GET requests. B-228 is complete: phases 1 to 4 built, not released.


## 2026-12-25: Spec Report page made clearer

**What changed.** The form asks "Where is the spec?" first, with one choice at a time: In this workspace, Web address, File on disk. Only the field for that choice shows, each with a visible border and its own label, so it is clear whether a link is pasted or a file is loaded (before, one input held both an address and a picked path, next to a Browse button). **Show report** is the one main button, at the bottom right of the form card. The result is its own bordered card: a green or red verdict band with the downloads on it, then the findings. The long explanations were cut to one line each; the line-number note moved under the findings. Names of the page and its buttons are unchanged, except Browse… which is now Choose file….

**What guards it.** `SpecReportTab.test.tsx` (the three sources, the page finder only under Web address), `conformance.spec.ts` (address path in the browser).

**Not done.** The same one-source-at-a-time form for Agent Readiness and Start from a spec; they have the same two-fields shape.


## 2026-12-25: Agent Readiness takes the same spec form as Spec Report

**What changed.** The form, its state and the folded one-line bar moved into one place, `SpecSourceForm.tsx` (`useSpecSource`, `SpecSourceForm`, `SpecReadSummary`), used by Spec Report and Agent Readiness, so the two cannot drift apart. Agent Readiness now asks "Where is the spec?" (workspace, web address, file on disk), shows its result as a bordered card with a verdict band (red, amber or green) and the downloads on it, and has a shorter intro. The sentence that a spec does not show that the server behaves as described moved from the intro to the result card; nothing was dropped.

**What guards it.** `AgentReadinessTab.test.tsx`, `SpecReportTab.test.tsx`, the browser tests.

**Not done.** Start from a spec (a dialog with its own address field) and the plain, borderless fields on Check Conformance and the CLI Command Builder.


## 2026-12-25: One field style, and Start from a spec asks where the spec is

**What changed.** Check Conformance, the CLI Command Builder and the spec form had field styles of their own with a faint edge or none that could be told from the page; all now use `inputCls` / `selectCls` from `lib/styles`. Start from a spec asks **Web address** or **File on disk** (`SpecWhereSwitch`, shared with the spec pages) and shows only that field; choosing a file reads it at once, as before. The user guide says the same.

**What guards it.** `fieldLook.test.ts` (no component declares a field style of its own), `StartFromSpecDialog.test.tsx`, `start-from-spec.spec.ts`.

**Behaviour change.** In the dialog a file is picked after choosing **File on disk**: one more click than before.

## 2026-12-25: A regular expression Go cannot read no longer refuses the whole spec (B-229)

**What changed.** Before validating a loaded document, `dropUnreadablePatterns` (`openapi/patterns.go`, using the library's `WalkSchemas`) takes out each `pattern` Go cannot compile and lists it (`Spec.UncheckedPatterns`). Each is a warning, CS-SPEC-011, in the Spec Report and `validate --spec`. Run and check reports say how many were not checked (text, HTML, JSON field `uncheckedPatterns`; the app's run notes and check warnings). Before, the library failed the document, so nothing was checked (GitHub's and OpenAI's published specs).

**What guards it.** `TestAPatternGoCannotReadIsSkippedAndSaid`, `TestReportsSayThatAPatternWasNotChecked`.

**Behaviour change and risk.** Such a spec now loads and can pass, with those rules not compared; the note says so. JUnit and GitHub annotation output do not carry the note. Keys of `patternProperties` (3.1) are not examined. `diff` never compared patterns.

## 2026-12-25: Check Conformance shows no dead buttons before a run

**What changed.** **Record as baseline** and **Export report** appear in the Summary panel only once a run has answered (before, they were there but disabled), and the text that waits there is one line. Names are unchanged.

**What guards it.** `ConformanceTab.test.tsx`.

## 2026-12-25: Release 0.30.0 prepared

Version, release notes and published pictures. The picture scripts were updated for the new screens (Tools menu, spec form, folded Check Conformance).

## 2026-12-26: The spec list no longer drops files without a word (B-236)

A workspace's spec list stopped at 40 files in path order, so a spec sorted late (`specs/ok.yaml` beside the sandbox's other specs) was missing from Check Conformance and Spec Report. It now lists up to 500 and says how many more there are. The CLI Command Builder's file list has the higher limit but no note.

**What guards it.** `large_spec_test.go`, `ConformanceTab.test.tsx`.

## 2026-12-26: Skipped patterns reach conformance JUnit and GitHub annotations; flaky network test (B-235)

`clrsig conform --format junit` and `--format github`, and `run --format github`, said nothing about a pattern that could not be read (CS-SPEC-011), so a pipeline reading only those could miss it. JUnit now has a skipped case "patterns not checked" (the test count goes up by one in that situation only), GitHub a warning. In `TestExplainRealNetworkErrors` a server started after the "nobody listening" one was closed could be given its port.

**What guards it.** `unchecked_pattern_test.go`.

Also: the search for a spec behind a page no longer requests the page a second time when a script names it (`discover_test.go`). Checked against real sites the same day: GitHub's 3.0 and 3.1 specs load; a Swashbuckle page's spec is found; pages that build the address in script (the Swagger Petstore) are not, by design. OpenAI's 3.1 spec does not load (B-237).

## 2026-12-26: A 3.1 spec with an unknown schema keyword now loads (B-237, CS-SPEC-012)

OpenAI's `openapi.yaml` (3.1.0) was refused whole for one `optional: true`. For 3.1 and later, keywords of a schema that the library does not know are set aside while the document is validated, put back, and named by the Spec Report and `validate --spec` as warnings. **Behaviour change:** such a spec now loads and runs; a misspelt keyword in a 3.1 schema, which used to refuse the spec, is now only listed. Run and check reports do not repeat it. 3.0 is unchanged.

**What guards it.** `keywords_test.go`.

## 2026-12-26: Large headlines on the main pages

The pages had their name in small type where the calm-interface mock-up has a headline. Check Conformance ("Check an API against its spec"), Spec Report, Agent Readiness, CLI Command Builder, Settings and Contracts now start with a large headline and a grey sentence (`PageHeader.tsx`); the Workspace name, the answer of a conformance run and of Run all are the same size, and a scenario's title is a little larger. Names in the left bar and on tabs are unchanged. The request editor has no headline. On a window under 700 px high the headline is smaller and the grey sentence is left out, and Settings has no headline: CI (Linux, wider text) showed the Run button of Check Conformance and a Settings group pushed out of a 900 x 600 window.

**What guards it.** The browser tests for Settings at 900 x 600 and for long names on Contracts. **Not done.** Screenshots of the website and the course still show the old headings.

## 2026-12-26: UI clarity pass (UI/UX check U-01 to U-17)

From `docs/reports/check-2026-12-26.md`, designed in `docs/enhancements/2026-12-26-ui-clarity.md`. **Behaviour changes:** every left bar item opens a page; the page **Contracts is now Coverage** (also the report titles and the CLI help); the two purposes are grouped in the bar; headlines start with a verb and lost their sentence; Send is beside the URL and Options moved to the tab row; Check Conformance, Spec Report and Agent Readiness lost their side lists; less used response actions are in a menu and timing opens from the time; after a conformance run the result is the headline and the baseline summary sits under the failures; problems, field help and long explanations open on demand; the demo is the first button of the start screen; Help lists the User Guide first.

**What guards it.** The frontend unit and browser tests, changed where they described the old screens. **Not done.** Baseline as filters on the list (it is a summary under it); one fixed place for the Run button; the website and course screenshots and texts still show the old screens and say Contracts.


The same day the page **Check Conformance** was renamed to **Conformance** (owner), to match the other left bar names; the Workspace card button reads **Open Conformance**.

On the start screen **Try the demo** is first only while there is no recent workspace; otherwise it comes after the workspace buttons, so Resume leads.

**Close Workspace** now closes every tab (pages included), stops the dev servers and goes to the start screen, also when the workspace is switched. Unsaved Settings count as unsaved work: closing the tab, the workspace or the app asks first. Guarded by App tests. Unsaved edits in the environment editor are still not asked about when the app is closed.

Rest of U-11 and U-15: the request's snippet button and the scenario list's **Run all** and **New** have words; the CLI Command Builder's field help is a small icon; the Conformance totals stay above an opened operation; the Coverage column heads do not wrap. The UI check is ticked.

U-07, 09, 16: **the environment picker left the bottom bar.** It now sits under Send, beside scenario Run and Run All, and in the Workspace page's Environment card; Conformance has its environment list and Run button at the top right. Screens that send nothing no longer show which environment is chosen. The user guide is changed; course and website pictures are stale.

U-04: the baseline summary on Conformance is now filters (All failures, New, Known, Fixed) on the failure list. All findings of the UI check are built.

**2026-12-27: quitting asks about unsaved edits in the environment editor.** The dialog sits over the tabs, so its edits were not counted and closing the window lost them without a question. It now reports them (`onDirtyChange`), and `useTabsState` counts them with the unsaved tabs. Guarded by tests in `EnvironmentEditor.test.tsx` and `useTabsState.test.ts`. Not done: Cancel and the close button of the dialog still discard without asking, and undoing a typed change still counts as an edit. Not tried by closing the installed app.

**2026-12-27: a running local server can always be stopped.** The page held which server ran only in memory, so after a reload it showed no Stop control while the server and its temporary workspace lived on, and starting the demo answered "stop the Conformance Server first" (reported by the owner in `wails dev`). The page now asks on load (`App.RunningDevServer`) and restores the controls. The left bar's stop button, until now only for the Demo Server, serves all three. Guarded by `dev_server_state_test.go` and a test in `App.test.tsx`. The generated bindings for the new call were added by hand. Not reproduced in the running app before or after.

**2026-12-27: tabs come back after a local server, and the open workspace is named where it is seen** (owner). Starting a server closes the tabs of the open workspace; stopping it now opens them again from the saved files (`useRestoreTabs`). The workspace name is shown under **Workspace** on the expanded left bar, otherwise in the menu bar; a temporary workspace is called by its server's name, in amber, there, in the status bar and in the window title. Stopping the Demo Server now resets the window title too. Guarded by `App.test.tsx` and `workspaceName.test.ts`. Not done: the tabs are not restored after a page reload or a restart, and Close Workspace does not restore them by design.

**2026-12-27: status bar items are boxed** (owner). A file path and the workspace name stood next to each other as plain text and read as one. Each item (each server, the file path, the workspace) is now in its own raised box; the file path has a file icon. Guarded by the existing StatusBar tests.

**2026-12-27: the request's Auth tab was cut off** by the environment picker beside it (introduced with U-07; with the left bar expanded at 1280 px it read "Au"). The row now wraps: the environment and Options go under the tabs when there is no room. Guarded by a browser test in `app-shell.spec.ts`.

## 2026-12-27: Version 0.31.0 prepared

Version, release notes and Action references moved to 0.31.0. Not tagged: the tag waits for CI on the release commit and the owner's word. After the release: website and course pictures and texts, the course walkthrough scripts, and the sandbox.

## 2026-12-27: Spec panel, phase 1

From `docs/enhancements/2026-12-27-spec-panel.md`. The core cuts out and marks the part of a spec a message is about (`openapi.ViewSource`), from the structured operation, status, part and header or parameter name of a finding, not from its text. The app shows it in a panel on the right, from **View in spec** (Conformance failures, Spec Report findings) and **View spec** (wherever a spec is chosen, except the CLI Command Builder). Only the lines on screen are drawn, so a 50,000-line spec scrolls. A JSON spec written on very long lines is shown indented and says so. No file format changed.

**What guards it.** `sourceview_test.go`; `spec_view_test.go`, which includes a real run against the Conformance Server where every failure must mark lines; `SpecPanel.test.tsx`; `spec-panel.spec.ts` (900 and 1280 px, both themes, 50,000 lines).

**Not done.** Field-level highlight and the other places (phase 2). The Request page space rule, which only phase 2 needs. View spec in the CLI Command Builder. Not tried in the installed app.

## 2026-12-27: Spec panel, phase 2

A finding now marks the field it is about, not only the response. The pointer into the body comes from the validator's schema error (`ValidationError.Pointer`), and the core walks the spec along it (`openapi/specfields.go`). It never guesses: with `oneOf`, `anyOf`, a field declared twice by `allOf`, or a field the schema does not declare, the nearest certain part is marked with a note. An operation or schema also opens as a **Structured** field tree, the default view; referenced parts are read when opened. **View in spec** was added to scenario run results, Coverage rows and Agent Readiness findings, and **View spec** marks the line where an unreadable spec stopped. A run keeps the spec text it used, so a spec at an address is not fetched again. The findings sent to the app carry the pointer; reports and saved files are unchanged.

**What guards it.** `specfields_test.go` (3.0 and 3.1); `spec_view_test.go`, where every failure of a real run must mark both views; `SpecPanel.test.tsx`; `spec-panel.spec.ts`.

**Differs from the proposal.** The Request page does no spec check, so it has no link and needs no space rule.

**Not done.** View spec in the CLI Command Builder. Search in the text of a whole spec (phase 3, optional). Not tried in the installed app.

## 2026-12-27: A spec at an address, everywhere a spec is chosen

From `docs/enhancements/2026-12-27-spec-by-address.md`. The Conformance page takes a web address, read again on every run; if it cannot be read, nothing is sent. **Start from a spec** and `clrsig init --smoke` now keep the address in `clrsig.yaml` and the smoke scenarios instead of copying; a copy is a choice (`--copy-spec`). A spec file is copied as before. No synchronisation, by decision.

**Behaviour change.** `init --smoke --spec <address>` makes no file in `specs/` unless asked. An address holding credentials is still copied, so no secret is written into a project file.

**What guards it.** `init_smoke_test.go`, the Conformance address test in the Wails package, and component tests for the page and the dialog.

**Not done.** Coverage rows of a spec at an address have no View in spec link. A spec address that needs a sign-in cannot be read.

## 2026-12-27: A main spec for a workspace

From `docs/enhancements/2026-12-27-main-spec.md`. Set, changed and removed on the Workspace page; it is `spec:` in `clrsig.yaml`, so no format changed. Conformance, Spec Report, Agent Readiness and Coverage start with it; a scenario gets it only on **Use the main spec**. The core edits the one line and checks the result loads before replacing the file (`projectconfig.SetSpec`).

**What guards it.** `setspec_test.go`, `main_spec_test.go`, `MainSpecSection.test.tsx`, `main-spec.spec.ts`.

**Not done, and risk.** Not tried in the real app. The CLI Command Builder was not changed. A main spec file that the Conformance list does not show (too large or too deep) is not preselected there. Pushed with CI skipped, by the owner's word, until it has been tried.

## 2026-12-27: Choose file for a spec

Conformance and the Main spec card offered only what the workspace scan found. Both now have **Choose file…**. Conformance reads a file picked this way even outside the workspace, as Spec Report and Agent Readiness already did; a path nobody picked is still refused. The main spec must stay inside the workspace, because it is written into `clrsig.yaml`. Guarded by `TestConformanceReadsAPickedFileOutsideTheWorkspace` and `MainSpecSection.test.tsx`. Not tried in the real app.

## 2026-12-27: A spec check leaves other servers alone (B-238)

A scenario compared every step with its spec by method and path, so a call to a second server (an auth service) with a path the spec also has was judged by the wrong spec. A step is now compared when it goes to the server `baseUrl` names or one the spec lists; others are "not checked: another server" and do not count in coverage. `validateSpec: true` compares a step wherever it goes. Guarded by `TestRunner_SpecCheckLeavesOtherServersAlone`.

**Behaviour change and risk.** A scenario whose API steps use another variable than `baseUrl`, while `baseUrl` is set to something else, stops being compared: the run says so on each step. Without a `baseUrl` nothing changes, so a two-server scenario without one is still compared as before.

## 2026-12-27: The scenario editor keeps validateSpec

Saving a scenario in the app removed `validateSpec` from its steps: the editor never loaded it, so a step opted out of the spec check was checked again. It is now carried and written back. There is no control for it in the editor. Guarded by `TestLoadScenarioKeepsValidateSpec`, a vitest and a browser test.

## 2026-12-27: Search in the Spec panel; spec view in the CLI Command Builder and on Coverage

**Search** (Ctrl+F) in the Spec panel, after IntelliJ's find: match count, all matches marked, next and previous, match case, words, regex. It searches the lines the Source view holds. **CLI Command Builder:** spec fields have View spec; a required one starts with the main spec, the others offer it. **Coverage:** the View in spec link is there for a spec at an address too; it reads the address when pressed and says so.

**Also fixed.** The menu bar opened as soon as Alt went down, so every Alt combination opened the File menu. It now opens when Alt is let go on its own.

**What guards it.** `findInLines.test.ts`, `spec-panel.spec.ts`, `main-spec.spec.ts`, `cli_spec_view_test.go`, `MenuBar.test.tsx`. Not tried in the real app.

## 2026-12-27: clrsig shows that it is working

A slow server or a long check printed nothing until the end, which looked like a hang. After one second a status line on stderr shows a spinner, what is running (scenario step, or operations done of the check) and the time. Only when stderr is a terminal, so CI logs and pipes are unchanged. Guarded by `busy_test.go`.

**Not done.** In Git Bash's own window (mintty) stderr is a pipe, so nothing is shown there.

## 2026-12-27: Version 0.32.0 prepared

The owner tried the new spec features and asked for the release. Version, release notes, Action references and screenshots moved to 0.32.0. Tagged when CI and the vulnerability scan pass on the release commit. After the release: sandbox, course notes; the website when the owner asks.

## 2026-12-28: `impact` no longer ends clean when something was not read (B-240)

A scenario folder that does not exist printed a warning, then "No scenario steps match the breaking change paths." and exit 0, so a mistyped path in CI passed. The same held for a scenario that does not parse and for a `requestRef` that cannot be loaded. The exit codes already promised 2 for a file that could not be read. Guard: `TestImpact_WhatCannotBeReadIsNeverACleanResult`.

**Behaviour change.** A CI step that passed with such a warning now fails with exit 2.

**Not done.** Not released. Release note to add then: "Fix, please check CI: `clrsig impact` now exits 2, not 0, when a scenario path, a scenario file or a referenced request cannot be read."

## 2026-12-28: colours in the source view of the spec panel

The owner asked for some colour, "not too much". Field names, the method where an operation starts, status codes by class and comments are coloured; values keep the text colour. Own per-line rules (`lib/specColors.ts`), no new dependency, only the drawn lines. Guards: `specColors.test.ts`, `spec-panel.spec.ts` (both themes).

**Not done.** Not released; a release note is due: "New, in the app: the spec's source is shown with colours for field names, methods, status codes and comments." Folding and an outline view followed the same day, below.

## 2026-12-28: a long Agent Readiness or Spec Report result could not be scrolled

The owner could not see the bottom of an Agent Readiness result. The result box has `overflow-hidden` and sits in a scrolling flex column, so it shrank to the window and cut off its own end; Spec Report was built the same way. The box no longer shrinks. The request and response boxes of a scenario step got the same as a precaution (not reproduced). Guard: `report-scroll.spec.ts`.

**Not done.** Not released; a release note is due: "Fix, in the app: a long Agent Readiness or Spec Report result can be scrolled to its end."

## 2026-12-28: View in spec on a readiness or report finding now shows the spec

The owner clicked View in spec on an Agent Readiness warning and saw the explanation, not the spec: the panel opened on the field tree, which has nothing to mark for a finding about how the spec is written (a missing summary, say). Those two pages now open it on Source; the tabs still switch. Conformance and scenario failures open on Structured as before. Guard: `spec-panel.spec.ts`.

**Not done.** Not released; a release note is due: "Fix, in the app: View in spec from Agent Readiness and Spec Report shows the spec's lines."

## 2026-12-28: folding and an outline in the source view of the spec panel

Blocks fold by indentation (`lib/specFold.ts`, YAML and indented JSON); Outline keeps only what leads to an operation; a search match or a jump opens what holds it. Guards: `specFold.test.ts`, `spec-panel.spec.ts`. **Not done.** Not released; add to the release note.

## 2026-12-28: a new workspace is named and placed; a workspace has a description

New Workspace and Start from a Spec ask for a name (also the folder), a location and an optional description, instead of a folder dialog ([proposal](../enhancements/2026-12-28-new-workspace.md)). Name rules and the path are in `core/scaffold`; `description` is a new key of the project file, written by `projectconfig.SetDescription`. Guards: `newfolder_test.go`, `description_test.go`, `new_workspace_test.go`, `NewWorkspaceDialog.test.tsx`, `new-workspace.spec.ts`.

**Behaviour change.** New Workspace no longer adopts an existing folder (Open Workspace does). `clrsig` 0.32.0 and earlier refuse a project file that has a description.

**Not done.** Not released; the release note must say both changes. The documentation screenshots, course chapters and Learn videos still show the old flow. The folder dialogs were not tried in the real app.

**Workspace page, same day.** The description sits under the workspace name, Main spec moved beside Specs, and Environment comes before Project file: results and what is checked on the left, setup on the right.

**Spec panel, same day.** **Source** is the first tab and the one a part of the spec opens in (owner). Structured is one tab away.

**Left bar, same day.** Everything but Workspace, Settings and Help is on the bar or in its menu, one tick each in Settings (owner); the menu is now **More**, not Tools. No section can be removed altogether any more: what was hidden before is in More. No change to the settings file.

The workspace name under the Workspace entry of the left bar is removed (owner). The status bar keeps it, and the menu bar still shows it while the left bar is collapsed.

**Purposes named, same day.** Contract Validation and Spec Conformance are headings on the left bar and in More, the tooltip of the collapsed bar, and a caption over the titles of Scenarios, Conformance and Coverage (owner). Page names are unchanged; Coverage is under Spec Conformance because it counts only what has a spec.

**Spec Review, same day.** Spec Report and Agent Readiness are headed **Spec Review** (owner asked for a title): both only read a spec. It is a grouping, not a third purpose.

The spec panel’s **Source** and **Structured** tabs are a boxed switch with the chosen one outlined, like “Where is the spec?” (owner).

**How to fix, same day.** Each finding of Spec Report and Agent Readiness has **How to fix**, shown in the spec panel in turn with the spec (owner). The why and fix texts moved there from the groups of the list; downloaded reports are unchanged. No new advice was written: before-and-after spec examples per check are not done.

**Nothing important hidden (B-241), same day.** Spec Report and Agent Readiness are on the left bar by default (only the CLI Command Builder starts in More), and a finding’s **View in spec** and **How to fix** are bordered buttons at the right of its row (owner). Left as they are: Outline only under View spec, the folding arrows, and the collapsed bar without headings. View in spec elsewhere (Conformance, Coverage, scenario results) is still a text link.

## 2026-12-28: draft release note for 0.33.0 (B-242)

For `apps/desktop/wails/help/changelog.md` when the version is set; its first entry is the version the app reports, so it does not go there before.

- Changed, in the app: **New Workspace** asks for a name, a location and an optional description, and makes the folder. It no longer adopts a folder that has files in it; use **Open Workspace** for that. **Start from a spec** asks for the same three
- New: a workspace can have a description, shown on the Workspace page and in the recent list. It is `description:` in `clrsig.yaml`. **`clrsig` 0.32.0 and earlier refuse a project file that has it**
- Changed, in the app: the left bar names **Contract Validation**, **Spec Conformance** and **Spec Review** over their pages. **Spec Report** and **Agent Readiness** are on the bar. **Tools** is now **More**, and any page but Workspace can be moved into it in Settings (Left bar); no page can be removed altogether
- Changed, in the app: the spec panel opens as **Source**, with colours, folding and an **Outline** of paths and methods
- New, in the app: **How to fix** on each Spec Report and Agent Readiness finding says what was found, why it matters and what to do, in the spec panel. **View in spec** and **How to fix** are buttons
- Changed, in the app: the Workspace page is in two even columns, and the workspace name is no longer under **Workspace** on the left bar
- New: **Start from a spec** asks for the values the spec does not give, after **Preview**, so more operations get a smoke step. A credential is read from an environment variable and never typed. `clrsig init --smoke` takes the same values with `--var`
- New, in the app: **How to fix** has **Copy for the provider**, a short message about the finding for whoever owns the API
- Fixed, in the app: **About > Legal** shows each third-party link whole, and it opens the page
- Changed: an imported or generated request whose body would be empty (no field is required or has a value in the spec) now lists every field as `{{name}}`. **It is not sent until you fill them in or delete the lines**; requests already saved are not changed
- New, in the app: with a main spec, the **Body** tab shows the fields the operation takes and what in the body does not fit
- Fixed, in the app: a scenario had two environment boxes, and **the one beside Run was not used by the run**. There is now one, beside **Run**; it is the environment of the whole workspace, not of one scenario tab
- Fixed, in the app: a workspace made with **New Workspace** opens with its environment chosen, so its example request can be sent
- Changed, in the app: Conformance counts operations as **Checked** and **Not checked**; Covered and Not covered are for Coverage only
- Fixed, in the app: a failed assertion names the field or header it is about
- New, in the app: **Run Results** shows under each failed scenario the first step that failed and why, with the failed scenarios first
- Changed, in the app: every page with a result starts with its verdict, then the failures, then the rest. After a run a step shows its **Result**. **YAML**, **CLI** and **Coverage** of a scenario are in the **…** menu after **Run**. The Workspace page shows only the environment values that are not set, and one card for the main spec and the other specs
- Changed, in the app: the tips no longer cover the first workspace you ever open; the project file card shows only when there is one; a scenario's coverage is no longer red
- Fixed: a spec address that does not answer is reported in plain words first
- New: `clrsig version`, the same as `--version`
- Fixed, in the app: names in the scenario and request lists use the whole width; tabs show methods as POST, PATCH and HEAD; links in the User Guide find their section
- Changed: a response within a millisecond is recorded in Coverage as 1 ms, not as no time; percentages of one total add up to 100
- Changed, please check CI: Conformance and `clrsig conform` use the spec's own value for a path parameter such as `{id}` when nothing else gives one, for GET and HEAD only, so more operations are checked. A 404 or 410 to it is **not checked**: give a real value
- Changed, please check CI: `clrsig conform --base-url` without `http://` or `https://` is refused before anything is sent
- Fixed, please check CI: `clrsig impact` now exits 2, not 0, when a scenario path, a scenario file or a referenced request cannot be read
- Fixed, in the app: a long Agent Readiness or Spec Report result can be scrolled to its end, and **View in spec** there shows the spec's lines

B-242, same day: the full local check and the vulnerability scan passed; the owner tried both **Choose…** folder dialogs in the real app; the screenshots and tip pictures were made again. CI was started by hand; its result was not yet in when this was written.

**CI then failed on Linux** (browser tests): the new headings widened the left bar (206 px instead of 184, more with Linux fonts). The headings lost their letter spacing. The same run showed an older fault: in a narrow response pane the **…** menu opened past the pane’s edge and could not be clicked; `PanelMenu` is now placed against the window. Guards: `app-shell.spec.ts` (bar width), `response-viewer.spec.ts` (menu at 900 px).

A line now separates the left bar from the side panel (owner: collapsed, the two ran together). The bar is one pixel wider for it, 45 and 185.

The left bar was still 208px on Linux (CI): its headings are wider in Linux fonts. A heading no longer takes part in the bar's width (`w-0 min-w-full`) and wraps instead. Guarded by app-shell.spec, which widens the headings on purpose.

## 2026-12-28: Start from a spec asks for the missing values (B-246, step 1)

`startspec.Options.Values` writes values the user gave into the new `environments/local.yaml`, so more GET and HEAD operations get a smoke step. A credential is accepted only as `${NAME}`, unknown names and values with control characters or `{{` are refused, and nothing is accepted when the folder already has a local environment. Fields in the dialog; `--var` on `clrsig init --smoke` (surface snapshot updated: an addition). No file format change. Steps 2 (try before keeping) and 3 (list to detail) are not built.

About > Legal (B-239): each dependency's address was cut off. It is now the short name as a link that opens the page, with the full address as its tooltip; the dialog is 600px. Guarded by AboutDialog.test and about.spec.

How to fix has **Copy for the provider** (B-243, part): the finding as a plain message for whoever owns the API, built in FixPanel from the same texts the panel shows. Guarded by FixPanel.test and spec-panel.spec. Not done: a text per rule saying what a finding means for calling code.

## 2026-12-28: an empty imported body lists its fields (B-047)

`openapi.GenerateRequestFiles` (Import OpenAPI, Start from a spec, `clrsig generate`; Swagger 2.0 import always) lists every writable property when the required-and-sampled rule would give an empty JSON or form body. `GenerateRequests`, which conformance sends from, is unchanged. Start from a spec adds the listed names to the values it says are needed. Guarded by bodystub_files_test and startspec's values_test. Risk: an operation that accepted `{}` now needs the lines removed.

## 2026-12-28: the request body against the spec (B-168)

`openapi.Spec.GuideBody` (operation by method and path, top-level fields, unknown names, body-only validation so a wrong parameter cannot hide a body fault, nothing checked while a variable has no value) and `ConformanceService.CheckBody` / `ViewBodySpec`, which use the workspace's main spec, read again when a file changes and once for an address. `BodyGuide.tsx` shows it under the editor. Nothing is sent or changed. Guarded by bodyguide_test, body_guide_test, BodyGuide.test and body-guide.spec. Not done: nested fields, scenario steps, parameters, a command-line counterpart. Not tried in the real app.

## 2026-12-28: first-time user check, N-01 to N-04

From `docs/reports/check-2026-12-28.md`. **N-01:** the scenario header kept its own environment choice after the shared picker was put beside Run, and the run used the hidden older one. `ScenarioViewer` now runs against the active environment only. Behaviour change: two scenario tabs can no longer have different environments. **N-02:** `CreateWorkspace` chooses `environments/local.yaml`, with the same helper as Start from a spec. **N-03:** labels on the Conformance page only; the JSON fields and reports are unchanged. **N-04:** `assertionText` puts the field, header or `status` before the message for the app; reports already print the assertion's name first and are unchanged. Guarded by ScenarioHeaderBar.test, ScenarioViewer.test, scenarios.spec (the environment a run gets), new_workspace_test, assertion_text_test and conformance.spec.

## 2026-12-28: first-time user check, N-05 to N-12

`firstFailure` gives a batch run's row its reason (explanation, error, assertion, then spec violation). `offerTips` remembers the first workspace in local storage. The Workspace page shows a spec's path from the workspace; the stored spelling, which keys coverage, is unchanged. `executor.FetchError` words the known causes of a failed download and keeps the original error in the chain; used wherever a spec is read from an address except Find a spec. `application.CheckBaseURL` is shared by `init`, `conform`, the MCP server and the Conformance page; an address with a `{{variable}}` is let through. Risk: a `baseUrl` without a scheme in `clrsig.yaml` now ends with exit 2; before, every request failed. Guarded by firstFailure.test, RunnerTab.test, WorkspaceTab.test, ScenarioViewer.test, App.test, tips.spec, fetch_error_test, base_url_test and conform_base_url_test.

## 2026-12-28: first-time user check, N-13 to N-21

Hover buttons of the scenario and request rows float over the row's end instead of keeping room. `coverage.Share` and `share` round a half to the even number (62.5 and 37.5 give 62 and 38), in the app and the reports. The validator records at least 1 ms for a response, because 0 means no time. `versionCmd` is hidden, so the guides keep to `--version`; the surface snapshot has an addition. The Help window gives headings the ids GitHub does. README's sample is real output. Guarded by anchors_test (every in-page link of the help pages and the README), version_test, outcomes_test, coverage-report.test, HelpPanel.test, WorkspaceTab.test and scenarios.spec.

After the check, same day: a scenario step not sent for want of a value no longer advises `--var` in the app (`Runner.WithValueHint`), and the scenario header keeps the environment and **Run** together when it wraps. Guarded by missing_value_hint_test and scenarios.spec.

## 2026-12-28: one layout for results

Agreed with the owner after a look at the interface. `Verdict` is the shared headline of Run Results, Conformance, Coverage, Spec Report and Agent Readiness; failures follow it, and what passed is folded when something failed. Conformance keeps its page title after a run and drops the project-file note, whose settings the summary line shows. A low coverage share is no longer red or amber. `StepDetailPane` opens Result when a run ends, also when it was started from Setup, where a failed step used to open on its definition. Scenario header: YAML, CLI and coverage moved to a menu, statistics open from the verdict. `MainSpecSection` gets the main spec from the Workspace page, so a spec that is both main and named by scenarios is listed once. No change to files, reports or `clrsig`. Guarded by the tests of these components, scenarios.spec and workspace.spec.

## 2026-12-28: the spec's example for a path parameter in Conformance (B-247)

`GeneratedRequest.PathValues` holds the spec's values for GET and HEAD; the request keeps its `{{name}}`, so `withPathValues` can let a defined value win. 404 and 410 give `OperationResult.ExampleNotFound` with `Blocked` set (CS-RUN-057): it fails the run like a missing value, is not covered, and a baseline treats it as not checked. JSON: `counts.notChecked`, and `fromSpec` in `--list`, both only when present. Behaviour change: an operation that was not sent can now pass or show a real violation. Risk: a server that answers 400 or 403 to the example, where the spec does not declare it, is a failure. Not done: negative probes, methods other than GET and HEAD. Guarded by path_example_test, ConformanceTab.test and conformance.spec.

## 2026-12-28: Version 0.33.0 prepared

The owner asked for the release. Version, release notes (shortened from the draft of the same day, which stays as it was) and Action references moved to 0.33.0. Tagged when CI, the macOS tests and the vulnerability scan pass on the release commit. After it: the sandbox expectations (CS-RUN-057 can replace CS-RUN-001 for a read whose path has an example) and the course notes; the website waits for the owner.

## 2026-12-28: `clrsig conform --workspace` adds its run to Coverage (B-008)

- **What and why:** the app could add a Conformance run to Coverage and the command line could not. The rule moved from the desktop service to `packages/core/application/conform_coverage.go`, which both call, and `conform` has `--workspace`/`-w`. Get CLI command carries the tick box as `-w .`.
- **Guarded by:** `apps/cli/conform_workspace_test.go`, the desktop coverage tests, a `cliValues` test, the surface snapshot.
- **Behaviour:** none without the flag. It never changes the exit code. A run filtered by `--tags`, `--paths` or `--changed-against`, or one that checked nothing, is not added.
- **Not done:** not released; the user-facing change log line is written with the release.

## 2026-12-28: `clrsig run --name` runs selected scenarios (B-022)

- **What and why:** running "the login ones" meant naming each file. `--name` takes patterns (`*`, `?`, case ignored) matched against the file name without extension or the title. The matching is `scenario.NameFilter` in the core.
- **Guarded by:** `packages/core/scenario/select_test.go`, `apps/cli/run_name_test.go`, the surface snapshot.
- **Behaviour:** none without the flag. Matching nothing exits 2. A note on stderr says how many were selected. `--seed` gives a selected scenario the same values as in a full run.
- **Not done:** tags (they change the file format); not released, and the user-facing change log line is written with the release.

## 2026-12-28: How to fix says what a spec finding means for callers (B-243)

- **What and why:** How to fix assumed the spec is the reader's. Each of the 10 spec checks now has one owner-approved sentence, shown as **If you only call this API**. The sentences are in `packages/core/openapi/callers.go`.
- **Guarded by:** `callers_test.go` (a spec check without a sentence fails), the desktop spec report test, a panel test (shown, and not in the message for the provider).
- **Behaviour:** Spec Report only. **Copy for the provider** and the downloaded reports are unchanged.
- **Not done:** Agent Readiness (phase 2); not released, and the user-facing change log line is written with the release.

## 2026-12-30: `clrsig grpc`, the first Agent Interoperability check (IOP-010 to IOP-013)

- **What and why:** the first part of Protocol Contract Validation: host name, TCP, TLS and certificate, HTTP/2, and whether the address answers as gRPC, one step after the other (`packages/core/interop`, `interop/grpccheck`). It speaks the probe itself over `net/http`, because a gRPC client library reports a web server's 404 as `UNIMPLEMENTED`. It calls a method that does not exist, so nothing runs on the server. New checks `CS-GRPC-001` to `008`.
- **Guarded by:** `interop/grpccheck/check_test.go` against real local servers, `apps/cli/grpc_test.go`, the surface snapshot (additive).
- **Dependency:** `google.golang.org/grpc` is required by the core, so far only by tests, so the binaries do not link it yet. The CLI module's `go.sum` moved `golang.org/x/net` and related versions up.
- **Not done:** the contract and calls (phases 2 and 3), the desktop page and the CLI Command Builder entry (phase 4); not released.

## 2026-12-30: `clrsig grpc` reads the contract (IOP-020 to IOP-023)

- **What and why:** "a gRPC server is there" says nothing about what it offers. The contract comes from `--proto` files, `--descriptor-set` or server reflection (`v1`, else `v1alpha`); with files and reflection both, differences are reported (field numbers and types, streaming shape, missing services and methods). New checks `CS-GRPC-009` to `014`. Reflection off is not a failure.
- **Guarded by:** `interop/grpccheck/contract_test.go` against real local servers, `apps/cli/grpc_test.go`, the surface snapshot (additive).
- **Dependencies:** `google.golang.org/grpc`, `google.golang.org/protobuf` and `github.com/bufbuild/protocompile` are now linked: `clrsig` for Windows grew from about 34 MB to 43 MB.
- **Behaviour / limits:** the comparison is with what the server says about itself, not with what it does. No credentials can be sent, so a server that protects reflection is reported as not described.
- **Not done:** calling methods (phase 3), the desktop page (phase 4); not released.

## 2026-12-30: `clrsig grpc --call` (IOP-030 to IOP-032)

- **What and why:** reading a contract does not show that anything works. `--call package.Service/Method` sends one unary request written as JSON (`--data`); success, an error status, a missed deadline, a reply that cannot be read and a reply with undeclared data are different results (`CS-GRPC-015` to `019`). `--metadata-env` sends credentials to reflection and to the call.
- **Guarded by:** `interop/grpccheck/call_test.go` against real local servers, `apps/cli/grpc_test.go`, the surface snapshot (additive).
- **Safety and redaction:** nothing is called without `--call`. Metadata values are never written, and are masked when a server repeats them. The reply is in the report only with `--show-reply`, through the existing masking rules (`redact.Excerpt`).
- **Behaviour / limits:** streaming methods cannot be called. An error status fails the run even when it is what a negative test wants: there is no expected-status option. Masking is by shape and name, so a secret in an ordinary field can still show with `--show-reply`.
- **Not done:** the desktop page (phase 4); not released.

## 2026-12-30: the desktop page for Agent Interoperability (IOP-040 to IOP-044)

- **What and why:** the Agent Readiness entry is now **Agent Interoperability**, with a sidebar: **gRPC** under **Protocols**, and **Agent readiness** (the schema check, unchanged). The sidebar was chosen over tabs inside the page because more protocols are coming. `GrpcService` is a thin wrapper over `grpccheck`, so the page and `clrsig grpc` give the same findings. The report has a Markdown form (`--format markdown`, and a download beside JSON), and the CLI Command Builder knows `grpc`.
- **Guarded by:** `wails/grpc_service_test.go`, `InteroperabilityTab.test.tsx`, `e2e/.../interoperability.spec.ts`, `clibuild.TestBuild_Grpc`, the catalog parity test.
- **Safety:** a method is called only by **Call method**; **Check** sends none even when one is filled in. Files are read only when chosen in a dialog or inside the workspace. Metadata values are typed into a password field and never saved. A downloaded report holds the reply when **Show the reply** was ticked, masked as in the CLI.
- **Behaviour change:** the left bar entry is renamed, is no longer under **Spec Review** and is set apart by a line; the bar is a few pixels wider when expanded. The schema check is one click further (**Agent readiness** in the sidebar). The internal id `agentreadiness` is kept, so saved settings still apply.
- **Not done:** `.proto` files, import folders and metadata are not offered by the CLI Command Builder; typed fields on the page are not saved between sessions; not tried against a third-party agent; not released.

## 2026-12-30: `clrsig mcp` serves MCP 2026-07-28 (IOP-115)

- **What and why:** the newest MCP version has no handshake, so a client that speaks only it could not connect. The server now answers `server/discover` and requests that carry their version in `_meta`, and still answers `initialize`.
- **Guarded by:** `apps/cli/mcp_versions_test.go`.
- **Behaviour change:** `initialize` answers with the version asked for (`2025-11-25`, `2025-06-18`, `2024-11-05`) or `2025-11-25`, not always `2024-11-05`. Tools, their limits and their replies are unchanged.
- **Not done:** not tried against MCP Inspector or an agent app; not released.

## 2026-12-30: `clrsig mcp check` (IOP-111)

- **What and why:** the second protocol of Agent Interoperability. It reaches an MCP server over Streamable HTTP, speaks `2026-07-28` or falls back to `initialize`, and reports how a missing method, a missing credential and a foreign `Origin` are answered (`CS-MCP-001` to `015`). Name, TCP and TLS steps moved to `interop/reach`, shared with gRPC.
- **Guarded by:** `interop/mcpcheck/check_test.go`, `apps/cli/mcpcheck_test.go`, sandbox agents `mcp`, `mcpold`, `mcpauth`, `mcpcareless`; the surface snapshot (additive).
- **Safety:** no tool is called. A redirect is not followed. Header values, the session ID and query values are masked in the report.
- **Found on a real server:** an error whose `data` is a plain string made the first version discard the whole answer and report a correct server as wrong. Fixed, with a test.
- **Not done:** tools, resources and prompts (phase 2), calling a tool (phase 3), the desktop page (phase 4), stdio, OAuth; GitHub not tried yet; not released.

## 2026-12-30: `clrsig mcp check` lists what a server offers (IOP-112)

- **What and why:** tools, resources and prompts, page by page; findings on tool definitions; `--save-list` and `--expect` to see that a server changed (`CS-MCP-016` to `025`). The gRPC screen's help now shows the `clrsig` commands for its examples.
- **Guarded by:** `interop/mcpcheck/check_test.go`, `apps/cli/mcpcheck_test.go`, `InteroperabilityTab.test.tsx`.
- **Safety:** still nothing is called, read or fetched beyond the lists. Header values are masked in the report and in a saved list.
- **Behaviour change:** the report has `offer`; a server with a tool that has no input schema now fails.
- **Limits:** the comparison reads types, properties, required names, array items and enum values; any other schema change is reported as "changed", not as breaking. GitHub refused without a token, as expected; its tools are not yet listed. Not released.

## 2026-12-30: `clrsig mcp check --call` (IOP-113)

- **What and why:** listing tools does not show that one works. `--call <tool> --data <JSON>` calls it; a JSON-RPC error, a tool error, no reply in time, a result that does not fit the `outputSchema` and a question back are different findings (`CS-MCP-026` to `031`).
- **Guarded by:** `TestCallingATool`, `TestMCPCheckCallFlags`; tried on the two demo servers.
- **Safety and redaction:** nothing is called without `--call`, and a name the server does not list is not sent. The reply is in the report only with `--show-reply`, masked; a schema finding names the field and types, not the value.
- **Limits:** the schema is checked with the existing kin-openapi (JSON Schema 2020-12); one with references is reported as not checked. A question from the server is not answered. Not released.

## 2026-12-30: MCP screen under Agent Interoperability (IOP-114)

- **What and why:** **Protocols → MCP** in the desktop app: the checks of `clrsig mcp check`, calling a tool with its own button, saving and comparing a tool list, and help with two public demo servers and the commands. `mcp check` is in the CLI Command Builder. What the gRPC and MCP screens and services share is now in one place (`InteropParts.tsx`, `lib/interopStyles.ts`, `interop_common.go`).
- **Guarded by:** `mcp_service_test.go`, `InteroperabilityTab.test.tsx`, `interoperability.spec.ts` (mocked bridge).
- **Safety and redaction:** nothing is called without **Call tool**; filling an example empties the form first; files are read only when chosen or in the workspace; a saved tool list is masked in the core for both callers.
- **Limits:** the screen was not tried by hand in the built desktop app. No OAuth. Not released.

## 2026-12-30: the commands in the gRPC and MCP help copy on a click

- **What and why:** they had to be selected by hand. Both use `Command` in `InteropParts.tsx`, which says **Copied** or **Could not copy**.
- **Guarded by:** `InteroperabilityTab.test.tsx`, `interoperability.spec.ts`. Not released.

## 2026-12-30: `clrsig mcp check` and `clrsig grpc` show what they are waiting for

- **What and why:** both waited with a blank screen, although other commands show a waiting line; the owner stopped a run thinking it hung. The line names the step and the limit for each step.
- **Guarded by:** `TestAgentChecksSayWhatTheyWaitFor`.
- **Limits:** as for other commands, the line appears after a second and only when the error output is a terminal (not in Git Bash's own window). Not released.

## 2026-12-30: `clrsig mcp` no longer waits silently on a mistyped command

- **What and why:** `clrsig mcp check <url>` on 0.33.0, which has no `check`, started the stdio server and waited with a blank screen. `mcp` now takes no arguments, and says it is waiting when a person typed it. The help on the gRPC and MCP screens says the commands need the same version as the app.
- **Guarded by:** `TestMCPServerRefusesAnUnknownSubcommand`.
- **Behaviour change:** `clrsig mcp <anything>` that was ignored is now an error. An app configured with an extra word after `mcp` would stop starting. Not released.

## 2026-12-30: the help commands with JSON work in Command Prompt too

- **What and why:** the owner pasted one into Command Prompt and got `accepts 1 arg(s), received 2`. The help now gives each such command for PowerShell or bash and for Command Prompt, and the CLI names the cause.
- **Guarded by:** `TestSplitDataSaysWhy`, `InteroperabilityTab.test.tsx`; the Command Prompt form was run against the mockmcp demo. Not released.

## 2026-12-30: `--arg name=value` for `clrsig mcp check` and `clrsig grpc`

- **What and why:** JSON on the command line is quoted differently in every shell; the owner's `--data` failed in Command Prompt and then in Windows PowerShell 5.1. `--arg` needs no quoting. The values take the type the tool's schema or the message declares. The help uses it, replacing the per-shell lines of the entry above.
- **Guarded by:** `TestArgNeedsNoQuoting`; run in Command Prompt, Windows PowerShell 5.1 and PowerShell 7.
- **Limits:** top-level fields only; use `--data` with a file for nested ones. Not released.

## 2026-12-31: the try-it help shows one public server at a time

- **What and why:** with more live MCP and gRPC servers to come, one list of all their examples would be hard to read. A **Server** list picks one; both screens use `TryServers.tsx`, so a server is added as data.
- **Guarded by:** `InteroperabilityTab.test.tsx`, `interoperability.spec.ts`. Not released.

## 2026-12-31: `clrsig interop` runs every agent check at once (IOP-109 phase 1, IOP-101)

- **What and why:** each check asked for the agent again. One address now runs MCP, gRPC and, with `--spec`, Agent readiness, under one verdict (`interop/overview`). The readiness JSON moved from the CLI to `reporting.AgentJSON`, unchanged.
- **Guarded by:** `interop/overview/overview_test.go`; new checks `CS-INTEROP-001`, `002`.
- **Safety:** nothing is called. Headers go to gRPC only when it is expected or the address is `host:port`.
- **Limits:** no certificate, contract or saved tool list options beyond the global TLS flags; no desktop page yet. Not released.

## 2026-12-31: **Overview** screen under Agent Interoperability (IOP-109 phase 2)

- **What and why:** the desktop side of `clrsig interop`: the agent is given once; the summary is a matrix of protocols against questions; **Open** fills a protocol's screen. It is now the first screen of the area, in place of gRPC.
- **Guarded by:** `overview_service_test.go`, `InteroperabilityTab.test.tsx`, `interoperability.spec.ts` (mocked bridge).
- **Safety:** nothing is called, and **Open** runs nothing. The token is not saved and not in a report.
- **Limits:** not tried by hand in the built desktop app. Not released.

## 2026-12-31: the gRPC check asks the standard health service (IOP-110)

- **What and why:** it was only listed. When the server lists `grpc.health.v1.Health`, `Check` is asked for the server as a whole; not serving and not answering are warnings (`CS-GRPC-020`, `021`). A **Health** row is in the Overview matrix.
- **Guarded by:** `TestHealthService`.
- **Behaviour change:** the check now calls one method without being told to. The guides say so. Metadata given for the check goes with it.
- **Limits:** only the server as a whole, not each service; `Watch` is not used. No sandbox agent offers it. Not released.

## 2026-12-31: help on the Overview screen

- **What and why:** it was the only screen of the area without one. **Try it on a public server** fills in one of three demo agents, one at a time, and shows the `clrsig interop` command.
- **Guarded by:** `InteroperabilityTab.test.tsx`, `interoperability.spec.ts`. Not released.

## 2026-12-31: CI failures of the Agent Interoperability branch

- **What and why:** first run on all platforms. New guide examples did not say how they are tested (now marked `not run`: they call servers that are not ours). With Linux fonts the left bar is 203 px wide for "Agent Interoperability"; the browser test limits are now 208 px for the bar and 240 px for the URL field.
- **Behaviour change:** on Linux the bar is about 11 px wider than designed, and the URL field that much narrower.
- **Not done:** shortening the name on the bar; that is the owner's decision.

## 2026-12-31: A2A check, `clrsig a2a check` (IOP-103, phases 1 to 3)

- **What and why:** the third protocol of Agent Interoperability. `packages/core/interop/a2acheck` reads the agent card, probes the interface with `GetTask` for a task that does not exist, checks access, and sends one message only with `--send`. A2A 1.0 and 0.3; JSON-RPC, and HTTP+JSON for 1.0. No new dependency.
- **Guards:** `a2acheck` tests against a local agent (credential only to the given host, nothing sent unasked); CS-A2A-001 to 026 in `checks` and What We Check; CLI, surface snapshot and guide tests.
- **Changed with it:** check ID areas may now contain a digit (`A2A`).
- **Not done:** the screen, the Overview column and `clrsig interop` (phase 4); no real agent has been tried (the sandbox has six A2A agents, all answering as expected), so only our reading of the specification is proven.

## 2026-12-31: protocol versions in reports, and the A2A screen (IOP-103 phase 4)

- **What and why:** versions of MCP, and of A2A, are not compatible with each other (owner). Reports have `versions` (additive, `schemaVersion` still 1): spoken, refused and which clients cannot connect. MCP tries each published version; A2A reports what the card declares. New screen **Protocols, A2A**; Overview and `clrsig interop` have an A2A column.
- **Behaviour change:** `clrsig mcp check` sends up to three more `initialize` requests, each closing its session. `interop` also reads the agent card of the address's host, with your headers.
- **Guards:** version tests for both protocols, overview tests with an A2A agent, desktop service and browser tests.
- **Not done:** gRPC has no version to report; no real A2A agent tried.

## 2026-12-31: saved agents and what changed (IOP-117)

- **What and why:** an agent is saved once (`agents/<name>.yaml`, no secrets) and run again with `clrsig interop --agent` or from Overview; `--write-baseline` or **Save as baseline** records its state, and later runs say what changed (CS-INTEROP-003 to 009). New format, in `format-spec.md`. `packages/core/interop/agentfile` and `overview/baseline.go`.
- **Choice made:** a baseline does not accept findings, unlike `conform --baseline`: old findings still fail the run.
- **Guards:** file, comparison, CLI, desktop service and screen tests.
- **Risk:** an agent file from someone else chooses which environment variables are sent where; the guides say to read it first.

**2026-12-31, Agent Interoperability: Discovery and Capability (IOP-119).** The MCP and A2A checks now compare what an agent claims with what answers (MCP also asks once for a list it did not declare; A2A asks about a task that does not exist, or for the extended card), and name what another agent is missing (CS-DISC-001..005). A new page shows the results of the last checks; Overview has a row "Claims hold", and a saved agent's baseline records capabilities. Guarded by `TestWhatIsNotDeclaredIsFound`, `TestClaimsAreTried`, the InteroperabilityTab test and a Playwright test. Behaviour change: a false claim is a failure, and tools with undescribed arguments now warn. Not done: how servers that are not ours answer the A2A probes is untried; an unclear answer is "not checked".

**2026-12-31, Agent Interoperability: REST and WebSocket (IOP-104, IOP-105).** Two protocol checks (`restcheck`, `wscheck`, shared `httpcheck`), `clrsig rest check` and `clrsig ws check`, a screen each, and both in Overview and saved agents (`expect` accepts `rest` and `websocket`). Protocols are listed from the most to the least common. No new dependency: WebSocket is written on the standard library, and `CLAUDE.md` now allows it in Agent Interoperability only. Guarded by the two packages' tests, the InteroperabilityTab test and a Playwright test. Behaviour change: Overview reports five protocols; REST is counted only with a spec, with JSON and nothing else answering, or when expected. Not done: tried only against servers of our own; no message contract for WebSocket.

**2026-12-31, Agent Interoperability: Schema and Data (IOP-120).** A shared schema checker (`interop/schemacheck`) reads MCP tool schemas and the operations of the OpenAPI spec the REST check finds (CS-SCHEMA-001..006, 008); A2A names skills with uncommon media types (007). A new page, an Overview row, and saved-agent baselines that record input types (`inputs`). Guarded by the schemacheck tests, the REST, A2A and baseline tests, the InteroperabilityTab test and a Playwright test. Behaviour change: a contradictory schema or a broken reference is now a failure. Not done: data actually exchanged is not validated; the date rule is a heuristic; references to other documents are not followed.

**2026-12-31, Agent Interoperability: Identity and Security (IOP-122).** All five checks send a made-up token to a server that refuses a caller without one (CS-SEC-001), read the caller's own JWT locally (005 to 008), and MCP and REST read published sign-in metadata (002, 003). A2A names undefined schemes (004); gRPC now has an Access step (009 when open). New page; the Overview row "Access and safety" is split into "Identity and access" and "Safety". Guarded by the seccheck tests, the REST, A2A and gRPC tests and the screen tests. Behaviour change: a check can now send one extra request with an invalid token, which a server may log. Not done: signatures, comparing identities, OAuth sign-in.

**2026-12-31, Agent Interoperability: Invocation and Execution, MCP (IOP-123).** A saved agent can list `calls` (format-spec), run from a new page or `clrsig interop --agent … --calls`; each is judged against what was expected, the output schema and expected text, and wrong input is tried on read-only or ticked tools (CS-CALL-001 to 006). Overview has the row "Calls work". Guarded by the mcpcheck, agentfile, Wails service and screen tests. Behaviour change: this is the first feature that calls several tools; it calls only the ones listed, and only when asked. Not done: REST, gRPC and A2A; a run through Overview still calls nothing.

**2026-12-31, Invocation and Execution: REST, gRPC and A2A (IOP-123).** `interop/invoke` runs a saved agent's calls through each protocol's check, judged alike (interop.CallRecorder). REST paths go under the spec's first server path on the agent's host; a method other than GET or HEAD needs `changesData` and, on the command line, `--allow-writes`. A2A tasks still at work are polled; CS-CALL-007 says when one does not end. Wrong input is not sent to gRPC or A2A, and the report says why. Guarded by the invoke tests and the screen tests. Not done: streaming methods beyond what a single call does, files or non-JSON bodies, request headers per call.

## 2026-12-31: Lifecycle and Resilience, the probes that call nothing (IOP-124)

- **What:** the MCP, A2A, WebSocket and gRPC checks now try sessions that are made up or closed (MCP), cancelling a task that does not exist (A2A) and one message nobody can read followed by a normal request. New **Lifecycle & Resilience** page and Overview row **Lifecycle**. `CS-LIFE-001` to `006`.
- **Why:** the sixth validation area; an agent can pass a single request and still fail at what comes after it.
- **Guarded by:** `TestLifecycle` in `mcpcheck`, `a2acheck`, `grpccheck` and `wscheck`, unit and browser tests, sandbox agents `mcpsessions`, `a2aloose`, `wsloose`.
- **Behaviour change:** each check sends a few more requests; a server may log the broken message as an attack. A check stopped early lists Lifecycle as not checked.
- **Not done:** sending a call twice and cancelling a running task (the proposal's steps 2 and 3); nothing tried against a real agent.

## 2026-12-31: Lifecycle and Resilience, send a call again (IOP-124)

- **What:** a saved call can be sent a second time when it succeeds (`again`), with a field that must not change (`same`) and one `Idempotency-Key` for both (`idempotencyKey`). MCP, REST, gRPC and A2A; an A2A retry keeps its `messageId`. `CS-LIFE-007` to `009`.
- **Why:** a client that loses a reply sends again; an agent that does the work twice is not safe to work with.
- **Guarded by:** `TestSendAgain` and its companions in `interop/invoke`, unit and browser tests.
- **Behaviour change:** agent files may hold the three new fields; an older build refuses them as unknown.
- **Risk:** it repeats real work by design. Only calls marked for it are repeated, and the form says so.
- **Not done:** whether a thing was done twice inside the agent cannot be seen when the reply does not change.

## 2026-12-31: Lifecycle and Resilience, cancel an A2A task (IOP-124)

- **What:** an A2A call with `cancel: true` asks for the task before it is done (`returnImmediately`, `blocking: false` in 0.3), cancels it and watches it briefly; a task that finished first is asked whether it refuses the cancel. `CS-LIFE-010` to `013`.
- **Why:** a caller has to be able to stop work, and to trust that it stopped.
- **Guarded by:** `TestCancel` in `interop/invoke`, unit tests, sandbox agents `a2a` and `a2aloose` (message `work`).
- **Not done / risk:** the field names and error code come from a summary of the A2A specification and are not yet tried against a real agent.

## 2026-12-31: Agent Interoperability check, false results (A-01 to A-03)

- **What:** Overview takes an agent for unreachable only when the host name, the TCP connection or TLS failed, not for any finding numbered 001 to 003. A made-up token is "refused" only on `401` or `403`, and an MCP server whose generation is not known is asked in both. An A2A card with no interface this check speaks is "could not check" (`a2a check` exits 1). Overview keeps the identity findings of a protocol that refused access, and the result pages keep its report.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): agents with faults read as unreachable, and one that takes any token passed.
- **Guarded by:** `overview` tests (first layers, a careless server, a card only), `TestOnlyARefusalRefusesAMadeUpToken`, `TestACardWithNothingToSpeakFails`, unit and browser tests; sandbox agent `a2agrpc`.
- **Behaviour change:** an A2A agent with only such interfaces now fails a pipeline; JSON reports gain `couldNotCheck`, and Overview the result `not-spoken`.
- **Not done:** A-04 to A-28 of the same report.

## 2027-01-01: Agent Interoperability check, credentials and saved calls (A-04, A-10, A-12, A-13, A-28)

- **What:** the protocol screens take over a saved agent's header variables from **Open** and show them; the client certificate is sent only to the scheme and host given (`reach.Transport`); a late answer about another agent is ignored on Invocation & Execution; unsaved calls are asked about before another agent is chosen. One slow unit test has more time.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): Open dropped the credential without a word, another host could ask for the certificate, and calls could be saved into the wrong agent's file.
- **Guarded by:** `TestProtocolScreensReadHeadersFromVariables`, `TestTheClientCertificateStaysWithTheHostGiven`, unit and browser tests.
- **Behaviour change:** an A2A or sign-in host other than the given one gets no client certificate, so one that requires it now refuses.
- **Not done:** A-05 to A-09, A-11, A-14 to A-24, A-26 and A-27 of the same report.

## 2027-01-01: Agent Interoperability check, call results (A-05 to A-07, A-15)

- **What:** a check that was asked for and could not be made leaves the call **Not checked**, counted on its own, and fails a pipeline; a server fault (MCP `-32603` or 5xx, gRPC `INTERNAL`, `UNKNOWN` or `DATA_LOSS`, A2A `-32603` or 5xx) is not a refusal; A2A and gRPC replies are judged whole and cut only for showing; the result pages say when a call or message was sent.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): calls read as passed when nothing was compared or the server crashed, and long replies failed.
- **Guarded by:** `TestACheckThatCouldNotBeMadeIsNotAPass`, `TestAServerThatBreaksHasNotRefused`, `TestA2ARepliesAreJudgedWholeAndFaultsAreNotRefusals`, `TestAFaultIsNotARefusal`, `TestALongReplyIsJudgedWhole`, unit and browser tests.
- **Behaviour change:** `--calls` now exits 1 for such calls; calls that passed on a crash now fail.
- **Not done:** A-08, A-09, A-11, A-14, A-16 to A-24, A-26 and A-27 of the same report.


## 2027-01-01: Agent Interoperability check, other wrong results (A-08, A-09, A-11, A-14)

- **What:** gRPC Access, the made-up token and Lifecycle fall back to the older reflection, and Access is listed as **Not checked** when nothing could be asked; a connection without TLS is a warning for all five protocols, except to this computer; **Run again** also works for gRPC, and refreshes the screen that made each result.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): two checks were silently missing, plain HTTP warned on two protocols of five, and screens showed an older run than the one saved or downloaded.
- **Guarded by:** `TestOlderReflectionSaysWhoGetsIn`, `TestNothingToAskWhoGetsIn`, `TestWithoutTLS`, a unit test and a browser test of Run again.
- **Behaviour change:** MCP, gRPC and A2A over an unencrypted connection to another computer now warn; REST and WebSocket no longer warn on this computer. A run failing on warnings may change either way.
- **Not done:** A-16 to A-24, A-26 and A-27 of the same report.

## 2027-01-01: Agent Interoperability check, the screens (A-16 to A-24)

- **What:** findings stand above the Overview table, which has columns and rows only for what is there; a passed step with a finding reads **Note**; a running check says what it waits for (`interop:doing:<kind>`); the app words the checks' advice for its screens (`interop_words.go`); the side panel has a **Results** group and page titles match its entries; Why and Fix are separate lines; every protocol screen has a **Token** field; five protocol columns fit 900 x 600.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): problems were below the fold, notes looked like good news, long waits looked like a hang, and the app named command-line flags.
- **Guarded by:** `TestTheAppGivesNoCommandLineAdvice`, `TestAReportIsPutInTheWordsOfTheApp`, unit tests, and browser tests at 1280 x 800 and 900 x 600.
- **Behaviour change:** the CLI's advice for an A2A interface on another host now names `clrsig a2a check --allow-host`. In the app a typed token replaces a typed Authorization header.
- **Not done:** A-26 and A-27 of the same report. The progress line was not watched in the native app.

## 2027-01-01: Agent Interoperability check, before merge (A-26, A-27)

- **What:** the gRPC proposal, the backlog and `CLAUDE.md` say what is built and list all the screens; the lines of this file that `main` has are back to their endings on `main`.
- **Why:** [the check of 2026-12-31](../reports/check-2026-12-31.md): status lines disagreed, and `688dfa0e` had rewritten the file's line endings, which hid what the branch adds.
- **Guarded by:** nothing; `git diff --numstat main` shows only added lines for this file.
- **Not done:** a real A2A agent and a protected MCP server (IOP-100, IOP-116), before a release.

## 2027-01-01: Agent Interoperability, plan from the concept review (IOP-126 to 130)

- **What:** every report has a scope line (versions, header names and certificate sent, time); the gRPC contract comparison warns (`CS-GRPC-022`) where protobuf still reads a changed type, instead of failing; What We Check has a coverage table for each protocol and the right list of protocols under `CS-INTEROP-002`; the user guide gives the definition and the twelve domains.
- **Why:** [the review](../reports/check-2027-01-01.md): a supported protocol read as a fully tested one, and two statements were wrong.
- **Behaviour change:** a type change such as `int32` to `int64` no longer fails a run; `--fail-on warning` still does.
- **Guarded by:** `TestATypeChangeThatStillReadsIsAWarning`, `TestScopeLineNamesWhatWasSentAndNeverAValue`, `TestEveryInteropReportSaysItsScope`, a Vitest case.
- **Not done:** the coverage table is written by hand, so it can fall behind the checks; a renamed message type is still a failure; the caller against provider check (IOP-107) is not started.

## 2027-01-01: Agent Interoperability, the concept review decided (IOP-135)

- **What:** `CS-LIFE-014` warns when a 429 that arrives during a REST, MCP, WebSocket or A2A check has no `Retry-After`; with the header the step passes and says other results may come from the limit. The user guide says what the area evaluates. A roadmap of the gaps, and an enterprise note for trust and policy.
- **Why:** the owner took the suggestion on each objection in [the review](../reports/check-2027-01-01.md).
- **Guarded by:** `TestALimitAnswerIsReportedWhenOneArrives`.
- **Not done:** gRPC limit answers are not looked at; nothing provokes a limit; a limit during named calls alone is not reported in the calls report.

## 2027-01-01: A2A extended card without a credential (IOP-136, IOP-137)

- **What:** `CS-A2A-027` warns when the extended agent card is given to a caller with no credential. A broken message refused inside a successful HTTP answer is described as such, and the message ID `clrsig` sends is a UUID, so a shown reply no longer masks it.
- **Why:** the first run against the official A2A sample (a2a-sdk 1.1.0) showed all three.
- **Behaviour change:** an agent that serves the card openly now has a warning; `--fail-on warning` fails on it.
- **Guarded by:** `TestTheExtendedCardIsNotForEveryone`.
- **Not done:** not asked where a client certificate is presented; who among signed-in callers may read the card is authorization, which is not tested (IOP-134).

## 2027-01-01: Agent Interoperability, what the book review found in the program (IOP-138 to 141)

- **What:** command line and Markdown print `[note]` for a step that passed with a finding; a saved agent with no baseline says so; the help of `--calls` is corrected; every made-up token check also sends one shaped like a JWT.
- **Why:** a review of the book found that notes read as approval, that a missing baseline was silent, and that a server which parses tokens without verifying them was not caught.
- **Behaviour change:** such a server now fails (`CS-SEC-001`). One more request is sent where a made-up token is tried.
- **Guarded by:** `TestEveryMadeUpTokenMustBeRefused`, `TestAServerThatDoesNotVerifyATokenIsCaught` (REST), `TestASavedAgentWithoutABaselineSaysSo`.
- **Not done:** the forged token is tried end to end for REST only; the other protocols share the same loop. Expiry and audience are not tried.

## 2027-01-01: Overview, what a trial of the real app showed

- **What:** the scope line names a protocol that answered and refused access, not "none answered"; for `host:port`, the advice on a failed TLS step names the `http://` form in place of an option the Overview does not have.
- **Why:** the Overview was run in the desktop app against the practice agents and a silent server.
- **Guarded by:** `TestOverviewScopeAndAdviceAreTrue`.
- **Not done:** the protocols are tried one after another, so a silent web address takes about 50 seconds with the default wait.

## 2027-01-01: US spelling of "canceled" in what a user reads

A reader's check of the book found British spelling in reports. Check titles, report lines, progress and error messages, the response and run log labels, and the help pages now say "canceled" and "canceling". Stored values and protocol words are unchanged: the history column, the `cancelled` JSON field and error kind, `notifications/cancelled`, gRPC `CANCELLED`, and past changelog entries.

- Behavior change: a script that matches the words "the check was cancelled", or a report line with the old spelling, no longer matches. Check IDs are unchanged.
- Guarded by: the existing report, error kind and run log tests.

## 2027-01-02: choosing a test server fills in the form

In the "Try it on a test agent" panels of Agent Interoperability, choosing a server changed only the panel's text and buttons; the form stayed as it was until a button was pressed. Choosing now fills the form with that server's first example, through the same code as the button, so what was typed (a token too) is dropped and nothing is sent. Opening the panel changes nothing. Guarded by `InteroperabilityTab.test.tsx` and `interoperability.spec.ts`.

## 2027-01-02: golang.org/x/net 0.64.0 (GO-2026-7052)

The vulnerability scan on `main` failed after the Agent Interoperability merge: `golang.org/x/net` had a known vulnerability, fixed in 0.64.0. Raised in `packages/core`, `apps/cli` and `apps/desktop/wails` (where `golang.org/x/crypto` moves to 0.60.0 with it). No new dependency. The 0.33.0 release has the older version in its desktop module.

## 2027-01-02: Version 0.34.0 prepared

Release notes, user guide, `wails.json` and the Action references name 0.34.0. The first release with Agent Interoperability, marked experimental. The command surface only gains entries since 0.33.0. Not tagged.
