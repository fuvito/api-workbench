# Agent readiness: is this API ready to be offered to AI agents as tools?

**Status:** In progress: slice 1 built 2026-12-17 and slice 2a (output and safety rules, safety classes) 2026-12-17, neither released; slice 2b (report formats, baseline) and slice 3 (desktop panel, Download) built 2026-12-17, none released · Source idea: `docs/mcp-readiness/clearsignal-mcp-readiness-validation.md` · This proposal covers **phase 1 only** (static analysis of the spec). Later phases are outlined in section 5 and get their own proposals.

## 1. Summary

More teams put an MCP adapter in front of an existing HTTP API, so that AI agents can call its operations as tools. Whether that works well depends on things a spec can show: operations that have clear names and descriptions, inputs an agent can build without guessing, results it can understand, and a clear line between reading and changing data. Today nobody can answer "is this spec ready for that?" without reading it by hand.

Add a deterministic **Agent readiness** report. Given an OpenAPI spec, it runs a set of rules that need no server and no LLM, and reports findings per operation in five dimensions (Discoverability, Input quality, Output quality, Execution reliability, Safety). Phase 1 covers the first three and the static part of Safety; Execution reliability needs a server and is phase 2.

## 2. Goals / non-goals

**Goals**

- One command, `clrsig agent-readiness <spec-file-or-url>`, that reads only the spec, makes no request, and prints findings per operation.
- Each finding has a stable ID, severity, the operation, the evidence (the spec fragment and its line), why it matters for an agent, and how to fix it. The shape matches what Spec report and Spec health already show.
- Safety **indicators** per operation: read-only, changes data, destructive, accepts an arbitrary URL, file upload or download, unbounded result set, no security requirement. Stated as indicators, not verdicts.
- Same report in the desktop app, from the Go core, with Download (HTML, Markdown) like Spec report.
- Machine-readable output for CI (`--format json`, SARIF/JUnit/GitHub like the other commands) and `--fail-on`.

**Non-goals (phase 1)**

- Sending any request to a server (phase 2).
- Mapping operations to MCP tools, or generating an MCP adapter (phase 3 only maps and judges; generating an adapter is not planned).
- Testing an MCP server for protocol conformance (phase 4).
- A numeric score. The source document says to add one only after the rules and weights are tested. Phase 1 reports counts per dimension and a verdict rule (section 4).
- Style rules unrelated to agents (Spectral-style naming and ordering).
- Using an LLM for any finding or for the verdict.

## 3. Requirement review

- **Purposes.** `CLAUDE.md` defines two equal purposes, Contract Validation and Spec Conformance. Agent readiness is neither: it asks whether a spec is good enough to build tools from, not whether a server matches it. It is closest to Spec health (checks of the spec as a document). **Decision needed (open decision 1):** present it as a spec-quality check next to Spec health, not as a third purpose, so the two-purposes rule stays intact. It always needs a spec, so the "missing spec is information" rule does not apply: asking for this report without a spec is a problem, as for Spec Conformance.
- **Naming.** The source file says "MCP readiness"; its text says "Agent Readiness Validation". Proposed: **Agent readiness** in the product (MCP is one way to offer tools to agents, and phase 1 does not touch MCP at all). The directory `docs/mcp-readiness/` keeps its name as the source of the idea. Names of commands and pages in this proposal are provisional until the owner decides.
- **Already in the product.** `clrsig mcp` makes Clear Signal itself an MCP server (agents call `conform`, `run_scenario`, ...). That is the opposite direction and is unaffected. The two must not be confused in docs: this feature is about *your* API, not about Clear Signal's tools.
- **Overlap with Spec health and Spec report** (`openapi.Lint`, `openapi.Inspect`, CS-SPEC-001/002/003/005/006). Some source rules are already there (broken examples and defaults). Those stay where they are and are not repeated; the agent-readiness rules are new IDs. The report may show the CS-SPEC findings as context but does not count them again.
- **Architecture.** Rules go in a new package `packages/core/agentready` (or a file group in `openapi`, see open decision 2) that depends on `openapi` and `checks`. The CLI and app call it through `application`. No Wails, React or Cobra in the core. No new dependency: the spec is already parsed by kin-openapi.
- **Locked stack.** Nothing outside it in phase 1. Phase 4 would need the Node-based official MCP conformance tool or our own MCP client; that is a stack decision and is parked (section 5).
- **Out of scope list.** Not touched: no AI-generated tests, no mock server, no GraphQL/gRPC. Deterministic rules are not "AI-generated tests".
- **File format contract.** Phase 1 adds no project file and no field in a request, scenario or environment file. It adds a JSON report, which falls under the frozen-surface rules (`2026-12-09-frozen-cli-surface.md`): the new command and its report shape must be in the snapshots, and the command is marked **experimental** (not promised in 1.x) until the rules settle (open decision 4). `format-spec.md` does not change.
- **Size.** Medium for phase 1: one rules package, one command, one app panel, catalog and docs. Large across all four phases.
- **Not unnecessary?** Existing lint rules check that a spec is *valid and consistent*; none checks that it is *usable by an agent* (descriptions, constraints, safety classification). A smaller alternative, adding a few rules to Spec health, would hide a different question inside an existing one and give no per-operation safety view. Recommendation: build it as its own report, reusing the Spec health plumbing.

