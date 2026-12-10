# Driving a system design interview

A common piece of senior-level feedback is "needed more independent,
architecture-level driving, without as much guidance from the interviewer."
Often the design judgment is fine once the conversation gets going; the gap is
that the interviewer was choosing where the conversation went next. At senior level, **you set the
agenda, you raise the hard problems before they do, and the interviewer mostly
reacts.**

The fix is a routine you run every time, so you never have to think about what
comes next.

---

## The agenda (say it out loud in the first minute)

> "Here's how I'd like to use the time: a few minutes on requirements and
> scale, then a rough capacity estimate, then the high-level design end to end.
> After that I'll pick the two riskiest parts to go deep on, and finish with
> failure modes, operations, and what I'd do differently at 10x. Stop me if
> you'd rather focus somewhere else."

Saying this does three things: it shows you've done this before, it gives the
interviewer a map, and it gives *you* a checklist to steer by.

| Minutes (of 45–60) | Step | You're done when |
|---|---|---|
| 0–5 | **Requirements** | 3–5 functional requirements, 3–5 non-functional ones (latency, availability, durability, consistency, security), and what's explicitly **out of scope** |
| 5–10 | **Numbers** | requests/sec (peak), data size per day and retained, bandwidth; one sentence on what the numbers imply ("so the write path is the hard part") |
| 10–15 | **API and data model** | the main calls or events, and the core entities with their keys |
| 15–25 | **High-level design** | every box from client to storage, the main request path traced through it, out loud |
| 25–45 | **Deep dives (you choose)** | two areas, picked by risk: "The hardest parts here are X and Y. I'll start with X." |
| 45–55 | **Failure, operations, scale** | what breaks and how it degrades; how you'd know (metrics, alerts, traces); what changes at 10x |
| last 5 | **Wrap-up** | 3-sentence summary, the main trade-offs, what you'd do next with more time |

Glance at the clock at each step. If you're behind, **say it and adjust**: "I'm
going to move faster through the API so we have time for the ingestion path."
Managing time out loud is itself a senior signal.

---

## Checkpoints, not permission

Ending a section with a question is good; asking permission to start one is not.

- Instead of: "Should I talk about the database?" → "Next I'll pick the
  storage. Let me know if you'd rather I go deeper on something else first."
- Instead of: "Is this okay?" → "That's the end-to-end path. The riskiest part
  is the fan-out to consumers, so that's where I'll go next."
- When stuck: don't go silent. Name the options: "Two ways to handle this:
  A, which costs X, or B, which costs Y. Given the latency requirement I'd pick
  A."

---

## Raise problems before the interviewer does

Before leaving the high-level design, run this list **yourself, out loud**. Each
item the interviewer has to bring up instead counts against "independent
driving."

- [ ] **Bottleneck**: which component hits its limit first as load grows?
- [ ] **Hot spots**: one huge tenant, one hot key, one viral item?
- [ ] **Failure of each box**: what happens if it's slow? Down? Comes back with
      stale state?
- [ ] **Retries and duplicates**: where can work be done twice? Idempotency keys?
- [ ] **Ordering**: does anything depend on order, and where is it guaranteed?
- [ ] **Consistency**: which reads must be fresh, and which can be stale?
- [ ] **Backpressure**: when a downstream is slow, what fills up, and what gives?
- [ ] **Multi-tenancy and security**: isolation, encryption, auth, data residency,
      deletion
- [ ] **Observability**: the 3–4 metrics and one trace you'd want on day one
- [ ] **Cost**: the most expensive component, and how to reduce it
- [ ] **10x**: what you'd change if traffic grew tenfold

---

## Defaults: decisions you can make in one sentence

Having a default for each common decision means you decide quickly, with a
reason, instead of asking the interviewer which they'd prefer.

