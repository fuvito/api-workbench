**Saved 2027-01-01.** Given by the owner as comments on the book draft and the concept. The answer to it, with what is adopted and what is not, is in [the review](../reports/check-2027-01-01.md). The text below is kept as given.

---

# Clear Signal: Agent Interoperability --- Conceptual Coverage and Roadmap

## 1. Executive Summary

The current draft covers a substantial part of Agent Interoperability,
but not the entire concept. Its strongest areas are protocol and
interface validation: REST, MCP, WebSocket, gRPC, A2A, protocol
discovery, version compatibility, schemas, authentication and
authorization, invocation, lifecycle behavior, compatibility checks,
baselines, CLI usage, and CI integration.

Agent interoperability is broader than establishing that two systems can
communicate over a protocol. Independent agents must also understand the
meaning of exchanged information, discover and negotiate capabilities,
preserve identity and context, coordinate work, handle failures, expose
useful diagnostics, and operate within appropriate trust and policy
boundaries.

**Proposed definition**

> Agent Interoperability is the ability of independent agents and
> agent-enabled systems to discover one another, establish compatible
> communication, exchange and interpret information, invoke
> capabilities, coordinate work, and complete interactions correctly,
> securely, and reliably within agreed technical and policy boundaries.

Clear Signal should evolve beyond a protocol checker into an engineering
platform for evaluating whether agents can interact correctly, safely,
reliably, and meaningfully. Not every aspect can be reduced to an
automated pass/fail test. Reports should distinguish static analysis,
dynamic conformance testing, pairwise compatibility testing, operational
testing, and areas requiring human or organizational evaluation.

## 2. What the Current Draft Already Covers

  -----------------------------------------------------------------------
  Area                                Current coverage
  ----------------------------------- -----------------------------------
  Protocol interoperability           REST, MCP, WebSocket, gRPC, and A2A

  Protocol discovery                  Identifying supported protocol
                                      interfaces and endpoints

  Version compatibility               Protocol and interface version
                                      checks

  Contract and schema                 OpenAPI, Protobuf, and MCP-related
  interoperability                    schemas

  Data compatibility                  Structural checks on exchanged data
                                      and schemas

  Capability discovery                Describing or discovering available
                                      capabilities

  Authentication and authorization    Bearer tokens, JWT, OAuth-related
                                      concepts, and negative
                                      authorization checks

  Invocation and execution            Calling endpoints or capabilities
                                      and checking responses

  Lifecycle behavior                  A2A task lifecycle and related
                                      interaction behavior

  Error handling                      Protocol and interaction errors

  Compatibility and baselines         Saved agent definitions, change
                                      detection, caller/provider
                                      compatibility

  Developer workflow                  CLI usage, exit codes, and CI
                                      integration

  Agent readiness                     Static assessment of whether an
                                      interface is prepared for agent
                                      consumption
  -----------------------------------------------------------------------

### Scope qualifications

-   The current protocol checkers cover REST, MCP, WebSocket, gRPC, and
    A2A.
-   GraphQL is not currently covered as a dedicated checker.
-   JSON-RPC is relevant as an underlying protocol in areas such as MCP
    and A2A, but is not currently a separate generic JSON-RPC checker.
-   Some protocol behaviors are not exercised dynamically, including
    certain streaming, push-notification, OAuth sign-in, and
    transport-specific paths.

A protocol being listed as supported must not imply that every
transport, mode, extension, or lifecycle behavior within it is tested.

## 3. The Broader Agent Interoperability Model

The following twelve domains provide a broader conceptual model. They
are a proposed organizing framework, not a claim that every domain is
already implemented.

### 1. Protocol Interoperability

Can two systems establish communication using compatible protocols and
transports?

Examples include REST over HTTP, gRPC, WebSocket, MCP, A2A, protocol
versions, content types, framing, and transport requirements.

Potential checks: - Endpoint reachability and protocol detection -
Handshake and negotiation behavior - Version and transport
compatibility - Required protocol features and extensions

### 2. Discovery and Identity

Can an agent be discovered, identified, and distinguished from other
agents?

Examples include agent cards, service discovery, stable identifiers,
endpoint ownership, identity verification, and metadata consistency.

