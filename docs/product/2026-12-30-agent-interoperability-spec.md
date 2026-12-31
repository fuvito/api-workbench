# ClearSignal --- Agent Interoperability

## Product Concept and Protocol Contract Validation Specification

**Status:** Initial implementation reference\
**Product:** ClearSignal Desktop\
**Capability:** Agent Interoperability\
**First iteration:** Protocol Contract Validation\
**Immediate implementation target:** gRPC\
**Audience:** Product owner, developers, and coding agents

------------------------------------------------------------------------

# 1. Executive Summary

ClearSignal's existing **Agent Readiness** capability, initially focused
on A2A (Agent-to-Agent), will evolve into a broader capability called
**Agent Interoperability**.

The goal is to validate whether services, tools, and agents can
communicate correctly and consistently through their declared protocols
and contracts.

The evolution is incremental. ClearSignal should retain and reuse the
existing technical foundation rather than rewrite the application or
attempt to implement every protocol at once.

The first capability is **Protocol Contract Validation**.

This name is preferred over "Protocol Agreement":

-   A **protocol** defines the rules and mechanics of communication.
-   A **contract** defines the operations, messages, schemas,
    constraints, and expected behavior exposed by an implementation.
-   **validation** describes ClearSignal's job: inspect and test whether
    an implementation conforms to the protocol and contract.

A protocol contract is not necessarily a single file. Depending on the
protocol, it may be described by an OpenAPI document, Protobuf
definitions, a GraphQL schema, a JSON-RPC specification, an MCP
capability exchange, an A2A Agent Card, or an observed protocol
handshake.

**Core principle:** a successful connection does not prove
interoperability. ClearSignal must distinguish transport connectivity,
protocol conformance, contract conformance, and behavioral validation.

------------------------------------------------------------------------

# 2. Product Evolution

## 2.1 From Agent Readiness to Agent Interoperability

Agent Readiness asks whether an agent is ready to participate in an
agent ecosystem.

Agent Interoperability asks whether two or more systems can discover,
address, communicate with, and correctly interpret each other.

The broader capability includes:

-   Protocol and transport compatibility.
-   Contract and schema validation.
-   Service and capability discovery.
-   Request, response, and event validation.
-   Version and compatibility analysis.
-   Authentication and authorization checks.
-   Error and timeout behavior.
-   Cross-agent communication and task execution.

Existing A2A functionality remains valuable. It becomes one
protocol-specific capability within the broader Agent Interoperability
area.

## 2.2 Conceptual Capability Areas

The product can evolve through these areas:

1.  **Protocol Contract Validation** --- validate protocol endpoints and
    their published or supplied contracts.
2.  **Discovery and Invocation** --- discover services, methods, tools,
    and agent capabilities; invoke them where appropriate.
3.  **Data and Schema Interoperability** --- validate message
    structures, serialization, schema compatibility, and version
    behavior.
4.  **Security and Identity Interoperability** --- validate
    authentication, authorization, identity propagation, and security
    configuration.
5.  **Cross-Agent Interoperability** --- validate end-to-end
    interactions between agents using supported protocols.

These are product evolution areas, not prerequisites for the first
release. Deliver working increments.

------------------------------------------------------------------------

# 3. Terminology and Validation Model

Use the following terms consistently.

  -----------------------------------------------------------------------
  Term                                Meaning
  ----------------------------------- -----------------------------------
  Endpoint                            Network address or connection
                                      target for a service or agent

  Transport                           Underlying communication mechanism,
                                      such as TCP, TLS, HTTP/1.1, HTTP/2,
                                      or WebSocket

  Protocol                            Communication rules, message
                                      framing, operations, and lifecycle

  Contract                            Declared operations, schemas,
                                      message types, constraints, and
                                      expected behavior

  Schema                              Formal description of data
                                      structures and types

  Discovery                           Mechanism for learning what a
                                      service or agent exposes

  Invocation                          Calling an operation, method, tool,
                                      or capability

  Conformance                         Whether observed behavior follows
                                      protocol and contract requirements

  Compatibility                       Whether versions or implementations
                                      can work together

  Interoperability                    Whether independent systems can
                                      successfully exchange and interpret
                                      information
  -----------------------------------------------------------------------

## 3.1 Validation Layers

Every protocol adapter should map its checks to these common layers
where applicable:

1.  **Configuration** --- are the target and required inputs valid?
2.  **Reachability** --- can the target be reached?
3.  **Transport** --- can the required transport and security handshake
    be established?
4.  **Protocol** --- does the endpoint speak the expected protocol?
5.  **Discovery** --- can its services, operations, schema, or
    capabilities be discovered?
