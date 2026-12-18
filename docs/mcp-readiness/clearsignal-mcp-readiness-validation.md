# ClearSignal --- MCP Readiness Validation

## Purpose

Agent Readiness Validation assesses whether an API described by an
OpenAPI specification is sufficiently well-defined, predictable,
reliable, and safe to expose to AI agents through an MCP (Model Context
Protocol) adapter.

The assessment is deterministic: it does not require an LLM to inspect
the specification, generate tests, evaluate runtime behavior, or produce
the readiness verdict.

The capability can use two inputs:

1.  **OpenAPI specification** --- for static analysis of operations,
    parameters, request bodies, responses, authentication, semantics,
    and potential risks.
2.  **Running test server** --- for controlled runtime validation of
    actual endpoint behavior against the documented contract.

OpenAPI readiness and MCP protocol conformance are related but distinct.
A good OpenAPI definition does not, by itself, prove that an MCP adapter
is correctly implemented.

------------------------------------------------------------------------

## 1. Static OpenAPI Analysis

Analyze the OpenAPI document without making API calls.

### 1.1 Operation discoverability

-   Verify every operation has a meaningful `operationId`.
-   Verify `operationId` values are unique.
-   Verify every operation has a meaningful `summary`.
-   Verify every operation has a useful `description`.
-   Check whether HTTP methods and paths clearly describe the operation.
-   Flag ambiguous operation names such as `process`, `execute`, or
    `manage`.
-   Identify duplicate or nearly identical operations.
-   Identify operations that appear to expose multiple unrelated
    responsibilities.

### 1.2 Input parameter quality

For every operation:

-   Verify every parameter has a name.
-   Verify every parameter has a defined type.
-   Verify every parameter has a description.
-   Verify required versus optional status is explicit.
-   Check for useful constraints where appropriate:
    -   `minimum` / `maximum`
    -   `minLength` / `maxLength`
    -   `pattern`
    -   `enum`
    -   `format`
-   Verify path parameters are required.
-   Check whether query parameters have sensible defaults where
    appropriate.
-   Verify array parameters define their item schemas.
-   Verify object parameters define their properties.
-   Verify request bodies define their content types.
-   Verify required request-body properties are explicitly identified.
-   Distinguish nullable fields from optional fields.

### 1.3 Response quality

-   Verify every operation documents its possible response codes.
-   Verify success responses have defined schemas.
-   Verify error responses have defined schemas.
-   Check whether response properties have descriptions.
-   Verify date/time fields specify formats.
-   Check whether numeric fields have appropriate constraints.
-   Verify collections define item schemas.
-   Verify pagination metadata is documented where relevant.
-   Verify empty responses (for example, `204`) are represented
    correctly.
-   Check response-schema consistency across similar operations.

### 1.4 Authentication and authorization

-   Verify security schemes are defined where required.
-   Check that authentication requirements are explicit.
-   Check consistency between global security and operation-level
    security.
-   Make public endpoints explicitly identifiable.
-   Check whether operations requiring different permission levels are
    distinguishable.
-   Flag sensitive operations that appear to lack appropriate security
    requirements.

### 1.5 HTTP semantics

-   Check that `GET` operations do not unexpectedly modify server state.
-   Check consistent use of `POST`, `PUT`, `PATCH`, and `DELETE`.
-   Verify idempotency expectations are documented where relevant.
-   Check whether HTTP status codes are appropriate.
-   Distinguish read-only operations from state-changing operations.
-   Check whether destructive operations are clearly described.
-   Verify long-running operations document their asynchronous behavior.

### 1.6 Agent safety indicators

Identify potential risk indicators relevant to MCP exposure:

-   Destructive operations.
-   Operations that modify financial, personal, or business data.
-   Bulk-update and bulk-delete operations.
-   Operations with broad filtering or unrestricted queries.
-   Operations that accept arbitrary URLs.
-   File upload and download operations.
-   Operations with potentially unbounded result sets.
-   Operations with undocumented side effects.
-   Operations that lack clear boundaries on what they can modify.

These findings are risk indicators, not proof that an operation is
unsafe. The complete authorization model and business context may not be
inferable from OpenAPI alone.

------------------------------------------------------------------------

## 2. Runtime Validation Against the Test Server

