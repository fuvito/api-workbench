# Agent Interoperability: testing steps

A walk through everything built on `feature/agent-interoperability`, for a person at the desktop app. Tick each line; where something differs, write what you did and what you saw under **Notes** at the end.

All test agents listen on your computer only. Their token, `sandbox-test-token`, is a public test value.

## 0. Start

Terminal 1, the test agents (restart them if they were already running, since several are new or changed):

```powershell
cd C:\dev\api-workbench-sandbox
git pull
uv run --group agents python -m agents
```

Terminal 2, the app. The variable is for step 7 and has to be set before the app starts:

```powershell
cd C:\dev\api-workbench\apps\desktop\wails
$env:AGENT_TOKEN = "Bearer sandbox-test-token"
wails dev
```

- [ ] Every agent prints its port.
- [ ] The app opens. Open a workspace (saved agents need one), then **Agent Interoperability** in the rail on the left.

## 1. Overview

- [ ] **Address** `http://127.0.0.1:50070/mcp`, then **Run all checks**. A verdict, findings and a table with one column per protocol appear. MCP answers.
- [ ] The page says no tool and no method is called.
- [ ] The findings are above the table. The table has columns only for what is there; the rest is named after **Not found** or **Not tried**.
- [ ] While it runs, the line beside **Cancel** says what is being waited for.
- [ ] The side panel shows **Agent readiness** without scrolling, and each page title is the entry you clicked.
- [ ] The info (help) content on the page makes sense to you.
- [ ] Under **Saved agents** give a **Name**, then **Save agent**. It appears in the **Saved agent** list.
- [ ] **Save as baseline**, then run again: "Nothing changed."

Faulty agents must show on Overview too, not only on their own page. Put each address in and **Run all checks**:

| Address | Overview shows |
|---|---|
| `http://127.0.0.1:50075/mcp` | MCP answers; schema faults; the other protocols were tried |
| `http://127.0.0.1:50076/mcp` | Could not check for MCP, and "a made-up token is accepted" |
| `http://127.0.0.1:50078/mcp` | two session failures |
| `http://127.0.0.1:50086` | A2A answers; a claim that is not true |
| `http://127.0.0.1:50094/api` | "a made-up token is accepted" |
| `http://127.0.0.1:50088` | A2A **Could not check**, never "No problem found" |

- [ ] Each reads as above, and none says "could not be reached".
- [ ] After the run on 50075, **Schema & Data** shows the faults.

## 2. Protocol pages

Each has a help panel (**Try it on a test agent** or **server**) with the same addresses.

| Page | Address | Expect |
|---|---|---|
| REST | `http://127.0.0.1:50090/api` | answers, OpenAPI spec found |
| REST | `http://127.0.0.1:50091/api` | warnings |
| MCP | `http://127.0.0.1:50070/mcp` | answers, version `2026-07-28` |
| MCP | `http://127.0.0.1:50071/mcp` | answers, older version |
| WebSocket | `ws://127.0.0.1:50095` | answers, no warnings (it is on your computer) |
| WebSocket | `ws://127.0.0.1:50096` | foreign web page accepted, no pong |
| gRPC | `127.0.0.1:50051`, tick **No TLS (plaintext)** | services listed |
| A2A | `http://127.0.0.1:50080` | answers, agent card read |

- [ ] REST
- [ ] MCP: also **Call tool** on one tool.
- [ ] WebSocket: **Send message** sends only when pressed.
- [ ] gRPC: **Call method** `sandbox.echo.v1.EchoAgent/Echo` with `{"text": "hello"}`.
- [ ] A2A: **Send message**.

## 3. Discovery & Capability

- [ ] Before running anything for MCP or A2A, the page says there is nothing yet and offers **Go to Overview**.
- [ ] Check `http://127.0.0.1:50074/mcp` on the MCP page, then open this page: tools hold, resources do not, prompts answer although not declared.
- [ ] **Run again** and **Clear** work, and the page scrolls.
- [ ] Check `127.0.0.1:50060` on the gRPC page with its token: Access and a made-up token are listed (it has only the older reflection). Press **Run again** on **Identity & Security**: the gRPC page shows the new run.