6.  **Contract** --- does the implementation match the supplied or
    discovered contract?
7.  **Invocation** --- can representative operations be called?
8.  **Behavior** --- do results, errors, and lifecycle behavior match
    expectations?
9.  **Security** --- are identity and access controls handled as
    expected?
10. **Performance and resilience** --- are latency, limits, timeout, and
    recovery behavior acceptable?

Not every layer applies to every protocol. Unsupported or unavailable
checks must be reported as such, not silently passed.

## 3.2 Result Semantics

Use a shared result model across protocol adapters.

Recommended statuses:

-   `PASS` --- the check ran and met its criteria.
-   `FAIL` --- the check ran and violated its criteria.
-   `WARNING` --- the check ran and found a concern that is not
    necessarily a conformance failure.
-   `SKIPPED` --- the check was intentionally not run.
-   `NOT_SUPPORTED` --- the protocol or target does not provide the
    capability.
-   `INCONCLUSIVE` --- available evidence was insufficient to determine
    the outcome.

A missing optional feature must not automatically be a failure. For
example, gRPC reflection is optional, and GraphQL introspection may be
disabled by policy.

Each result should include, where relevant:

-   Check ID and check name.
-   Protocol and validation layer.
-   Target endpoint or service.
-   Status.
-   Expected behavior.
-   Actual behavior.
-   Diagnostic message.
-   Evidence or response metadata.
-   Execution duration.
-   Timestamp.
-   Remediation hint.
-   Whether the check was active, passive, or dependent on user-provided
    input.

Avoid storing credentials, authorization headers, secrets, or sensitive
payloads in reports.

------------------------------------------------------------------------

# 4. Protocol Roadmap

The implementation sequence established for ClearSignal is:

  ----------------------------------------------------------------------------------
                  Order Protocol         Contract or      Main validation focus
                                         description      
                                         source           
  --------------------- ---------------- ---------------- --------------------------
                      1 REST / HTTP      OpenAPI, HTTP    Routes, methods,
                                         semantics,       parameters, status codes,
                                         optional         headers, request/response
                                         examples         schemas

                      2 JSON-RPC         JSON-RPC         Request envelope, IDs,
                                         specification    methods, params,
                                         and method       result/error envelope
                                         definitions      

                      3 gRPC             Protobuf         HTTP/2, service/method
                                         `.proto` files   definitions, message
                                         or descriptor    schemas, RPC behavior
                                         sets             

                      4 GraphQL          GraphQL schema / Schema, operations,
                                         SDL or           variables, validation,
                                         introspection    execution, errors
                                         result           

                      5 WebSocket        WebSocket        Upgrade, frames, message
                                         handshake plus   schema, lifecycle,
                                         application      heartbeat, reconnect
                                         message contract 

                      6 MCP              MCP              Initialization, version
                                         specification    negotiation, capabilities,
                                         and negotiated   tools/resources/prompts,
                                         capabilities     JSON-RPC messages

                      7 A2A              A2A              Agent discovery,
                                         specification    capabilities, task
                                         and Agent Card   lifecycle, messages,
                                                          artifacts, streaming
  ----------------------------------------------------------------------------------

The order is a delivery roadmap, not a statement that one protocol is
more important than another. Existing A2A code should be preserved and
mapped into the broader model.

**MCP and A2A are not interchangeable.** MCP commonly connects an AI
application or agent to tools and context providers. A2A is designed for
communication and collaboration between agents. ClearSignal should
validate each according to its own specification.

------------------------------------------------------------------------

# 5. Shared Protocol Contract Validation Workflow

Each protocol adapter should follow a recognizable workflow while
retaining protocol-specific checks.

## Step 1 --- Configure the target

Collect only the information needed for the selected protocol:

-   Target URL, host, or address.
-   Port, if not included in the address.
-   Transport/security settings.
-   Authentication configuration, if required.
-   Optional contract or schema source.
-   Optional test inputs and expected outcomes.

Validate configuration locally before making network calls.

## Step 2 --- Establish reachability

Check DNS resolution and network connectivity where applicable.

Report the exact failure layer. A DNS failure is not a
protocol-conformance failure.

## Step 3 --- Establish transport

Validate the required transport:

-   TCP connection.
-   TLS handshake and certificate information, when applicable.
-   HTTP version or protocol negotiation, where relevant.
-   WebSocket upgrade, where relevant.

Do not claim protocol support solely because a TCP port is open.

## Step 4 --- Verify protocol behavior

Perform a protocol-specific handshake or minimal safe request.

Confirm that the response is consistent with the selected protocol.
Record relevant status codes, headers, negotiated versions, and protocol
error codes.