Use controlled requests against an available test environment. Runtime
checks should use isolated test data, respect rate limits, and include
cleanup procedures.

### 2.1 Endpoint availability

-   Verify every documented endpoint is reachable.
-   Verify HTTP method and path combinations.
-   Detect endpoints documented in OpenAPI but missing from the server.
-   Detect undocumented endpoints exposed by the server, where
    discoverable.
-   Detect unexpected redirects.
-   Verify content types.

### 2.2 Request validation

Generate requests from the OpenAPI schema.

-   Send valid requests and verify successful responses.
-   Omit required parameters and expect validation errors.
-   Send incorrect data types.
-   Send invalid enum values.
-   Send values outside minimum/maximum constraints.
-   Send strings exceeding maximum lengths.
-   Send invalid date formats.
-   Send malformed JSON.
-   Omit required request-body properties.
-   Send unexpected additional properties.
-   Test null values against nullable and non-nullable fields.

**Expected result:** The server should reject invalid inputs
consistently and return meaningful HTTP errors.

### 2.3 Response contract validation

For every successful request:

-   Validate the actual response against the documented response schema.
-   Verify required response properties exist.
-   Verify returned property types.
-   Verify enum values.
-   Verify date/time formats.
-   Verify nullable properties.
-   Verify response content type.
-   Verify actual HTTP status against documented responses.
-   Detect undocumented response properties (informational).
-   Detect undocumented response status codes.

### 2.4 Error behavior

-   Test missing authentication.
-   Test invalid authentication.
-   Test insufficient permissions.
-   Test nonexistent resource IDs.
-   Test invalid state transitions.
-   Test conflicting updates.
-   Test invalid business inputs.
-   Verify errors follow a consistent response structure.
-   Verify errors do not expose stack traces, internal SQL, secrets, or
    sensitive information.

### 2.5 Pagination and data boundaries

-   Verify pagination parameters work.
-   Verify maximum page size is enforced.
-   Verify invalid page numbers are rejected.
-   Verify sorting parameters are validated.
-   Verify filtering parameters work as documented.
-   Check whether responses can become excessively large.
-   Verify pagination metadata is consistent.

### 2.6 Side-effect and idempotency testing

Particularly important before exposing operations as MCP tools:

-   Execute read operations multiple times and compare behavior.
-   Verify `PUT` idempotency.
-   Verify `DELETE` behavior when called repeatedly.
-   Check whether `POST` supports idempotency keys where appropriate.
-   Check whether `PATCH` changes only the intended properties.
-   Verify destructive operations require appropriate authorization.
-   Check whether failed operations leave partial modifications.
-   Verify state transitions are consistent.

Use isolated test data and cleanup procedures. Do not blindly repeat
destructive operations against shared environments.

------------------------------------------------------------------------

## 3. MCP Tool Suitability Analysis

This assessment evaluates whether an API operation can become a useful
MCP tool. It is separate from general API contract validation.

### 3.1 Tool mapping feasibility

-   Determine whether the operation can be represented as one MCP tool.
-   Check whether the operation has a clear purpose.
-   Determine whether input parameters can be mapped to a tool input
    schema.
-   Determine whether the response can be represented as structured
    content.
-   Identify operations requiring multiple dependent API calls.
-   Identify operations requiring information unavailable in their
    inputs.
-   Identify operations depending on hidden session state.

### 3.2 Tool input suitability

-   Are all inputs explicit?
-   Are defaults deterministic?
-   Are inputs sufficiently constrained?
-   Are ambiguous parameters identifiable?
-   Are complex nested objects manageable?
-   Are optional parameters genuinely optional?
-   Can the tool be invoked without undocumented prerequisites?

### 3.3 Tool output suitability

-   Does the operation return structured data?
-   Are output fields understandable without external documentation?
-   Is the result reasonably sized?
-   Are errors distinguishable from successful results?
-   Does the response contain enough information to understand the
    outcome?
-   Can large responses be paginated or summarized deterministically?

### 3.4 Tool safety classification

Classify each operation, where applicable, as:

-   Read-only.
-   Reversible write.
-   Irreversible write.
-   Destructive.
-   Administrative.
-   Sensitive data access.

Also identify:

-   Required permission level.
-   Potential impact.
-   Whether human confirmation should be recommended.
-   Whether the operation should be excluded from automatic agent
    exposure.