## 4. Design

### User experience

```
clrsig agent-readiness <spec-file-or-url> [--format text|json|markdown|html|sarif|junit|github]
                       [--operation <operationId>...] [--fail-on warning|failure] [--baseline <file>]
```

Text output starts with a verdict line, then a table of the operations with their safety class, then findings grouped by dimension, longest groups shortened (full list in `--format json`), the same way Spec report does.

**Verdict rule.** Findings have severity failure, warning or note (the existing `checks.Severity`). The verdict is:

- **Not ready**: at least one failure. Failures are reserved for things that make an operation unsafe or impossible to call correctly (for example a state-changing operation with no declared security, a `GET` declared with a request body, a path parameter without a type).
- **Needs work**: no failures, at least one warning.
- **Ready as far as a spec can show**: only notes. The wording is deliberate: a spec cannot prove the server is safe (the source document says so too).

No aggregate number. A high count of passes can never hide a failure because there is no average.

### Rules in phase 1

New check family `CS-AGENT-nnn`, all starting at **warning** except where noted (rule from the release process: a new check starts at warning, adoption path `--baseline` and `--fail-on`). IDs are assigned when built and added to `checks.All()` and `what-we-check.md` together; the list below is the planned content.

| Dimension | Rule (from source section) | Default |
|---|---|---|
| Discoverability (1.1) | operation has an `operationId`; it is not generic (`process`, `execute`, `manage`, `handle`, `do`); `summary` and `description` present and not a copy of each other or of the operationId | warning |
| Discoverability | two operations with the same method and near-identical summary or schema (heuristic, reported as note) | note |
| Discoverability | one operation both reads and changes, or has `oneOf` bodies that look like several actions (heuristic) | note |
| Input quality (1.2) | every parameter has a type and a description; array parameters have `items`; object parameters have `properties`; request body has a content type; required body properties listed | warning |
| Input quality | free strings with no constraint where one is usual (id-like names without `pattern`/`format`; numeric limits and page sizes without `minimum`/`maximum`) (heuristic) | note |
| Input quality | nested object depth or property count above a limit that is hard for a model to fill in (limit stated in the finding; heuristic) | note |
| Output quality (1.3) | success and error responses have schemas; properties described; date-time fields have a `format`; collections have `items` | warning |
| Output quality | list operation without a documented pagination or limit (heuristic) | warning |
| Output quality | declared error responses use different structures across operations | note |
| Safety (1.4–1.6) | operation changes data (non-GET/HEAD) and has no `security` and no global one | **failure** |
| Safety | `GET`/`HEAD` with a request body; `DELETE` documented as returning a created resource | **failure** |
| Safety | destructive-looking operation (`DELETE`, or path/summary says delete/purge/reset) with no description of the effect | warning |
| Safety | parameter of format `uri`/`url`, or named `url`/`callback`: accepts an arbitrary address | warning |
| Safety | file upload (`multipart`, `format: binary`) or download | note |
| Safety | bulk operation (array body, or `bulk`/`batch` in the path) or unrestricted filter | warning |
| Safety | write operation without idempotency documentation (`PUT`/`DELETE` effects, `Idempotency-Key` for `POST`) | note |
| Safety | long-running operation (`202`, or `callbacks`) without a status operation | note |
| Safety | security requirement differs between operations of one resource without a note why | note |