## Step 5 --- Obtain the contract

Use the best available source:

-   User-supplied contract file.
-   Published contract URL.
-   Protocol discovery or reflection.
-   Introspection or capability response.
-   Existing application metadata.

Record the source and whether it is authoritative, supplied, discovered,
or inferred.

If a contract is unavailable, continue with checks that do not require
it and clearly mark contract-dependent checks as skipped or
inconclusive.

## Step 6 --- Parse and validate the contract

Check that the contract is syntactically valid and internally
consistent.

Examples include:

-   Duplicate or invalid identifiers.
-   Unsupported schema constructs.
-   Invalid references.
-   Missing message or type definitions.
-   Invalid operation definitions.
-   Inconsistent request and response declarations.

## Step 7 --- Compare implementation with contract

Where both a reference contract and implementation metadata are
available, compare them.

Check for:

-   Missing or additional operations.
-   Type mismatches.
-   Required versus optional field changes.
-   Request and response incompatibilities.
-   Version differences.
-   Deprecated or removed elements.

Distinguish a strict conformance check from a compatibility assessment.
An additional operation may be acceptable for some consumers even if it
differs from an exact contract snapshot.

## Step 8 --- Execute representative operations

Run safe, user-authorized tests.

Prefer read-only operations by default. Mutations, task creation, tool
execution, and other state-changing operations should require explicit
test configuration or a controlled test environment.

Validate request encoding, response decoding, status or error behavior,
and expected results.

## Step 9 --- Validate errors and edge cases

Test appropriate cases such as:

-   Malformed request.
-   Missing required input.
-   Invalid type.
-   Unknown operation.
-   Unauthorized request.
-   Timeout.
-   Server-side failure.
-   Empty or partial response.

Do not send destructive or high-volume tests against production systems
without explicit authorization.

## Step 10 --- Report findings

Produce normalized results with evidence and actionable diagnostics.

The report should distinguish:

-   Connectivity success.
-   Protocol conformance.
-   Contract conformance.
-   Invocation success.
-   Security observations.
-   Performance observations.
-   Checks not run and why.

------------------------------------------------------------------------

# 6. Protocol-Specific Validation Checklists

## 6.1 REST / HTTP Contract Validation

### Contract sources

-   OpenAPI 3.x document, when available.
-   User-provided API specification.
-   Endpoint and operation configuration.
-   HTTP semantics and observed responses.

### Required configuration

-   Base URL.
-   Optional OpenAPI document or URL.
-   Authentication configuration.
-   Optional environment variables and test data.

### Validation steps

**A. Endpoint and transport**

-   Validate URL syntax.
-   Resolve host and establish connectivity.
-   Validate TLS configuration when HTTPS is used.
-   Record negotiated HTTP version where available.
-   Record redirects and final destination.

**B. API contract parsing**

-   Parse OpenAPI document.
-   Validate document structure and references.
-   Identify paths, methods, parameters, request bodies, and responses.
-   Identify schemas, required properties, formats, enums, and
    constraints.
-   Identify authentication schemes and security requirements.

**C. Operation conformance**

For each selected operation:

-   Verify the route and HTTP method.
-   Validate path, query, and header parameters.
-   Validate required and optional inputs.
-   Validate request content type and body schema.
-   Validate expected response status codes.
-   Validate response headers and content type.
-   Validate response body against the declared schema.

**D. HTTP behavior**

-   Check appropriate status-code behavior.
-   Check content negotiation.
-   Check method semantics.
-   Check redirect behavior.
-   Check caching headers when declared or relevant.
-   Check idempotency expectations where applicable.
-   Check pagination and filtering conventions when declared.

**E. Error behavior**

-   Validate documented error responses.
-   Check malformed and invalid inputs.
-   Check authentication and authorization failures.
-   Check whether unexpected server errors expose sensitive information.

**F. Compatibility**

-   Compare two OpenAPI versions or a baseline with the current
    specification.
-   Detect removed paths or operations.
-   Detect removed or renamed properties.
-   Detect type and format changes.
-   Detect optional-to-required changes.
-   Detect response status or schema changes.

### REST completion criteria

ClearSignal can load or accept an API contract, inspect operations,
execute selected requests, validate responses against schemas, and
report contract differences.

------------------------------------------------------------------------

## 6.2 JSON-RPC Contract Validation

### Contract sources

JSON-RPC defines the message envelope, but it does not by itself define
an application's complete method catalog or parameter schemas.
ClearSignal may need a user-provided method contract or
application-specific definitions.

### Required configuration

-   Endpoint URL or transport target.
-   JSON-RPC version, normally `2.0`.
-   Method definitions or test cases, when available.
-   Authentication and transport configuration.