ClearSignal should identify risks and provide evidence rather than
assume it knows the application's complete authorization model.

------------------------------------------------------------------------

## 4. MCP-Specific Validation

OpenAPI readiness does not equal MCP protocol conformance. The generated
MCP adapter must be evaluated separately.

For an actual MCP server, validate:

-   Tool names are valid and unique.
-   Tool descriptions are present.
-   Input schemas are valid JSON Schema.
-   Tool discovery works.
-   Tool invocation works.
-   Arguments are validated.
-   Structured outputs are returned correctly.
-   Errors are represented correctly.
-   Tool annotations are accurate.
-   Read-only and destructive behavior are appropriately annotated.
-   Authentication and authorization work through the adapter.
-   Transport and protocol behavior conform to the selected MCP
    specification version.

The official MCP project provides a conformance test framework for
testing actual MCP implementations. This should be considered for the
MCP conformance phase. OpenAPI static and runtime checks remain useful
upstream, but they do not replace MCP protocol tests.

------------------------------------------------------------------------

## 5. Advanced Checks

These checks could differentiate ClearSignal from conventional OpenAPI
validators. Some are heuristic and should not be presented as definitive
findings.

-   **Dependency detection:** Identify operations that require another
    operation to run first.
-   **Resource lifecycle:** Detect create → read → update → delete
    workflows.
-   **State transition analysis:** Identify operations that are only
    valid in certain resource states.
-   **Parameter dependency:** Detect parameters that are meaningful only
    when other parameters are supplied.
-   **Context dependency:** Identify operations that depend on cookies,
    sessions, or previously established state.
-   **Rate limiting:** Check whether rate-limit headers and documented
    limits are consistent.
-   **Timeout behavior:** Identify operations that exceed reasonable
    execution limits.
-   **Concurrency:** Check behavior when multiple updates target the
    same resource.
-   **Schema complexity:** Flag excessively nested or complex tool input
    schemas.
-   **Tool description quality:** Detect descriptions that do not
    adequately explain the operation's purpose, inputs, or side effects.

------------------------------------------------------------------------

## 6. Proposed Readiness Assessment Model

Organize the report around five dimensions:

  -----------------------------------------------------------------------
  Dimension                           Assessment question
  ----------------------------------- -----------------------------------
  Discoverability                     Can an agent understand the
                                      available operation?

  Input quality                       Can an agent construct valid
                                      arguments?

  Output quality                      Can an agent understand the result?

  Execution reliability               Does the actual API behave
                                      according to its contract?

  Safety                              Are permissions, side effects, and
                                      operational risks identifiable?
  -----------------------------------------------------------------------

### 6.1 Findings and scoring

A report may include an overall score and dimension scores, but scoring
should be introduced only after the rules, weights, and aggregation
behavior are defined and tested.

An illustrative report could look like this:

  Dimension                 Illustrative score
  ----------------------- --------------------
  Discoverability                       95/100
  Input quality                         92/100
  Output quality                        90/100
  Execution reliability                 85/100
  Safety                                73/100
  **Overall**                       **87/100**

These values are examples only, not a proposed final scoring formula.

Report findings by outcome:

-   **Pass** --- check passed.
-   **Warning** --- potential weakness or risk requiring attention.
-   **Fail** --- a defined requirement was not met.
-   **Manual review** --- context or human judgment is required.

Avoid allowing a high aggregate score to conceal a critical safety
failure. Critical findings should remain visible and may need to block a
positive readiness verdict regardless of the overall score.

------------------------------------------------------------------------

## 7. Proposed ClearSignal Architecture

Build Agent Readiness Validation as a separate capability rather than
mixing it into existing API contract validation.

``` text
                 OpenAPI Specification
                           |
                           v
                  Static Analysis Engine
             /             |              \
        Schema       Discoverability      Safety
        checks          checks            checks
                           |
                           v
                  Runtime Validation Engine
                           |
                    Running Test Server
                           |
             Generated requests and tests
                           |
                           v
                  MCP Suitability Analyzer
                           |
             Tool mapping, input/output,
                risk and safety analysis
                           |
                           v
                  Agent Readiness Report
                           |
          Findings, evidence, severity,
          affected operation, remediation
                  and readiness score
```