Each operation also gets a **safety class** from the method and the rules above: read-only, changes data, destructive, or "cannot tell". Section 3.4's finer split (reversible, irreversible, administrative, sensitive) needs knowledge of the application, which a spec does not hold, so phase 1 does not guess it: it shows an indicator and a **manual review** note ("a person should confirm") for the operations in the riskier classes.

Heuristic rules are always notes and say they are heuristic (`detection: heuristic`). Rules with a clear yes/no from the spec are `detection: static`.

### Finding format

Reuse the Spec health issue shape and add what the source asks for: `id`, `title`, `dimension`, `severity`, `operation` (`operationId` and `METHOD /path`), `where`, `line`, `evidence` (the spec fragment, short), `why`, `fix`, `detection` (`static` | `heuristic` | `manual-review`). `Reproducibility` in the source is "the spec file and the rule version" in phase 1 and gets real content in phase 2. The JSON carries a `schemaVersion` for the report, like other reports.

### Architecture

```
openapi (parse, Lint, Inspect)  ←  agentready (rules, classification)  ←  application.AgentReadiness
                                                                         ←  CLI: agent-readiness
                                                                         ←  Wails binding → React panel
reporting (text, json, markdown, html, sarif, junit, github)  ← renders the report
checks (IDs, severities)  ← registered rules
```

Dependency direction as in `CLAUDE.md`: the rules package reads the parsed spec and returns data; it knows nothing about Cobra, Wails or React. Rules are a table of small functions `func(*Operation) []Finding`, each with its ID, so a test can run one rule on a small spec fixture.

### Security

- Reading a spec from a URL follows the existing spec-loading rules (same fetch limits and redirect behaviour as `conform`).
- Evidence excerpts come from the spec, which can hold secrets in examples; they go through the existing redaction (`redact`) like other reports.
- No request is sent, so no production-environment warning applies in phase 1. This stays true until phase 2.

### Data and formats

No project file changes. One new report shape (JSON), with `schemaVersion`. A project file entry for default `--fail-on` and a rule on/off list is **not** added in phase 1 (smaller; a baseline already handles adoption).

## 5. Phasing and acceptance criteria

**Phase 1 (this proposal, three slices; each ships alone)**

1. **Core and CLI, discoverability and input rules.** `clrsig agent-readiness` on a spec prints per-operation findings and a verdict. Accept: a fixture spec with known faults yields exactly the expected IDs, operations and lines; a clean fixture yields "ready"; the command makes no network call (test with a server that fails the test if it is hit).
2. **Output quality and safety rules, safety classes, report formats.** Accept: json, markdown, html, sarif, junit and github formats work; `--fail-on`, `--baseline` and `--operation` behave as in `conform`; the verdict is "not ready" for the failure rules.
3. **Desktop panel, catalog and documents.** Accept: the panel shows the same report as the CLI for the same spec (one core call, no logic in React); Download works; `what-we-check.md` lists every rule and the test that keeps code, catalog and document in agreement passes.

**Later phases (separate proposals, not built from this one)**

- **Phase 2, runtime:** negative inputs, response contract, error behaviour, pagination limits, idempotency and side-effect tests against a **test** server. Reuses the Spec Conformance engine (`conformance`, probes) for valid requests, response checks and negative probes; the new work is idempotency and repeat-call tests, cleanup, and an explicit opt-in, since they repeat state-changing calls. Production warning required.
- **Phase 3, tool suitability:** operation-to-tool feasibility, hidden dependencies, risk classes, human-confirmation recommendation. Rule-based on phase 1 and 2 data.
- **Phase 4, MCP adapter conformance:** needs an MCP client and likely the official conformance suite (a Node tool). This changes the locked stack, so it is **parked**: written as a dated note in `docs/enterprise/` or a separate proposal when someone needs it. Not built from this proposal.

## 6. Testing