Potential checks: - Required discovery metadata - Identifier and
endpoint consistency - Agent-card validity and metadata freshness -
Identity and endpoint mismatches

Discovery answers **where and how an agent can be reached**. Identity
answers **which agent or service is being reached**.

### 3. Capability Interoperability

Can one agent understand what another offers and determine whether those
capabilities meet its needs?

Examples include capability and skill descriptions, input/output
requirements, required and optional capabilities, capability versioning,
negotiation, and fallback.

Potential checks: - Capability declaration completeness - Declared
capability versus implemented behavior - Required capability
availability - Input/output compatibility - Unsupported-feature behavior

Protocol compatibility does not guarantee that a provider offers the
capability a caller needs.

### 4. Contract and Schema Interoperability

Can participants agree on the structure and constraints of exchanged
messages?

Examples include OpenAPI, Protobuf, MCP tool schemas, A2A message and
task structures, required and optional fields, enumerations,
nullability, and compatibility.

Potential checks: - Schema validity - Required-field and type
compatibility - Protobuf field-number and wire-format compatibility -
Breaking-change detection - Request and response conformance

Schema compatibility is necessary, but does not prove that participants
interpret data in the same way.

### 5. Data and Semantic Interoperability

Can agents interpret exchanged information consistently, rather than
merely parse it?

Examples include shared terminology, units, currencies, date/time
conventions, identifiers, domain definitions, and status meanings.

Potential checks: - Known vocabulary and value-set validation - Unit and
format consistency - Explicit semantic rules - Cross-field consistency -
Domain-specific validation profiles

**Key distinction:** Two agents may exchange valid JSON with matching
schemas and still misunderstand each other. Structural compatibility
does not guarantee semantic compatibility. Some semantic checks require
domain rules or shared vocabularies supplied by the system owner; Clear
Signal should not imply that it can infer every business meaning
automatically.

### 6. Authentication and Authorization

Can an agent establish who is calling and determine what that caller is
permitted to do?

Examples include API keys, bearer tokens, JWT, OAuth scopes, roles,
resource permissions, token audience, issuer, expiration, and
revocation.

Potential checks: - Missing, malformed, expired, and invalid
credentials - Required scopes and roles - Unauthorized operation
attempts - Resource-level access boundaries - Token and audience
configuration

Authentication establishes identity or credentials. Authorization
determines permitted actions. Passing a limited test does not establish
that the target is secure in every respect.

### 7. Invocation and Execution

Can a caller invoke a capability correctly and receive a valid,
meaningful result?

Examples include request construction, parameter validation, tool/method
invocation, response validation, synchronous and asynchronous execution,
timeouts, and errors.

Potential checks: - Valid invocation and response conformance -
Invalid-input behavior - Timeout behavior - Unsupported-operation
behavior - Expected side-effect boundaries where testable

A declared operation is not necessarily an operationally correct
operation. Dynamic tests are needed to evaluate actual behavior.

### 8. Lifecycle and State Management

Can agents manage interactions that extend beyond a single request and
response?

Examples include task creation and completion, running/failed/canceled
states, sessions, long-running operations, polling, status updates,
state expiration, and recovery.

Potential checks: - Valid and invalid state transitions - Task/session
identifier consistency - Completion and cancellation behavior -
Expiration and recovery behavior

A successful initial request does not prove that the complete task
lifecycle works.

### 9. Workflow and Orchestration Interoperability

Can multiple agents coordinate to complete a larger task?

Examples include sequential and parallel execution, dependencies,
delegation, partial completion, retry and recovery, duplicate-execution
prevention, compensation/rollback, and loop prevention.

Potential checks: - Dependency and handoff behavior - Correlation of
subtask results - Partial-failure handling - Duplicate-request
behavior - Retry safety and completion criteria

This domain moves beyond pairwise protocol compatibility into
multi-agent collaboration. It may require a scenario-based test harness
rather than a simple endpoint check.

### 10. Reliability and Resilience

Can interactions behave predictably under failure, load, and changing
conditions?

Examples include rate limits, quotas, retry/backoff, idempotency,
backpressure, circuit breakers, failover, graceful degradation, and
resource limits.

Potential checks: - Rate-limit and retry-after behavior - Idempotency -
Timeout and transient-failure handling - Recovery after service
interruption - Graceful handling of unavailable dependencies