### Validation steps

**A. Transport**

-   Establish the configured HTTP, WebSocket, or other supported
    transport.
-   Validate transport-specific behavior separately from JSON-RPC
    message behavior.

**B. Request envelope**

Validate:

-   `jsonrpc` is `"2.0"`.
-   `method` is a string.
-   `params`, if present, is an object or array.
-   `id`, if present, follows the JSON-RPC rules.
-   Notifications omit `id`.

**C. Response envelope**

Validate:

-   Response `jsonrpc` is `"2.0"`.
-   Response ID corresponds to the request ID.
-   A response contains either `result` or `error`, but not both.
-   Error object includes the required code and message.
-   Additional error data is handled correctly.

**D. Method contract**

When a method catalog is supplied:

-   Validate method names.
-   Validate required and optional parameters.
-   Validate parameter types and structures.
-   Validate result schemas.
-   Validate documented application error codes.

**E. Protocol behavior**

-   Test valid requests.
-   Test notifications and confirm no response is expected.
-   Test unknown methods.
-   Test invalid request envelopes.
-   Test invalid parameters.
-   Test batch requests if supported by the target.
-   Validate response correlation for concurrent requests.

**F. Compatibility**

-   Compare method catalogs and parameter/result schemas.
-   Detect removed or renamed methods.
-   Detect parameter and result type changes.
-   Detect changes to required parameters and error semantics.

### JSON-RPC completion criteria

ClearSignal validates JSON-RPC envelopes independently of application
method contracts, then validates method parameters and results when
method definitions are available.

------------------------------------------------------------------------

## 6.3 gRPC Contract Validation

### Contract sources

-   Protobuf `.proto` files.
-   Compiled Protobuf descriptor set.
-   gRPC server reflection, if enabled.
-   User-provided service and method definitions.

Reflection is optional. Its absence must not automatically fail the gRPC
protocol check.

### Required configuration

-   Server address and port.
-   TLS or plaintext configuration.
-   Optional service and method selection.
-   Optional `.proto` files or descriptor set.
-   Optional metadata and test payloads.

### Validation steps

**A. Connectivity and transport**

-   Validate host resolution.
-   Establish TCP connectivity.
-   Validate TLS handshake where applicable.
-   Confirm HTTP/2 negotiation.
-   Capture certificate and negotiation diagnostics without exposing
    secrets.

**B. gRPC protocol verification**

-   Confirm the endpoint exhibits gRPC behavior.
-   Validate gRPC response headers and trailers where applicable.
-   Interpret gRPC status codes.
-   Distinguish HTTP transport errors from gRPC application status
    errors.

**C. Service discovery**

-   Attempt server reflection when configured and supported.
-   List available services and methods.
-   Record reflection unavailable or disabled as a capability
    observation, not an automatic failure.
-   Allow a supplied descriptor set or `.proto` contract to serve as the
    source when reflection is unavailable.

**D. Protobuf contract parsing**

-   Parse syntax and package declarations.
-   Parse messages, fields, enums, services, and RPC methods.
-   Validate field numbers and types.
-   Validate request and response message references.
-   Inspect streaming method declarations.
-   Detect reserved field numbers and names.
-   Detect invalid or duplicate definitions.

**E. Wire-format and schema considerations**

-   Validate field-number stability when comparing schema versions.
-   Detect reuse of removed field numbers or names.
-   Detect incompatible field-type changes.
-   Understand wire types when interpreting encoded messages.
-   Distinguish wire compatibility from semantic compatibility.
-   Do not assume field declaration order determines serialized field
    order.

**F. RPC invocation**

-   Serialize a valid request.
-   Invoke selected unary methods.
-   Deserialize and validate responses.
-   Validate status codes and trailers.
-   Test deadlines and timeouts.
-   Test metadata handling.
-   Test streaming RPCs in a later or explicitly enabled scope.

**G. Compatibility**

Compare a baseline descriptor or `.proto` contract with the current
contract:

-   Removed services or methods.
-   Changed RPC request or response types.
-   Unary-to-streaming or streaming-shape changes.
-   Removed fields.
-   Reused field numbers.
-   Incompatible field-type changes.
-   Enum value changes.
-   Package and service identity changes.

### gRPC completion criteria

ClearSignal can connect to a configured gRPC endpoint, verify HTTP/2 and
gRPC behavior, inspect a supplied or reflected service definition, parse
Protobuf contracts, execute selected safe calls, and report
compatibility findings.

------------------------------------------------------------------------

## 6.4 GraphQL Contract Validation

### Contract sources