## 4. Schema & Data

- [ ] Check `http://127.0.0.1:50075/mcp`, then open the page: a wrong default, a broken reference, a date with no format, a number as identifier.
- [ ] Check `http://127.0.0.1:50093/api` on the REST page: its spec's faults are listed too.

## 5. Identity & Security

- [ ] Check `http://127.0.0.1:50072/mcp` without a token: refused, and it says where to sign in.
- [ ] Check `http://127.0.0.1:50076/mcp`, without a token: a made-up token is accepted (failure) and PKCE is missing (warning).

## 6. Lifecycle & Resilience

Nothing is called here. Check each on its protocol page, then open this page.

- [ ] `http://127.0.0.1:50071/mcp`: made-up and closed sessions are refused.
- [ ] `http://127.0.0.1:50078/mcp`: both are served (two failures).
- [ ] `http://127.0.0.1:50087` (A2A): cancelling a missing task and a broken message are both accepted (warnings).
- [ ] `ws://127.0.0.1:50099`: a broken frame is ignored (warning).

## 7. Saved agent with a token

- [ ] On Overview, **New agent**, address `http://127.0.0.1:50072/mcp`. Under **Headers from environment variables** add header `Authorization`, variable `AGENT_TOKEN`. Run, then save.
- [ ] Open the agent file in the workspace: it holds the variable's name, not the token.
- [ ] **Open** under MCP: the variable is listed there, and **Check** is not refused.

## 8. Invocation & Execution

Save two agents on Overview first: `http://127.0.0.1:50077/mcp` (name it "Calls") and `http://127.0.0.1:50080` (name it "A2A").

Choose **Calls**, protocol **MCP**, **List tools**, then **Add call**:

- [ ] `find_order`, input `{"id": "1"}`, **Reply contains** `shipped`: passes, and wrong input is refused.
- [ ] `find_sloppy`, input `{"id": "1"}`: the reply does not fit its schema, and wrong input is accepted.
- [ ] Tick **Send it again** on `find_order`: it says both were answered and no field was compared.
- [ ] Then give `nothing_like_it` as **Field that must stay the same**: the call reads **Not checked**, never **Passed**.
- [ ] **Save calls**, choose another agent and back: the calls are still there.
- [ ] Change an input without saving and choose another agent: it asks, and **Stay** keeps your change.
- [ ] Overview has the row **Calls work** for the same address.

Choose **A2A**, protocol **A2A**, **Add message**:

- [ ] Input `{"text": "work"}`, tick **Cancel its task while it runs**: cancelled and stayed so.
- [ ] Save an agent for `http://127.0.0.1:50087` and do the same: the task later reports completed (failure).

## 9. Command line (a few)

```powershell
cd C:\dev\api-workbench\dist
.\clrsig --version
.\clrsig mcp check http://127.0.0.1:50070/mcp
.\clrsig grpc 127.0.0.1:50051 --plaintext
.\clrsig interop --agent <workspace>\agents\<the Calls agent>.yaml --calls
```

- [ ] Progress shows while a check runs.
- [ ] A run with a failure ends with exit code 1 (`$LASTEXITCODE`).

## 10. Real servers (optional)

Send no real token or data to a public demo server. Each check does send a made-up token where access is refused, and one broken message.

- [ ] MCP: `https://app.mockmcp.com/servers/fpFnWsRviXla/mcp`
- [ ] MCP: `https://proceptio.com/api/demo/mcp` (expect: 500 for the broken message)
- [ ] REST: `https://petstore3.swagger.io/api/v3`
- [ ] WebSocket: `wss://echo.websocket.org`

## What to note

Anything that made you stop and think: an unclear word, a button you looked for, a result you did not believe. That is more useful than a pass.

## Notes