A service can be protocol-conformant and still be unreliable in
production.

### 11. Observability and Diagnostics

Can participants and operators understand what happened during an
interaction?

Examples include correlation IDs, distributed trace context, structured
logs, metrics, error diagnostics, OpenTelemetry compatibility, and
cross-agent trace propagation.

Potential checks: - Correlation-ID propagation - Trace-context
propagation - Required diagnostic fields - Structured error
information - Trace continuity across agent handoffs

Observability does not make an interaction correct, but makes failures
diagnosable and behavior measurable.

### 12. Trust, Policy, and Governance

Can agents interact within the trust boundaries and policies established
by their owners and organizations?

Examples include agent trust and verification, trust boundaries, policy
restrictions, data-sharing rules, delegated authority, governance, audit
requirements, and verifiable metadata.

Potential checks: - Policy declaration and configuration - Required
trust metadata - Data-sharing restrictions - Delegation constraints -
Audit and accountability evidence

This domain includes technical checks, but also organizational
decisions. Clear Signal should report what it can verify and identify
what must be assessed outside the tool.

## 4. Distinctions Between Related Concepts

  -----------------------------------------------------------------------
  Concept                             Core question
  ----------------------------------- -----------------------------------
  Agent Readiness                     Is this agent or interface prepared
                                      to be consumed by an agent?

  Agent Interoperability              Can independent agents communicate,
                                      exchange information, and operate
                                      together correctly?

  Agent Compatibility                 Can this particular caller use this
                                      particular provider for a defined
                                      purpose?

  Agent Reliability                   Can the interaction remain
                                      dependable under expected operating
                                      conditions?

  Agent Trust                         Is this agent permitted and
                                      appropriate to interact with the
                                      other under applicable trust and
                                      policy rules?
  -----------------------------------------------------------------------

Readiness is often assessed from one agent's own interface, metadata,
and declared capabilities. Interoperability is relational: it concerns
interactions between two or more participants and often requires dynamic
testing.

An agent may be ready in isolation but incompatible with a particular
caller. Two agents may share a protocol but fail to interoperate because
their schemas, semantics, permissions, or lifecycle expectations differ.

## 5. Coverage Assessment of the Current Draft

  -----------------------------------------------------------------------
  Domain                  Draft coverage          Assessment
  ----------------------- ----------------------- -----------------------
  Protocol                Strong                  Core protocol families
  interoperability                                and compatibility
                                                  checks are addressed;
                                                  some modes and
                                                  extensions remain
                                                  outside scope.

  Discovery and identity  Partial                 Discovery and metadata
                                                  are present; broader
                                                  identity verification
                                                  needs more treatment.

  Capability              Partial                 Capability and skill
  interoperability                                descriptions are
                                                  covered; negotiation
                                                  and fallback need more
                                                  explicit treatment.

  Contract and schema     Strong                  OpenAPI, Protobuf, and
  interoperability                                MCP-related schemas are
                                                  significant parts of
                                                  the draft.

  Data and semantic       Partial                 Structural data and
  interoperability                                schema checks are
                                                  addressed; shared
                                                  meaning, units,
                                                  vocabularies, and
                                                  domain semantics need
                                                  more coverage.

  Authentication and      Strong, with limits     Important mechanisms
  authorization                                   and negative checks are
                                                  discussed; this is not
                                                  a complete security
                                                  assessment.

  Invocation and          Strong, with limits     Calls and responses are
  execution                                       covered, but not every
                                                  execution mode or side
                                                  effect can be
                                                  validated.

  Lifecycle and state     Partial                 A2A task lifecycle is
  management                                      discussed; broader
                                                  session, state,
                                                  expiration, and
                                                  recovery behavior could
                                                  be expanded.

  Workflow and            Limited                 Multi-agent
  orchestration                                   coordination,
                                                  dependencies,
                                                  compensation, and
                                                  workflow recovery need
                                                  a clearer conceptual
                                                  section.

  Reliability and         Limited                 Some failure behavior
  resilience                                      is covered, but
                                                  operational resilience
                                                  needs a distinct
                                                  domain.

  Observability and       Limited                 The draft acknowledges
  diagnostics                                     observability
                                                  limitations; trace
                                                  propagation and
                                                  cross-agent diagnostics
                                                  need fuller treatment.

  Trust, policy, and      Partial                 Security concepts are
  governance                                      present, but trust
                                                  boundaries, delegation,
                                                  data policy, and
                                                  governance should be
                                                  more explicit.
  -----------------------------------------------------------------------