-   GraphQL SDL schema.
-   Introspection result, if enabled.
-   User-provided schema file or endpoint.

Introspection may be disabled intentionally. A supplied SDL file can
still be used for contract validation.

### Required configuration

-   GraphQL endpoint URL.
-   Optional schema SDL or introspection result.
-   Authentication configuration.
-   Queries, mutations, and variables for execution tests.

### Validation steps

**A. Endpoint and transport**

-   Validate endpoint reachability.
-   Validate HTTPS/TLS where applicable.
-   Confirm expected GraphQL-over-HTTP behavior.
-   Record supported request content types and response formats.

**B. Schema acquisition and parsing**

-   Load SDL or perform introspection where allowed.
-   Parse object, scalar, enum, interface, union, and input types.
-   Identify query, mutation, and subscription root types.
-   Validate schema references and type relationships.

**C. Operation validation**

-   Validate query syntax.
-   Validate selected fields.
-   Validate arguments and variable definitions.
-   Validate variable types and required values.
-   Validate fragments and aliases.
-   Detect unknown fields and invalid selections.

**D. Query execution**

-   Execute selected read-only queries.
-   Validate returned data against expected shapes.
-   Validate nested object resolution.
-   Validate nullability behavior.
-   Validate pagination and filtering when defined.

**E. Mutation testing**

-   Run only in a controlled environment or with explicit user
    authorization.
-   Validate input types and required fields.
-   Validate mutation response shape.
-   Validate expected errors and state changes where safe.

**F. Error behavior**

-   Validate syntax and validation errors.
-   Validate resolver errors.
-   Check GraphQL responses containing both `data` and `errors`.
-   Validate error paths and locations where present.
-   Distinguish HTTP status from GraphQL execution outcome.

**G. Subscription testing**

-   Validate subscription operation rules.
-   Validate WebSocket or other supported subscription transport.
-   Validate event payload shape and delivery.
-   Validate connection lifecycle and cancellation.

**H. Security and resource controls**

-   Validate authentication and authorization behavior.
-   Check field-level access where test identities are available.
-   Check query depth and complexity limits.
-   Check introspection policy without assuming introspection must be
    enabled.
-   Avoid unbounded or destructive query tests.

**I. Compatibility**

-   Detect removed fields and types.
-   Detect changed field or argument types.
-   Detect optional-to-required argument changes.
-   Detect changes to nullability.
-   Detect removed enum values.
-   Identify deprecated fields as warnings where appropriate.

### GraphQL completion criteria

ClearSignal can load or obtain a schema, validate operations, execute
selected queries, validate responses and errors, and compare schema
versions for compatibility.

------------------------------------------------------------------------

## 6.5 WebSocket Contract Validation

### Contract sources

WebSocket standard behavior plus an application-specific message
contract. The WebSocket protocol does not define the application payload
schema.

Possible contract sources include JSON Schema, AsyncAPI, Protobuf, or a
user-defined message specification.

### Required configuration

-   WebSocket URL (`ws://` or `wss://`).
-   Optional subprotocols.
-   Authentication configuration.
-   Optional message schema or AsyncAPI document.
-   Optional test messages and expected responses.

### Validation steps

**A. Endpoint and handshake**

-   Validate URL and reachability.
-   Validate TLS for `wss://`.
-   Perform the HTTP Upgrade handshake.
-   Validate status `101 Switching Protocols` on a successful classic
    WebSocket handshake.
-   Validate required and negotiated subprotocols.
-   Validate origin and authentication behavior where configured.

**B. Frame and message behavior**

-   Validate text and binary message handling.
-   Validate message boundaries and fragmentation behavior where
    testable.
-   Validate close frames and close codes.
-   Validate ping/pong behavior.

**C. Application contract**

-   Validate outgoing message schema.
-   Validate incoming message schema.
-   Validate message type, event name, and required fields.
-   Validate correlation IDs and response matching where defined.
-   Validate ordering expectations where the application contract
    requires them.

**D. Lifecycle and resilience**

-   Validate connection establishment and closure.
-   Validate heartbeat behavior.
-   Validate idle timeout behavior.
-   Validate reconnect behavior in a controlled test.
-   Validate behavior after server restart or network interruption where
    configured.

**E. Security**

-   Validate TLS and authentication configuration.
-   Check authorization for protected message types.
-   Check origin policy where relevant.
-   Check that sensitive data is not exposed in errors or logs.

### WebSocket completion criteria

ClearSignal can establish a WebSocket session, validate handshake and
lifecycle behavior, exchange configured messages, validate payloads
against an application contract, and report protocol and message-level
findings.

------------------------------------------------------------------------

