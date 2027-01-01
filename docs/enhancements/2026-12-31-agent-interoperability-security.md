# Agent Interoperability: Identity and Security (IOP-122)

**Status:** Built 2026-12-31 on the feature branch.

## 1. Summary

The fourth validation area: can another agent prove who it is to this one, and is everyone else kept out?

## 2. Goals / non-goals

Goals: find credentials that are not really checked, sign-in information another agent cannot use, and tokens that are weak.

Not now: signing in with OAuth (IOP-118), what one identity may do compared with another (that needs two credentials), passing a user's identity through a chain of agents, and attacking a server. This is not a security scan.

## 3. Requirement review

No new dependency. Tokens stay out of reports and files, as now.

**Already there, in the protocol checks:** encryption and certificates, open or protected without a credential, how to sign in (`WWW-Authenticate`, MCP's metadata pointer, an A2A card's schemes) and foreign web pages (`Origin`). The new page gathers these and adds what is missing.

## 4. Design

| Check (`CS-SEC-001` onwards) | What is sent | Severity |
|---|---|---|
| A made-up token is accepted | the same harmless request the check already makes, with a token that cannot be valid | failure |
| The sign-in information cannot be used: the metadata the server points to is missing, names another resource, has no authorization server, or one without HTTPS | `GET` of the public metadata documents | warning |
| The authorization server offers no PKCE (`S256`) | the same | warning |
| An A2A card names a scheme it does not define | nothing new | warning |
| Your token: unsigned (`alg: none`) or expired | nothing: it is read on your computer | failure |
| Your token: no expiry, a lifetime over a day, or no audience | nothing | note |

The made-up token is sent only when the server refuses a caller without a credential; an open server has nothing to test. It applies to REST, MCP, WebSocket, gRPC and A2A.

A token is only read if it is a JWT. Another kind is reported as **not checked**. Its claims are never written out, only the findings.

**Page:** **Identity & Security** in the left panel, like the other two: the last results with **Run again** and **Clear**, one table for each agent: encrypted, credential needed, made-up token refused, how to sign in. Overview gets the row **Identity and access**.

## 5. Phasing and acceptance

1. The made-up token, for all five protocols, with a sandbox agent that accepts any token.
2. Sign-in metadata and token reading.
3. The page, the Overview row, help.

## 6. Testing

Core tests, sandbox agents, unit and browser tests.

## 7. Documentation

User guide, What We Check, engineering changelog.

## 8. Risks

- A server may log the made-up token and raise an alarm. The token says it is a test: `clearsignal-invalid-token`.
- Signatures of tokens and of A2A cards are not verified; the page says so.

## 9. Open decisions

1. **Send the made-up token?** Recommendation: yes. It is the most valuable check here and changes nothing.
2. **Verify A2A card signatures?** Recommendation: not now. It needs the signer's key and a canonical form of the card.
3. **OAuth sign-in?** Recommendation: keep it separate (IOP-118).

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | "next": write the Identity and Security proposal | Owner |
| 2026-12-31 | "Yes" to building it with the three recommendations | Owner |
