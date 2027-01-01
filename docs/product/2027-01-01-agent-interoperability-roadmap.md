# Agent Interoperability roadmap: the gaps (2027-01-01)

What is **not** covered, and what we intend to do about it. What is covered is the table **Coverage of Agent Interoperability** in [What We Check](../../apps/desktop/wails/help/what-we-check.md); when a gap closes, change both. Agreed by the owner on 2027-01-01; it replaces the phases of the [concept document](2027-01-01-agent-interoperability-concept-and-roadmap.md).

## Next, in this order

| Gap | Item |
|---|---|
| No real A2A agent and no protected server has been tried | IOP-100, IOP-116 |
| A caller is not checked against a provider | IOP-107, proposal first |

## Later

| Gap | Domain | Item |
|---|---|---|
| Capability negotiation and fallback | Capability | IOP-131 |
| The signature of an agent card is not verified | Discovery and identity | IOP-132 |
| Trace context is not sent or looked for | Observability | IOP-133 |
| Authorization: scopes, another caller's data | Authentication and authorization | IOP-134, proposal first |
| Signing in with OAuth | Authentication | see the coverage table |
| Streaming and push notifications | Invocation, lifecycle | see the coverage table |
| Meaning of data beyond shape | Data and meaning | expected results in calls; look again after real agents |

## Not planned here

| Gap | Why |
|---|---|
| Load, provoking rate limits, backpressure, failover | Load testing is outside scope, and provoking a limit on somebody's agent is load |
| Workflows of several agents | Needs stand-in agents and a harness of its own; decide with IOP-108 |
| Trust, policy and governance | Mostly decisions of people: [enterprise note](../enterprise/2027-01-01-agent-trust-and-policy-checks.md) |
| A rule language for business meaning | A large design, and meaning cannot be inferred |