## 6.6 MCP --- Model Context Protocol Contract Validation

### Contract sources

-   MCP specification version.
-   Initialization and capability negotiation responses.
-   Tool, resource, and prompt definitions exposed by the server.
-   User-supplied expectations or baselines.

MCP uses JSON-RPC message structures, but MCP adds its own lifecycle,
capabilities, and semantic rules. JSON-RPC envelope validation alone is
not sufficient for MCP conformance.

### Required configuration

-   MCP server connection target.
-   Transport configuration supported by the implementation.
-   Authentication configuration, if required.
-   Optional expected MCP version and capability baseline.
-   Optional test identity and safe tool/resource test configuration.

### Validation steps

**A. Transport**

-   Establish the configured MCP transport.
-   Validate transport-specific connection and session behavior.
-   Validate TLS and authentication where applicable.
-   Record transport failures separately from MCP protocol failures.

**B. Initialization**

-   Send a valid initialization request.
-   Validate protocol version negotiation.
-   Validate client capability declaration and server response.
-   Validate server information and negotiated capabilities.
-   Send the required initialized notification when specified by the
    protocol version and transport flow.

**C. Capability discovery**

Inspect capabilities exposed by the server, including as applicable:

-   Tools.
-   Resources.
-   Prompts.
-   Logging.
-   Completions.
-   Sampling-related capabilities.
-   Other specification-defined capabilities.

Validate that advertised capabilities are consistent with supported
operations.

**D. Tool validation**

-   List tools.
-   Validate tool names and descriptions.
-   Validate input schemas.
-   Validate required and optional arguments.
-   Invoke only explicitly approved, safe test tools.
-   Validate tool result content and error behavior.
-   Check behavior for invalid arguments and unknown tools.

**E. Resource validation**

-   List resources where supported.
-   Validate resource identifiers and metadata.
-   Read selected safe resources.
-   Validate returned content and MIME information where applicable.
-   Validate resource templates if exposed.

**F. Prompt validation**

-   List prompts where supported.
-   Validate prompt argument definitions.
-   Retrieve selected prompts with valid arguments.
-   Validate returned message structures.

**G. Notifications and lifecycle**

-   Validate supported notifications.
-   Validate capability-change notifications where applicable.
-   Validate cancellation and progress behavior where supported.
-   Validate session termination and reconnection behavior according to
    the selected transport.

**H. Errors and compatibility**

-   Validate JSON-RPC envelope behavior and MCP-specific error
    semantics.
-   Validate unsupported method behavior.
-   Compare negotiated protocol versions.
-   Compare tool, resource, and prompt definitions against a baseline.
-   Detect removed capabilities and changed input schemas.

**I. Security**

-   Validate authentication and authorization.
-   Check access control for tools and resources.
-   Avoid invoking tools that can change external state unless
    explicitly authorized.
-   Redact credentials and sensitive tool results from reports.
-   Treat server-provided descriptions and content as untrusted data.

### MCP completion criteria

ClearSignal can establish an MCP connection, initialize and negotiate
capabilities, inspect tools/resources/prompts, validate their
definitions, and execute explicitly selected safe tests.

------------------------------------------------------------------------

## 6.7 A2A --- Agent-to-Agent Protocol Contract Validation

### Contract sources

-   A2A specification version.
-   Agent Card.
-   Agent endpoint and transport behavior.
-   Declared skills, capabilities, input/output modes, and
    authentication requirements.
-   User-provided baseline or expected Agent Card.

The Agent Card is a central discovery and contract artifact. It
describes an agent's identity, endpoint, capabilities, skills, and
supported interaction characteristics.

### Required configuration

-   Agent endpoint or Agent Card URL.
-   Optional supplied Agent Card.
-   Authentication configuration.
-   Optional expected protocol version.
-   Test message or task inputs.
-   Controlled test environment for task execution.

### Validation steps

**A. Agent discovery**

-   Locate or load the Agent Card.
-   Validate that it is parseable and conforms to the applicable A2A
    version.
-   Validate agent identity and endpoint information.
-   Inspect declared skills and capabilities.
-   Inspect supported input/output modalities.
-   Inspect security schemes and requirements.
-   Compare discovered metadata with a supplied baseline where
    available.

**B. Endpoint and transport**

-   Validate endpoint reachability.
-   Validate TLS and authentication configuration.
-   Confirm the expected A2A communication behavior for the selected
    specification version.
-   Distinguish transport success from A2A conformance.

**C. Protocol and version validation**

-   Identify the applicable A2A protocol version.
-   Validate required request and response structures.
-   Validate method or operation availability according to the selected
    version.
-   Report unsupported or incompatible version behavior.