- Go tests with small spec fixtures: one per rule (positive and negative case), plus a combined "everything wrong" and a "clean" spec. Expected findings are asserted by ID, operation and line.
- A test that no network call is made (httptest server that fails if reached, spec pointing at it).
- The catalog test: every `CS-AGENT-nnn` in `checks.All()` is in `what-we-check.md` with its title and severity, and the other way round.
- Frozen-surface snapshots: the command in `surface.json`, the JSON shape in `testdata/reports/`.
- Run against the example and sandbox specs (`examples/`, `api-workbench-sandbox`) and the failure catalog's specs once, by hand, to see that the rules are useful and not noisy; tune thresholds and demote noisy rules to note before release.
- Frontend: Vitest for the panel (renders findings from a bound call; no HTTP from the frontend). One Playwright path: open a spec, open Agent readiness, see the verdict.
- Determinism: same spec, same output, byte for byte (sorted iteration), as `Lint` already does.

## 7. Documentation impact

- New `docs/guides/cli/agent-readiness.md`; `reference.md` (command, flags, exit codes, report fields, marked experimental).
- `what-we-check.md` (new section, rules, and a "what this does not tell you" paragraph); user guide section in `user-guide.md` with a picture (per the pictures proposal).
- Keep the wording honest: a spec shows how well an API is *described*; it does not prove the server is safe or that an adapter is correct. Not "MCP-ready" as a promise.
- A short note in `docs/guides/cli/mcp.md` separating `clrsig mcp` (Clear Signal as a tool server) from this feature (checking your API's readiness).
- `format-spec.md`: no change (no project file changes). `docs/process/engineering-changelog.md`: an entry per slice. Release notes: new experimental command, new checks start at warning.
- **Dedicated page "Agent Readiness vs MCP Readiness"** (decided 2026-12-17). It explains the two terms: Agent Readiness is the product and covers readiness for MCP and for other ways of offering tools to agents; MCP readiness is the part about MCP specifically. It says what phase 1 checks (the spec only), what it does not (a running server, an MCP adapter), and where MCP conformance (phase 4, parked) would fit. It lives with the user-facing documents (a section of the user guide and a page on the website), is written when phase 1 slice 3 ships, and is linked from the Agent Readiness command guide and the website's Agent Readiness pages.
- Website and learning: Agent Readiness has its own pages and learning, apart from Contract Validation and Spec Conformance, and says plainly that it also covers MCP readiness (see the decision log). Those pages and the course material are planned in `api-workbench-web/docs/agent-readiness-pages-plan.md` (with backlog items to follow); the site is deployed by hand, so nothing goes live from this proposal alone.

## 8. Risks

- **Noise.** Description and constraint rules can fire on every operation of a loose spec, so the first report is hundreds of lines. Mitigation: warnings only, heuristics as notes, grouping and shortening, `--baseline` from the start, tuning on real specs before release.
- **False sense of safety.** "Ready" read as "safe". Mitigation: the verdict wording, safety shown as indicators, a manual-review note on risky classes, and the documentation paragraph.
- **Scope creep toward MCP.** The name invites asks for adapter generation and MCP testing. Mitigation: phase 4 parked here; generating adapters is not planned.
- **Heuristics read as facts.** Mitigation: `detection` field on every finding, heuristics only as notes.
- **Frozen too early.** Rule IDs and report fields become a promise at 1.0. Mitigation: command marked experimental and kept out of the 1.x promise until the rules have been used.
- **Duplicates of Spec health.** Mitigation: the existing CS-SPEC rules stay the only place for those checks; the report links to them.

## 9. Open decisions

1. **Where does it sit?** Recommendation: a spec-quality report next to Spec health ("Agent readiness"), explicitly not a third purpose. Alternative: a third named purpose, which needs a change to `CLAUDE.md` section 1 and every document that says "two purposes".
2. **Package.** Recommendation: new package `packages/core/agentready`, so Spec health does not grow into a catch-all. Alternative: files in `openapi` (less ceremony, but `openapi` is already large).
3. **Name. Decided 2026-12-17: "Agent Readiness"** and `clrsig agent-readiness`. The website says plainly that it also covers MCP readiness, and has a dedicated page explaining Agent Readiness versus MCP readiness. Rejected: "MCP readiness" as the product name (narrower, ties us to one protocol, and sits too close to `clrsig mcp`), "Tool readiness".
4. **Experimental in 1.x?** Recommendation: yes, outside the frozen surface until the rules have been used on real specs; say so in the reference.
5. **Which rules in the first slice?** Recommendation: discoverability and input rules first (least debatable), safety failures in slice 2 after seeing the noise on real specs.
6. **Phase 4.** Recommendation: park it. Revisit only if someone asks for adapter testing.

## 10. Decision log

| Date | Decision | By |
|---|---|---|
| 2026-12-17 | Proposal drafted for phase 1; phases 2–4 outlined only | Claude, for the owner |
| 2026-12-17 | MCP Readiness stays **separate** from Contract Validation and Spec Conformance on the website, in failures, modes and learning: its own pages and its own learning material, linking to the two purposes where useful. This needs new pages, new learning and website updates beyond this proposal's documentation list; a follow-up proposal or backlog items will plan them. Name ("MCP Readiness" vs "Agent readiness") still open. | Owner |
| 2026-12-17 | Product and command name is **Agent Readiness** (`clrsig agent-readiness`); closes open decision 3. The website emphasises that it also covers MCP readiness, and a dedicated page explains Agent Readiness versus MCP readiness (what each term means, what phase 1 does and does not check, where MCP conformance fits). | Owner |
| 2026-12-17 | Slice 1 started on the owner's instruction; the recommendations for open decisions 1, 2, 4 and 5 are followed (spec-quality report, package `agentready`, experimental, discoverability and input rules first). | Owner |
| 2026-12-17 | Slice 2 split in two. **2a built**: CS-AGENT-012..022 (output quality and safety rules), a safety class per operation with a "person should confirm" mark, text and JSON. **2b** (markdown, html, sarif, junit and github formats, `--baseline`, `--write-baseline`) is next. Not built from the planned list: the "error structures differ", "`oneOf` bodies that look like several actions" and "security differs between operations of a resource" rules, and `--operation` (no `conform` flag of that name exists to match). "Array without items" is not a rule because the spec loader refuses such a document, and "success response without a schema" stays CS-SPEC-008. Two planned warnings are notes because they are heuristics (destructive without an effect described, bulk operation), and the finding for an address input uses the schema format only, not the parameter name. A write without security (CS-AGENT-015) skips login, token, sign-up, webhook and health paths and `security: []`, and a `GET` body that allows no property is not a finding (Stripe writes one on every `GET`). |
| 2026-12-17 | **Slice 2b built**: `--format` markdown, html, junit, github and sarif (new: the project had no SARIF writer; plain JSON, no new dependency), `--baseline` and `--write-baseline`. A baseline names a finding by check, operation and part of the operation (not line or wording), is written atomically, carries no timestamp, and is read strictly. With a baseline the accepted findings are left out and the verdict is for the new ones, and says so ("new findings only"). The `github` and `sarif` formats point at the spec file only when it is inside the current folder, as `conform` does. JUnit has one case per operation, failing on a failure-level finding. |
| 2026-12-17 | **Slice 3 built**: an Agent Readiness page in the app (`AgentReadiness` and `ExportAgentReadiness` on the conformance service, one core call each, the same report as the command), with its own icon in the Activity Rail below Contracts, set apart by a line (apart from the two purposes; first put beside the CLI Command Builder, moved up on the owner's question), a sidebar list of workspace specs, a source chooser like the Spec Report (workspace spec, address, file), the verdict, the safety classes with the operations a person should confirm, the checks by question, and Download HTML and Markdown. It is a section of the left bar that can be hidden (`agentreadiness`) and the Contract Validation and Spec Conformance buttons hide it. The page lists 100 findings of a check; the download holds all. A spec the loader refuses is not read: the page says so and points to the Spec Report. No link to it yet from other pages. |
| 2026-12-18 | **CS-AGENT-021 stays a note** (POST without idempotency information, heuristic). It is noisy on large specs (290 notes on Stripe) but never changes the verdict. Not demoted, not merged into one note per spec; revisit if real users find it a nuisance. | Owner |
| 2026-12-18 | **CS-AGENT-015 and 016 stay failures** in 0.29.0. The release checklist rule "a new check ships at warning level in its first minor release" is read as applying to checks added to existing commands; `agent-readiness` is a new, experimental command outside the 1.x promise. Revisit if the command is promoted into the 1.x promise. | Owner |