**Overall assessment:** The draft is strongest in protocol, contract,
schema, authentication, and invocation concerns. It is less complete in
semantic interoperability, workflow orchestration, operational
resilience, observability, and governance.

This does not mean all twelve domains must be implemented in the first
release. It means the conceptual model should acknowledge them,
distinguish current capabilities from future scope, and avoid presenting
protocol conformance as proof of complete interoperability.

## 6. Recommended Testing Layers

Different domains require different forms of evidence.

### A. Static analysis

Evaluates declarations and artifacts without invoking the target: -
OpenAPI and schema validation - Protocol metadata checks - Capability
declaration checks - Version and compatibility analysis - Required
metadata checks

### B. Dynamic conformance testing

Invokes the target in a controlled manner: - Protocol handshakes - Valid
and invalid requests - Authentication and authorization tests - Response
validation - Lifecycle transitions - Error behavior

### C. Pairwise interoperability testing

Tests a defined caller-provider relationship: - Caller request versus
provider contract - Capability requirements versus provider
capabilities - Authentication expectations - Data and schema
compatibility - Version compatibility

### D. Scenario and workflow testing

Tests multi-step and multi-agent behavior: - Agent A delegates to Agent
B - Agent B invokes another capability - Results are returned and
correlated - A dependency fails and the workflow recovers - Duplicate
execution is prevented where required

### E. Operational and resilience testing

Evaluates behavior under realistic operating conditions: - Rate limits
and timeouts - Transient failures - Backpressure - Retry behavior -
Recovery and degradation

### F. Human and organizational assessment

Evaluates concerns that protocol tests alone cannot establish: - Whether
a business capability is accurately described - Whether an agent is
trusted by an organization - Whether data-sharing policies are
appropriate - Whether governance requirements are satisfied

A static check should not be presented as proof of runtime behavior. A
successful test should not be presented as proof of overall security or
trustworthiness.

## 7. Recommended Phased Roadmap

The roadmap is intentionally incremental. It provides a long-term model
without requiring Clear Signal to implement every domain immediately.

### Phase 1 --- Technical foundation

1.  Protocol and transport detection
2.  Protocol and version compatibility
3.  Discovery metadata and endpoint validation
4.  Capability declaration checks
5.  Contract and schema validation
6.  Data-structure compatibility
7.  Authentication and authorization basics

**Expected outcome:** Clear Signal can assess whether an agent exposes a
discoverable, technically compatible interface and whether basic
interactions can be performed within a defined test scope.

### Phase 2 --- Behavioral interoperability

1.  Invocation and response conformance
2.  Invalid-input and error behavior
3.  Lifecycle and state transitions
4.  Capability negotiation and fallback
5.  Semantic validation using explicit rules
6.  Pairwise caller-provider compatibility

**Expected outcome:** Clear Signal can evaluate whether two agents can
perform defined interactions correctly, not merely whether their
interfaces look compatible.

### Phase 3 --- Distributed agent collaboration

1.  Multi-agent task handoffs
2.  Context and correlation propagation
3.  Delegation and scoped authority
4.  Workflow dependencies and partial completion
5.  Retry, idempotency, and recovery
6.  Reliability and resilience checks
7.  Distributed tracing and diagnostics

**Expected outcome:** Clear Signal can test whether multiple agents can
coordinate a workflow and handle common failures predictably.

### Phase 4 --- Trust, policy, and governance

1.  Agent identity and trust evidence
2.  Trust boundaries
3.  Policy and data-sharing constraints
4.  Delegation policy checks
5.  Audit and accountability evidence
6.  Continuous assessment and policy drift

**Expected outcome:** Clear Signal can provide structured evidence about
whether interactions align with defined trust and governance
requirements, while separating automated evidence from organizational
judgment.

## 8. Reporting Model: Do Not Overstate What a Test Proves

Each result should communicate both the test outcome and the scope of
the evidence.