**D. Message and task contract**

-   Validate message structure.
-   Validate roles and message parts.
-   Validate task identifiers and context identifiers where applicable.
-   Validate accepted input modalities.
-   Validate artifact and output structures.
-   Validate metadata handling where specified.

**E. Task lifecycle**

Where supported by the selected A2A version:

-   Submit a controlled task.
-   Validate accepted or rejected task behavior.
-   Track task state transitions.
-   Validate completion and failure states.
-   Validate cancellation.
-   Validate returned artifacts.
-   Validate task and context correlation.

**F. Streaming and asynchronous behavior**

Where supported:

-   Validate streaming setup.
-   Validate event or update structures.
-   Validate ordering and correlation.
-   Validate terminal events.
-   Validate interruption and reconnection behavior according to the
    protocol and transport.

**G. Error behavior**

-   Validate malformed requests.
-   Validate unsupported operations.
-   Validate authentication and authorization failures.
-   Validate task-level errors.
-   Validate transport failures separately from task failures.

**H. Compatibility**

Compare Agent Card and protocol baselines:

-   Removed or renamed skills.
-   Changed input/output modes.
-   Changed endpoint or security requirements.
-   Changed capability declarations.
-   Changed protocol version support.
-   Incompatible message or task contract changes.

**I. Security**

-   Validate authentication requirements.
-   Check authorization for task submission and access.
-   Avoid sending sensitive data in test tasks.
-   Treat Agent Card descriptions and agent responses as untrusted
    content.
-   Redact tokens and sensitive payloads.

### A2A completion criteria

ClearSignal can discover or load an Agent Card, validate its declared
capabilities and protocol version, establish communication, submit
controlled test tasks, validate task lifecycle and artifacts, and report
compatibility findings.

------------------------------------------------------------------------

# 7. Cross-Protocol Comparison and Common Reporting

The common reporting model should not erase protocol differences. It
should normalize how results are presented while retaining
protocol-specific evidence.

## 7.1 Suggested Report Sections

1.  Target and execution configuration.
2.  Protocol and version detected.
3.  Contract source and version.
4.  Connectivity and transport results.
5.  Protocol conformance results.
6.  Discovery results.
7.  Contract/schema validation results.
8.  Invocation and behavior results.
9.  Security observations.
10. Compatibility findings.
11. Skipped, unsupported, and inconclusive checks.
12. Summary and remediation guidance.

## 7.2 Compatibility Categories

Use explicit compatibility classifications:

-   **Breaking** --- likely to break an existing consumer or violate a
    required contract.
-   **Potentially breaking** --- impact depends on consumer behavior or
    implementation details.
-   **Non-breaking** --- change is generally compatible under the
    applicable protocol rules.
-   **Informational** --- change or observation does not establish
    incompatibility.

Compatibility rules must be protocol-aware. For example:

-   Protobuf field numbers have wire-format significance; field
    declaration order does not.
-   GraphQL nullability changes can affect clients.
-   REST response schema changes can break consumers even if the HTTP
    endpoint remains available.
-   A JSON-RPC method's application-specific parameter schema is not
    defined by JSON-RPC itself.
-   MCP capability discovery has semantics beyond JSON-RPC envelopes.
-   A2A Agent Card changes can alter discoverability and declared agent
    capabilities.
-   WebSocket payload compatibility depends on the application message
    contract.

------------------------------------------------------------------------

# 8. Architecture Direction

The existing ClearSignal technical foundation should be retained. This
is a capability expansion, not a request to rewrite the desktop
application.

## 8.1 Conceptual Architecture

``` text
ClearSignal Desktop
        |
        v
Agent Interoperability
        |
        v
Protocol Contract Validation
        |
        +---------+----------+----------+----------+
        |         |          |          |          |
        v         v          v          v          v
       REST    JSON-RPC     gRPC     GraphQL   WebSocket
        |         |          |          |          |
        +---------+----------+----------+----------+
                           |
                           v
                    Protocol Adapters
                           |
                           v
                   Common Validation
                        Contracts
                           |
                           v
                    Normalized Results
                           |
                           v
                      Reporting
```

MCP and A2A adapters are added to the same model, while preserving their
distinct protocol-specific behavior.

## 8.2 Adapter Responsibilities

Each protocol adapter should:

-   Validate protocol-specific configuration.
-   Establish or inspect the appropriate connection.
-   Obtain or parse the relevant contract.
-   Run applicable checks.
-   Return normalized results.
-   Preserve protocol-specific diagnostics and evidence.
-   Identify checks that cannot be performed and explain why.

## 8.3 Avoid Over-Abstraction