### 7.1 Engine responsibilities

**Static Analysis Engine** - Parse and normalize the OpenAPI document. -
Inspect operations, parameters, request bodies, responses, security, and
semantics. - Run deterministic rules. - Produce operation-level
findings.

**Runtime Validation Engine** - Generate positive and negative test
cases from the specification. - Execute controlled requests against the
test server. - Validate actual responses against the contract. - Capture
reproducible request/response evidence. - Apply safe test-data and
cleanup policies.

**MCP Suitability Analyzer** - Evaluate operation-to-tool mapping
feasibility. - Assess input and output suitability. - Identify safety
indicators and operational risks. - Produce operation-level suitability
classifications.

**Agent Readiness Report** - Aggregate findings by operation and
dimension. - Show severity, evidence, and remediation guidance. -
Distinguish automated findings from heuristic findings and manual-review
items. - Present readiness scores only when scoring rules are
established.

------------------------------------------------------------------------

## 8. Suggested Implementation Phases

### Phase 1 --- Static analysis

-   OpenAPI-only checks.
-   No test server required.
-   Operation discoverability.
-   Input and output schema quality.
-   Security declarations.
-   HTTP semantics.
-   Initial agent-safety indicators.

**Outcome:** A static Agent Readiness report.

### Phase 2 --- Runtime analysis

-   Connect to a test server.
-   Generate positive and negative test cases.
-   Validate endpoint availability.
-   Validate request handling.
-   Validate response contracts.
-   Test error behavior, pagination, and selected side effects.

**Outcome:** Evidence of actual API behavior and contract conformance.

### Phase 3 --- MCP suitability

-   Analyze operation-to-tool mapping.
-   Evaluate tool input and output quality.
-   Classify operations by risk.
-   Identify hidden dependencies and stateful behavior.
-   Produce operation-level MCP suitability findings.

**Outcome:** A report identifying which API operations are suitable
candidates for MCP exposure and which need remediation or review.

### Phase 4 --- MCP conformance

-   Test an actual generated MCP adapter.
-   Validate tool discovery and invocation.
-   Validate schemas, annotations, structured outputs, errors,
    authentication, transport, and protocol behavior.
-   Use the official MCP conformance resources where applicable.

**Outcome:** Evidence that the MCP adapter conforms to the selected MCP
specification version.

------------------------------------------------------------------------

## 9. Finding Format and Explainability

Every finding should have a deterministic and stable structure.

Recommended fields:

  -----------------------------------------------------------------------
  Field                               Description
  ----------------------------------- -----------------------------------
  Rule ID                             Stable identifier for the
                                      validation rule

  Title                               Short description of the finding

  Category                            Discoverability, input, output,
                                      reliability, safety, or MCP
                                      conformance

  Severity                            Critical, high, medium, low, or
                                      informational

  Outcome                             Pass, warning, fail, or manual
                                      review

  Operation                           Affected operation, preferably
                                      identified by `operationId` and
                                      method/path

  Evidence                            Concrete specification fragment or
                                      runtime request/response evidence

  Explanation                         Why the condition matters

  Remediation                         Actionable recommendation

  Detection mode                      Static, runtime, heuristic, or
                                      manual review

  Reproducibility                     Inputs or conditions needed to
                                      reproduce the finding
  -----------------------------------------------------------------------

This structure makes results explainable, reproducible, suitable for
CI/CD, and easier to compare across specification versions.

------------------------------------------------------------------------

## 10. Product Positioning

**Traditional API testing asks:**

> Does this API work according to its contract?

**Agent Readiness Validation asks:**

> Is this API sufficiently well-defined, predictable, and safe to expose
> as tools to AI agents?

ClearSignal should be able to answer the second question without an LLM.

An LLM may eventually help explain findings in natural language, but it
should not determine the readiness verdict. The verdict should be based
on deterministic rules, observable runtime evidence, and clearly
identified manual-review requirements.

### Important distinction

-   **API contract conformance:** Does the implementation match the
    OpenAPI contract?
-   **Agent readiness:** Is the API operation sufficiently
    understandable, constrained, predictable, and safe for
    agent-mediated use?
-   **MCP conformance:** Does the actual MCP server or adapter implement
    the MCP protocol correctly?

These are complementary assessments, not interchangeable labels.
