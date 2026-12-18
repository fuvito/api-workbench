# `clrsig agent-readiness`

[← Guide index](README.md)

**Experimental.** The checks and the report may change before they are promised (they are not part of the 1.x promise in the [reference](reference.md#stable-in-1x)).

## Purpose

`agent-readiness` reads an OpenAPI spec and says whether its operations are described well enough to be offered to AI agents as tools, for MCP and other tool-calling. It looks at what an agent needs: names that tell operations apart, summaries and descriptions, inputs it can fill in without guessing. It reads one file: no server, no requests, no language model. The same spec always gives the same report.

This is separate from [`conform`](conform.md) and [`diff`](diff.md). It does not check that a server follows the spec, and it needs a spec. A spec shows how well an API is *described*; it does not show that the server is safe or that an adapter built from it works. So the best verdict is "ready as far as a spec can show".

This is not [`clrsig mcp`](mcp.md), which lets an agent use Clear Signal. This command is about *your* API.

## Synopsis

```text
clrsig agent-readiness <spec-file-or-url> [flags]
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--format`, `-f` | `text`, `json`, `markdown`, `html`, `junit`, `github` or `sarif`. | `text` |
| `--output`, `-o` | Writes the report to a file instead of the screen; folders are created. | |
| `--fail-on` | The least serious finding that fails the command: `failure` or `warning`. | `failure` |
| `--baseline` | A baseline file: the findings recorded in it are accepted and left out; only new ones count, and the verdict is for the new ones. | none |
| `--write-baseline` | Record the current findings in this file (YAML or JSON by its extension) and exit 0. Not with `--baseline`. | none |

The [options every command has](conform.md#options) apply too.

## Examples

### 1. Read a report

<!-- run: exit=0 contains="Verdict: needs work" -->
```bash
clrsig agent-readiness docs/guides/cli/files/agent-poor.yaml
```

**What you will see** (exit code 0, the spec has warnings but no failure):

<!-- output -->
```text
Agent Readiness: Orders 1
Verdict: needs work
2 operation(s), 0 failure(s), 6 warning(s), 2 note(s). The spec was read; nothing was sent.
Safety: 2 read-only (from the method and the words of the path; it is not a judgement of the application).
…
  [WARN] CS-AGENT-001  Generic operationId (1)
…
         - GET /orders (line 7): operationId: list
…
```

### 2. Fail on warnings too

<!-- run: exit=1 contains="Verdict: needs work" -->
```bash
clrsig agent-readiness docs/guides/cli/files/agent-poor.yaml --fail-on warning
```

### 3. A spec with nothing to report

<!-- run: exit=0 contains="ready as far as a spec can show" -->
```bash
clrsig agent-readiness docs/guides/cli/files/agent-good.yaml --fail-on warning
```

### 4. Accept what is there, fail on what is new

<!-- not run: writes a baseline file the guide does not keep -->
```bash
clrsig agent-readiness openapi.yaml --write-baseline agent-baseline.yaml
clrsig agent-readiness openapi.yaml --baseline agent-baseline.yaml --fail-on warning
```

A finding is named by its check, the operation and the part of the operation, not by its line, so editing the spec does not bring an accepted finding back. Commit the baseline. When an accepted finding is fixed the command says so on the error output; record the baseline again to drop it.

### 5. In CI, on the pull request

<!-- not run: needs a GitHub Actions run -->
```bash
clrsig agent-readiness openapi.yaml --format github
clrsig agent-readiness openapi.yaml --format sarif --output agent-readiness.sarif
```

`github` prints workflow commands, so each finding appears on the pull request, on the line of the operation when the spec is a file in the repository. `sarif` is for code scanning. `junit` has one test case per operation (it fails with a failure-level finding; warnings and notes are in its output), and `markdown` and `html` are for people.

### 6. In CI, as a file

<!-- not run: writes a report file the guide does not keep -->
```bash
clrsig agent-readiness openapi.yaml --format json --output reports/agent-readiness.json --fail-on warning
```

## Reading the result

| Verdict | Meaning |
|---|---|
| `not ready` | At least one failure. |
| `needs work` | No failure, at least one warning. |
| `ready as far as a spec can show` | Only notes, or nothing. |

| Mark | Meaning |
|---|---|
| `[FAIL]` | A requirement was not met. |
| `[WARN]` | A weakness an agent will run into. |
| `[NOTE]` | Worth knowing. A note marked *heuristic* is a judgement from names and shapes and may be wrong. |

Findings are grouped by the question they answer (Discoverability, Input, Output, Safety), then by check. Each check says why it matters to an agent and how to fix it, once, then lists the operations with the line where each starts. The `Safety:` line gives each operation a class from its method and the words of its path (read-only, changes data, destructive, or cannot tell) and names the operations a person should confirm before an agent may call them: those that change data or are destructive. A spec cannot show more than that, so the class is not a judgement of the application; the JSON report has it as `safetyClass` and `needsReview` on each operation. Every check is listed in [What We Check](../../../apps/desktop/wails/help/what-we-check.md).

| Exit code | Meaning |
|---|---|
| 0 | No finding at or above `--fail-on`. |
| 1 | At least one. |
| 2 | The spec could not be read or parsed, or the command was wrong. |

## What to do next

| Result | Next step |
|---|---|
| Generic names, missing summaries or descriptions | Write them as if for someone who has never seen the API: what the operation does, when to use it, what it changes. |
| Parameters without a description or a type | Describe and type each one; add formats, patterns and maximums where they apply. |
| Notes marked heuristic | Decide for each. They are prompts to look, not errors. |
| An operation you do not want agents to call | Leave it out of the tools you offer. This version does not classify risk. |

## Common mistakes and limits

- A clean report is not proof of readiness: nothing here sends a request, so what the server does is not checked. Use [`conform`](conform.md) for that.
- This version checks how operations and inputs are described. It does not yet check responses, authentication or whether an operation changes data.
- A missing `operationId` is reported by [`validate --spec`](validate.md) (CS-SPEC-001), not repeated here.
- Swagger 2.0 files are not supported.

## Related commands and the desktop app

[`validate --spec`](validate.md), [`conform`](conform.md), [`mcp`](mcp.md). The desktop app does not show this report yet.