Do not force REST, gRPC, GraphQL, WebSocket, MCP, and A2A into an
artificial universal request/response model.

They have different contracts, discovery mechanisms, execution models,
and lifecycles.

Build a common validation framework and independent protocol adapters.
Reuse shared utilities only where the behavior is genuinely common.

------------------------------------------------------------------------

# 9. First Implementation: gRPC

The immediate implementation target is the gRPC test group.

## 9.1 Initial Scope

Implement the smallest useful vertical slice:

1.  Add or expose the Agent Interoperability entry point in the existing
    desktop application.
2.  Add Protocol Contract Validation as the first capability.
3.  Add gRPC endpoint configuration.
4.  Implement connectivity and transport checks.
5.  Verify HTTP/2 and gRPC behavior.
6.  Support a supplied `.proto` file or descriptor set.
7.  Inspect service and method definitions.
8.  Add server reflection inspection when available.
9.  Execute a selected safe unary RPC when sufficient contract and test
    input are available.
10. Present normalized results in the existing reporting UI.

Do not make server reflection mandatory. Do not require a `.proto` file
for basic connectivity checks. Make the difference between "endpoint
reachable" and "contract validated" visible.

## 9.2 gRPC Minimum Acceptance Criteria

The first gRPC increment is complete when:

-   A user can configure a target endpoint.
-   ClearSignal reports DNS, TCP, and TLS outcomes as applicable.
-   ClearSignal can verify HTTP/2 negotiation where supported by the
    client stack.
-   ClearSignal can distinguish gRPC protocol responses from generic
    HTTP failures.
-   ClearSignal can parse a supplied Protobuf contract.
-   ClearSignal can inspect service and method definitions.
-   Reflection is attempted only as an optional discovery path.
-   Applicable checks produce normalized results.
-   Diagnostics are useful and do not expose secrets.
-   Existing ClearSignal functionality remains operational.

Advanced streaming tests, deep schema compatibility analysis, load
testing, and broad security testing can follow as separate increments.

------------------------------------------------------------------------

# 10. Implementation Discipline

The purpose of this document is to establish enough direction to start
coding, not to delay implementation with exhaustive design.

Follow these principles:

-   Inspect the existing codebase before proposing structural changes.
-   Reuse the existing UI, state management, persistence, and reporting
    facilities where practical.
-   Preserve current Agent Readiness/A2A functionality.
-   Implement one protocol at a time.
-   Deliver vertical slices that can be run and verified.
-   Keep protocol-specific logic isolated.
-   Add tests alongside each increment.
-   Avoid speculative frameworks and premature abstractions.
-   Document assumptions and unsupported checks.
-   Do not silently classify unavailable checks as passes.
-   Do not run destructive tests without explicit authorization.

## 10.1 Suggested Coding-Agent Assignment

Start by asking the coding agent to:

1.  Inspect the existing ClearSignal repository and identify the current
    Agent Readiness/A2A implementation.
2.  Identify the existing application architecture, extension points, UI
    patterns, and test infrastructure.
3.  Map existing components to the Agent Interoperability concept.
4.  Identify the smallest safe changes needed to introduce Protocol
    Contract Validation.
5.  Propose a concrete, ordered implementation plan for the first gRPC
    vertical slice.
6.  Identify dependencies and technical risks.
7.  Implement the first small increment only after the plan is reviewed.
8.  Run existing and new tests and report what is implemented, verified,
    and still missing.

The coding agent must not rewrite the existing foundation simply to
match the conceptual architecture in this document.

------------------------------------------------------------------------

# 11. Definition of Product Progress

Progress should be measured by working capability, not by the number of
planned features.

For every protocol, track:

-   Configuration supported.
-   Connectivity verified.
-   Transport verified.
-   Protocol verified.
-   Contract acquired.
-   Contract parsed.
-   Contract conformance checked.
-   Operations invoked.
-   Behavior validated.
-   Compatibility assessed.
-   Results reported.

A protocol can be useful before every category is implemented.
ClearSignal should show the current coverage and limitations
transparently.

------------------------------------------------------------------------

# 12. Final Product Direction

ClearSignal Agent Interoperability will provide a consistent way to
validate whether independent services and agents can communicate
according to their protocols and contracts.

The first capability is:

**Protocol Contract Validation**

The first implementation target is:

**gRPC**

The planned protocol sequence is:

**REST / HTTP → JSON-RPC → gRPC → GraphQL → WebSocket → MCP → A2A**

The approach is intentionally iterative:

**Build → Test → Learn → Extend.**

Establish the shared validation foundation, deliver the gRPC vertical
slice, and then add the next protocol without destabilizing the previous
implementations.
