# Agent Interoperability: the bigger picture (validation domains)

**Saved for future reference, 2026-12-30.** Given by the owner. It is a direction, not a plan of work: what is being built now is in the [backlog](../planning/agent-interoperability-backlog.md) and the [proposal](../enhancements/2026-12-30-agent-interoperability-grpc.md).

A wider model of twelve domains followed on [2027-01-01](2027-01-01-agent-interoperability-concept-and-roadmap.md).

The text below is kept as given; only its layout is adapted. One name has changed since: the protocol level is called **Protocols** in the product, where this text says "Protocol Contract Validation".

---

This is actually an important distinction for ClearSignal’s product direction.

Protocols are only one dimension of Agent Interoperability. Even if two agents use the same protocol, they may still fail to interoperate because of differences in identity, capabilities, data formats, security, execution behavior, or lifecycle management.

I would organize ClearSignal’s validation capabilities into several independent test groups.

## Agent Interoperability — Validation Domains

### 1. Protocol Contract Validation

First implementation

Validate REST, JSON-RPC, gRPC, GraphQL, WebSocket, MCP and A2A.

### 2. Discovery & Capability Validation

Can an agent discover another agent, understand its capabilities, and identify available operations?

### 3. Schema & Data Interoperability

Can different systems exchange data without losing meaning or violating schemas?

### 4. Identity & Security Validation

Can agents establish identity, authenticate, authorize operations, and propagate security context correctly?

### 5. Invocation & Execution Validation

Can an agent invoke another agent’s operations and receive the expected results?

### 6. State & Lifecycle Validation

Can agents handle sessions, tasks, asynchronous operations, cancellation, retries, and state transitions?

### 7. Error Handling & Resilience

Can agents recover from failures, handle timeouts, retry safely, and communicate errors consistently?

### 8. Observability & Traceability

Can we trace a request across multiple agents and understand what happened?

### 9. Performance & Scalability

Can agents communicate within acceptable latency, throughput, and resource limits?

### 10. Semantic Interoperability

Do agents actually understand the meaning of exchanged information, capabilities, instructions, and results?

## 1. What exactly do we test in each domain?

| Domain | Example validation |
|---|---|
| Discovery | Agent Card discovery, capability enumeration |
| Schema | Required fields, data types, schema compatibility |
| Identity | Agent identity, token validation, trust |
| Authorization | Permission to invoke tools or operations |
| Invocation | Correct method, parameters, and result |
| Lifecycle | Task creation, completion, cancellation |
| Resilience | Retry, timeout, recovery, duplicate requests |
| Observability | Correlation IDs, distributed traces, logs |
| Performance | Latency, throughput, concurrency |
| Semantics | Meaning of inputs, outputs, and capabilities |

## 2. Some particularly interesting checks

These are where ClearSignal could offer significant value beyond ordinary API testing.

**A. Capability mismatch.** Agent A believes Agent B supports a particular capability, but Agent B doesn’t actually implement it.

**B. Schema compatibility.** Agent A sends a valid message, but Agent B interprets a field differently.

**C. Authentication propagation.** Agent A authenticates successfully, but the user’s identity or authorization context is lost when Agent A calls Agent B.

**D. Duplicate execution.** Agent A retries a request because of a timeout, and Agent B executes the same operation twice.

**E. Asynchronous lifecycle.** Agent A submits a task and expects an asynchronous result, but Agent B never sends a completion notification.

**F. Semantic mismatch.** Agent A requests a date in UTC, while Agent B interprets it as local time.

These are interoperability problems, not necessarily protocol problems.

## 3. My proposed implementation roadmap

I would organize the overall ClearSignal capability into these groups:

**ClearSignal Agent Interoperability**

- **Protocol Contract Validation:** REST, JSON-RPC, gRPC, GraphQL, WebSocket, MCP, A2A. Start here.
- **Discovery & Capability Validation:** Discovery, capability declarations, operation availability.
- **Schema & Data Validation:** Data structures, serialization, compatibility, semantics.
- **Identity & Security Validation:** Authentication, authorization, trust, delegation.
- **Invocation & Execution Validation:** Operation execution, input/output validation, task handling.
- **Lifecycle & Resilience Validation:** Sessions, retries, cancellation, recovery, idempotency.
- **Observability & Performance Validation:** Tracing, diagnostics, latency, throughput, resource utilization.
- **Cross-Agent Interoperability:** End-to-end collaboration between independent agents.

## 4. One architectural recommendation

I would keep these validation domains independent of protocols.

For example:

- Authentication validation should be reusable across REST, gRPC, MCP and A2A.
- Schema compatibility should support OpenAPI, Protobuf, GraphQL and other schemas.
- Lifecycle validation should understand the specific lifecycle rules of MCP and A2A.
- Observability should work across all supported protocols.

This means we have two dimensions:

**Dimension 1 — What communication technology is being used?** Protocol adapters.

**Dimension 2 — What interoperability characteristic are we validating?** Validation domains.

This separation will make ClearSignal much more extensible.

My strongest recommendation: don’t implement all these domains now. Establish the domain structure, finish the gRPC vertical slice, and add the other validation capabilities incrementally.

That way, we’re building a product rather than an endless architecture exercise.
