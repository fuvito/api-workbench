# Find the spec behind a documentation page (B-228)

**Status:** In progress: phases 1 and 2 built (2026-12-25), 3 and 4 to do
**Owner request:** 2026-12-03, "add this to the backlog, we will work on this".

## 1. Summary

People often have the address of an API's documentation page (Swagger UI, ReDoc, a FastAPI `/docs`), not the address of the spec file behind it. Today every command and screen that takes a spec address refuses such a page: "this is a web page (HTML), not an OpenAPI document". The person is left to find the file in the browser's Network tab.

The idea: when the address is a web page, look for the spec file behind it, **show what was found, and let the person choose**. A check never reads the page's content as a spec, only the file the page points to.

## 2. Goals and non-goals

Goals
- A page address gives either the spec's direct address (to confirm) or an honest "nothing found, here is what was tried and how to find it yourself".
- The same logic in the Go core, used by the desktop app and `clrsig`.
- Nothing is chosen silently. The result of a confirmed choice is the spec's **direct address**, so CI never guesses.

Non-goals
- No headless browser, no running of the page's scripts.
- No logging in: the discovery sends no credentials and no cookies, to any host.
- No spec embedded in a script (`swagger-ui-express`) in the first version.
- No crawling: a fixed, small number of requests.

## 3. Requirement review

- **Locked stack:** `net/http` and the standard library (`regexp`, `strings`) only. No new dependency.
- **Architecture:** a new function in the Go core (`packages/core/openapi`, next to `webpage.go`). The app and `clrsig` call it; no logic in the frontend.
- **Two purposes:** this serves both. It helps Spec Conformance (the spec of an API I use or serve) and Contract Validation (a spec is optional there, so a missing one stays information). It must not suggest that a spec is required.
- **Larger than it looks:** three fetch paths refuse HTML today (`startspec.fetch` for the app's Start from spec, the CLI's `fetchSpecWith` for `conform` and friends, and the MCP server), and four screens take a spec address (Start from spec, Spec Report, Agent Readiness, Check Conformance). The CLI needs a way to list candidates and stop.
- **Network behaviour is new**: the app and `clrsig` would send several requests the person did not type. That needs limits (section 4.3).
- **File format:** none changes. A project file already holds a spec address; the confirmed direct address is saved there. `format-spec.md` is untouched.
- **Smaller alternative, which is also phase 1:** put the tip into the web-page error: "Look for a link under the page's title, or in the browser's Network tab, filter by `json` or `yaml`". It costs almost nothing and helps today.

## 4. Design

### 4.1 What is looked for, in this order

1. **Known settings in the page and its setup script:** Swagger UI `url:` or `urls:` (inline, or in `swagger-initializer.js` and similar scripts the page loads from the same host); ReDoc `spec-url="…"`; Stoplight Elements `apiDescriptionUrl`.
2. **A config address that returns JSON** (`/v3/api-docs/swagger-config`, as Springdoc serves it) and names the spec(s).
3. **A short list of usual addresses**, relative to the page's host: `/openapi.json`, `/openapi.yaml`, `/v3/api-docs`, `/v2/api-docs`, `/swagger.json`, `/swagger/v1/swagger.json`, `/api-docs`.

A candidate counts only if the answer **parses as an OpenAPI 3.0/3.1 or Swagger 2.0 document** (the existing parser; its title, version and number of operations are shown).

### 4.2 What the person sees

- **Desktop app:** where a spec address is asked, a page address gives a short list: title, version, operations, the address, and a mark on a candidate that is on **another host** or is **the Petstore example** (an untouched Swagger UI points at `petstore.swagger.io`). Choosing one fills the field with the **direct address**. If nothing is found: what was tried, and how to copy the link from the page or the Network tab.
- **`clrsig`:** a page address prints the candidates and stops with the usual usage exit code; it never picks one. The person runs the command again with the address they choose.
- The Petstore candidate is never preselected.

### 4.3 Limits (security)

- GET only; no credentials, cookies or custom headers; `Accept` for JSON, YAML and HTML only.
- `http` and `https` only. A candidate read from the page may be on another host, but it is listed and marked, never fetched without the person's choice. The usual-address list stays on the page's own host.
- The page and each script are read up to 2 MB; at most 12 requests in all; 30 seconds in all; redirects stay at 5 and are shown if they leave the host.
- Private and loopback addresses are allowed only when the page itself is on one (a developer's own API), so a public page cannot make the app probe the local network.
- What was found is data. Nothing from the page is run, and a title shown in the list is text only.

### 4.4 Packages

`packages/core/openapi`: `FindSpecCandidates(ctx, pageAddress) ([]Candidate, Tried, error)` and a small `Candidate` type (address, title, version, operations, flags). `startspec`, the CLI and the MCP server call it where they now return `ErrWebPage`. The frontend shows the list and fills the address; it does no fetching.

## 5. Phasing and acceptance

| Phase | Delivers | Done when |
|---|---|---|
| 1 | The tip in the web-page error, in the app, `clrsig` and MCP | The message names the two ways to find the link; tests for the three messages |
| 2 | `FindSpecCandidates` in the core, with the limits, for Swagger UI, ReDoc and the usual addresses | Tests against local `httptest` servers: each page style, nothing found, a non-spec answer, another host, a redirect off the host, the size and request limits |
| 3 | The app: the list in the spec address fields | A page address gives the list; choosing fills the direct address; "nothing found" shows what was tried |
| 4 | `clrsig`: candidates listed, then stop | Output and exit code documented; never picks |

Phases are separate branches; each can be released alone.

## 6. Testing

`httptest` servers that play Swagger UI (inline and `swagger-initializer.js`), Springdoc (config address), FastAPI (`/docs` and `/openapi.json`), ReDoc, a page with nothing, and an untouched Swagger UI (Petstore). Frontend tests for the list and for "nothing found". A test that no request carries credentials and that the loopback rule holds.

## 7. Documentation impact

User guide (where a spec address is asked), `what-we-check.md` if a new check ID is needed (none expected: this is finding, not checking), the CLI reference for the candidate listing, the engineering changelog, backlog B-228.

## 8. Risks

- Pages change; the usual-address list ages. Keeping it short and saying what was tried limits the harm.
- Someone expects the app to "just work" and is annoyed by the confirmation; the confirmation is the point (the Petstore case shows why).
- A wrong candidate that parses as OpenAPI (another API on the same host). The list shows title and version so the person can tell.

## 9. Open decisions (recommendations first)

1. **Start with the tip (phase 1)?** Recommended: yes, it ships alone and helps now.
2. **Candidates on another host:** list them, marked, and let the person choose (recommended), or ignore them. Many docs sites keep the spec on a CDN or in GitHub.
3. **Which servers first?** Recommended: Swagger UI, ReDoc and the usual addresses (this proposal); Stoplight Elements and a spec embedded in a script later.
4. **`clrsig` without a new flag:** a page address lists the candidates and stops (recommended), or only the app gets discovery and `clrsig` keeps the tip.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-25 | Proposal written | Claude |
| 2026-12-25 | Section 9, all four recommendations accepted: start with the tip (phase 1); candidates on another host are listed and marked; Swagger UI, ReDoc and the usual addresses first; `clrsig` lists candidates and stops, with no new flag. "agreed" | Owner |