| Decision | Default, and the one-line reason | Switch when |
|---|---|---|
| Sync vs async | Async (queue/stream) for anything slow or that can fail independently | the caller needs the result now |
| Queue vs log | Queue (SQS) for jobs; log (Kinesis/Kafka) when several consumers or replay matter | |
| SQL vs NoSQL | Postgres: relations, transactions, flexible queries | known access patterns at huge scale → DynamoDB with designed keys |
| Cache | Redis, cache-aside, TTL, jittered | data must be strongly fresh |
| IDs | server-generated UUIDs/ULIDs; client idempotency keys for writes | |
| Delivery | at-least-once + idempotent consumers | |
| Real-time to clients | WebSockets | one-way updates → SSE; rare updates → polling |
| Long work over HTTP | 202 + job ID + poll (or webhook) | it reliably finishes within the request timeout |
| Partition key | the entity whose events must stay ordered (call_id, user_id) | it creates hot partitions → add a suffix or split big tenants |
| Compute | containers on ECS/Kubernetes, horizontally scaled, stateless where possible | stateful (media sessions, websockets) → sticky routing, drain on deploy |

---

## Bring your experience in, briefly

One sentence of "I've done this" per design is enough, and it's what separates
you from someone who memorized a template. Before practicing, write down three
or four of your own, one per theme, for example:
- **Hot-path optimization**: a time you cut calls or latency on a busy endpoint.
- **Real-time delivery and fallback**: a time a primary path was unreliable
  and you built a second one.
- **Safe rollout**: a time you measured a change's impact before shipping it.
- **Observability**: a time logs, metrics or traces turned a vague report
  into a root cause.

---

## Prompts (practice set)

Run each in 45 minutes. Time-stamp your notes at each agenda step.

1. **Webhook delivery platform.** Customers register URLs; your system emits
   events (millions/day) and must deliver each at least once, in order per
   customer, with retries, backoff and a dead-letter view. Deep dives you should
   choose: per-customer ordering vs throughput; a slow or failing customer
   endpoint.
2. **Real-time alerts to agents.** Risk scores arrive on a stream; 100,000
   agents' desktops must see an alert for their call within 500 ms.
   Deep dives: connection management at that scale; delivery when the agent
   reconnects.
3. **Multi-tenant rate limiter service.** Shared by all internal services;
   per-tenant and per-endpoint limits; under 5 ms added latency; must keep
   working if its datastore is down. Deep dives: distributed counting; failing
   open vs closed.
4. **Log search for a SaaS product.** 5 TB of logs a day from all tenants,
   searchable within a minute, kept 30 days, tenants only see their own.
   Deep dives: indexing and storage tiers; query isolation between tenants.
5. **Real-time call ingestion for fraud detection.** Contact centers stream
   call audio to you (SIPREC: two RTP streams per call, about 16 KB/s per call);
   50,000 concurrent calls at peak; a risk score must reach the agent within
   5 seconds of the caller speaking; recordings kept per customer policy; some
   customers require EU data residency. Deep dives: splitting media from
   events; tenant isolation and deletion. Lead the whole hour.

---

## How to practice "independent"

1. **Solo, timed, out loud** (record audio or type notes as you talk). No one
   asks you anything, so every transition has to come from you.
2. **Mock with a partner in "quiet interviewer" mode**: they only answer
   clarifying questions and give short acknowledgments. If you stall for more
   than about 30 seconds, they note it instead of rescuing you. Swap roles.
3. **Score each run** with the rubric below. The number that matters most:
   **how many times the interviewer had to steer.** Target: zero for structure,
   at most one or two for deep-dive choice.

| Rubric item | 0 | 1 | 2 |
|---|---|---|---|
| Stated the agenda up front | no | partly | yes |
| Requirements incl. non-functional and out-of-scope | missing | partial | complete |
| Numbers, and what they imply | none | numbers only | numbers + implication |
| End-to-end path traced out loud | no | partial | yes |
| Chose deep dives by risk, unprompted | prompted | chose but didn't justify | chose and justified |
| Raised failure modes before being asked | none | some | most of the checklist |
| A trade-off stated with every major choice | rarely | sometimes | consistently |
| Time managed out loud | no | once | throughout |
| Times the interviewer had to steer | 3+ | 1–2 | 0 |