Recommended result dimensions: - **Execution status:** Was the check
executed? - **Outcome:** Did the observed behavior meet the expected
condition? - **Severity:** How important is a failure or warning? -
**Evidence:** What request, response, metadata, or artifact supports the
result? - **Scope:** Which protocol, version, endpoint, capability, or
agent pair was tested? - **Limitations:** What was not tested or cannot
be concluded?

Passed, Failed, Warning, and Not checked remain useful labels, but their
meaning must be unambiguous. A check marked Passed means only that its
specific assertion passed under the stated conditions. It does not imply
that the complete agent is secure, reliable, semantically correct, or
universally interoperable.

Not checked must not be confused with Passed. Lack of evidence is not
evidence of compatibility.

## 9. Editorial and Technical Clarifications for the Draft

### 9.1 Avoid absolute claims about cross-protocol applicability

Some validation domains apply across many protocols, but others are
protocol-specific, partially applicable, or not applicable. Consider
explicit applicability states: - Applicable - Partially applicable - Not
applicable - Not tested

### 9.2 Separate protocol support from complete protocol coverage

Listing a protocol as supported should not imply that every transport,
extension, streaming mode, authentication flow, or lifecycle feature is
tested. Document the exact supported scope for each checker.

### 9.3 Clarify what a successful check proves

A successful check proves only the assertion executed under the stated
conditions. It does not prove total security, production reliability,
semantic correctness, or universal compatibility.

### 9.4 Treat semantic interoperability as distinct from schema compatibility

Two messages can conform to the same schema and still carry different
meanings. Include examples involving units, timestamps, identifiers,
status values, and domain vocabulary.

### 9.5 Make pairwise compatibility explicit

An agent's readiness is not the same as compatibility with another
agent. Identify checks as single-agent, caller-provider, or multi-agent
workflow checks.

### 9.6 Add workflow and operational dimensions to the long-term model

Retries, duplicate execution, partial completion, recovery, rate limits,
and trace propagation are important interoperability concerns. They can
be future phases but should appear in the conceptual model.

### 9.7 Resolve internal coverage inconsistencies

Review protocol lists and check identifiers across the overview,
chapters, and appendix. For example, if a check says no protocol
responded, its listed protocol set should align with the protocol set
actually probed by the implementation and described elsewhere.

### 9.8 Qualify Protobuf compatibility statements

Protobuf compatibility is nuanced. Field numbers and wire types are
central to binary wire compatibility; field names also matter to
generated APIs, source-level usage, and JSON representations. Explain
the exact compatibility direction and context being evaluated rather
than reducing compatibility to a simplistic rule that a field's type
must never change.

## 10. Suggested Positioning for Clear Signal

**Concise positioning**

> Clear Signal evaluates agent interoperability through protocol,
> contract, capability, security, and behavioral validation. It helps
> engineering teams determine whether agents can discover one another,
> communicate, exchange compatible information, invoke capabilities, and
> coordinate interactions within defined technical and policy
> boundaries.

**Longer-term description**

> Clear Signal is an agent interoperability testing and assurance
> platform. It provides static analysis, dynamic conformance tests,
> pairwise compatibility checks, and workflow-level validation across
> agent protocols and interfaces. Its reports distinguish verified
> behavior from untested areas and from concerns that require
> operational or organizational assessment.

These statements preserve the practical engineering focus without
claiming that a finite set of tests can certify every aspect of an
agent.

## 11. Final Recommendation

Keep the current book's protocol and contract foundation. Do not expand
the first implementation indiscriminately.

Instead: 1. Introduce the twelve-domain model as the broader definition
of Agent Interoperability. 2. Map the current chapters and checks to
those domains. 3. Mark each capability as implemented, partially
implemented, planned, or outside current scope. 4. Add concise
conceptual explanations for underrepresented domains. 5. Keep
implementation incremental, beginning with protocol and contract
validation. 6. Make every report state what was tested, what passed,
what failed, and what remains unknown.

**The central conceptual shift:** Agent interoperability is not simply
the ability of two agents to speak the same protocol. It is the ability
of independent agents to discover, understand, trust, and work with one
another correctly within a defined interaction.

That broader definition gives Clear Signal a coherent long-term
direction while allowing the desktop application to evolve one testable
capability at a time.
