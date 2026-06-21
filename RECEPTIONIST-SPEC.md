# Receptionist Spec

## Purpose

This document defines the intended `Receptionist / Front Desk` layer for `agent-hub`.

It is not a generic chat UI. It is the human-facing control surface for a swarm system:

- the user speaks in natural language
- the receptionist understands intent
- the receptionist delegates to the `Coordinator`
- the coordinator may invoke `grill-me` when the request is ambiguous
- once aligned, the swarm keeps working asynchronously in the background

The receptionist exists to remove the current requirement that the user must manually construct exact CLI invocations and choose workflow flags by hand.

## Product Position

The receptionist is:

- a `persistent swarm shell`
- a `natural-language-only user surface`
- a `front desk for long-running work orders`

The receptionist is not:

- a one-shot CLI wrapper
- a DAG editor for the user
- a dashboard-first product
- a buddy-style skill router

## Core Principle

The user should only need to say what they want.

The system should decide:

- whether clarification is needed
- what task type this is
- which workflow / DAG should run
- which roles should be activated
- which workers should be launched
- what should continue in the background
- when the user must be interrupted

## Entry Form

### Phase 1 Entry Form

The first implementation target is:

`a persistent command-line swarm shell`

Example shape:

```text
agent-hub receptionist
```

This opens a long-lived shell where:

- the user mainly talks in natural language
- the coordinator remains active as the front desk
- task state survives beyond a single prompt

## Interaction Model

### User-facing interaction

Primary interaction mode:

- `natural language only`

The user should be able to say things like:

- 鈥滃府鎴戞妸杩欎釜浠撳簱鏀规垚鐪熸鐨?session-aware sandbox worker 鏋舵瀯鈥?- 鈥滅户缁槰澶╅偅涓?deep research鈥?- 鈥滃紑涓€涓柊浠诲姟锛屽府鎴戝仛杩欎釜鏂瑰悜鐨勬姤鍛娾€?- 鈥滃埆鍔ㄩ偅涓簡锛屽厛鎶婂綋鍓嶈繖涓慨瀹屸€?
### Internal control surface

Command-like controls may still exist, but they are not the main user contract.

They are implementation support for the receptionist, not the user's required way of working.

That means:

- the system may internally expose task-control commands
- the receptionist may use them
- but the user should never be forced to rely on them for normal operation

## Role Ownership

### Coordinator owns the front desk

There is no `buddy` in the intended flow.

Desired chain:

`User natural language -> Coordinator -> optional grill-me -> work order -> DAG / swarm execution`

Implications:

- the coordinator is both `receptionist` and `commander`
- `grill-me` is a clarification mode, not a permanent actor
- there is no separate skill router between user and coordinator

## Clarification Policy

### Default rule

The receptionist should not over-question by default, but it should not guess when ambiguity is material.

The aligned policy is:

- use `minimal sufficient clarification` for ordinary tasks
- use `deeper requirement freezing` for high-risk, high-cost, or long-running tasks

### When to invoke grill-me

The coordinator should invoke a clarification loop when:

- the user's request is underspecified
- multiple workflow types are plausible
- the success criteria are unclear
- the risk boundary is unclear
- the user's phrasing contains ambiguous references

### Ambiguous reference rule

If the user says something like:

- 鈥滅户缁悶杩欎釜鈥?- 鈥滄寜鍒氭墠閭ｄ釜鎬濊矾鎺ㄨ繘鈥?- 鈥滃厛鎶婃渶鍏抽敭鐨勫仛浜嗏€?- 鈥滈偅涓埆鍔ㄤ簡锛屽幓鍋氬彟涓€涓€?
the receptionist must not guess.

If multiple interpretations are plausible:

- it must ask a clarification question
- it must not silently bind the message to a guessed task

## Work Order Model

Every substantial user request should become a `work order`.

Natural language does not directly launch raw workers. It first creates an explicit tracked object.

## Work Order Responsibilities

A work order should own:

- a stable task ID
- current state
- task type
- current priority
- current foreground/background status
- workflow / DAG binding
- session tree references
- checkpoint lineage
- durable timeline / notification events
- notification cursor for external consumers
- optional notification outbox for daemon-managed external consumers
- opt-in OS startup wrapper for unattended daemon execution
- daemon status heartbeat for observability
- pending approvals
- artifacts / outputs

This object is the bridge between:

- receptionist
- coordinator
- session system
- worker swarm

## Scope Model

### Default scope

A new work order belongs to the `current workspace`.

If the swarm shell is started inside a repository or directory, that directory is the default execution scope.

Implications:

- task ownership is naturally tied to the current project
- the receptionist does not ask the user for scope on every request
- project-local work feels direct and low-friction

## Context Intake Policy

The receptionist should not blindly scan the entire codebase on every request.

Aligned rule:

- first align the request
- then determine the task type
- then read only the documents and code relevant to that task type

### Reading order principle

Do not hardcode:

- always read docs first
- always read code first

Instead:

`first determine the task type, then read the minimum required orchestration context, then read node-specific execution context`

### Practical reading flow

1. Clarify request
2. Determine task class
3. Read workflow / policy / project docs relevant to that task class
4. Read only the code or artifacts required for the specific nodes that will run

This supports token efficiency and preserves the intended decoupled swarm model.

## Autonomy Policy

### Default autonomy

The receptionist should be `high-autonomy`.

Once the request is sufficiently aligned, it should:

- create a work order
- choose or synthesize a workflow
- launch background execution
- continue progressing without requiring frequent user acknowledgements

### User expectation

The intended experience is:

- the user gives one command in natural language
- the swarm keeps working even while the user is busy
- the system only interrupts when necessary

## Execution Continuity

The receptionist is expected to support:

- long-running asynchronous execution
- unattended progress
- continued background retries / replans / worker scheduling

Default behavior:

- continue work up to the point just before delivery or irreversible side effects

## Interrupt Policy

The receptionist should only hard-stop and ask the user when one of these occurs:

1. `irreversible write`
2. `external side effect`
3. `budget overrun risk`
4. `major requirement ambiguity`

### Meaning of each category

Irreversible write:

- writing into protected host locations
- landing to a final host workspace target
- merging into a protected branch
- other hard-to-undo persistence steps

External side effect:

- push
- publish
- notify external systems
- perform high-cost external calls

Budget overrun risk:

- token budget
- time budget
- sandbox budget

Major requirement ambiguity:

- enough uncertainty that continuing would likely send the swarm down the wrong path

## Multi-task Policy

### Concurrency

The receptionist should support `multiple work orders in parallel` within one workspace.

This is required for the intended swarm behavior.

Examples:

- one coding task
- one deep research task
- one report-generation task

all progressing concurrently in the background

### Foreground priority rule

Although multiple work orders may run in parallel:

- the `currently discussed task` is the `foreground task`
- the foreground task has highest priority
- all other tasks continue in the background

This gives the user a stable front-desk experience without sacrificing concurrency.

## Progress Presentation

When the user returns, the receptionist should support:

`task hall summary + expandable natural-language drill-down`

### First response after the user returns

The receptionist should be able to summarize:

- what tasks are running
- what tasks completed
- which tasks failed and are retrying
- which tasks are blocked
- which approvals are waiting
- what work-order events happened since a previous notification cursor

### Follow-up interaction

After the summary, the user should be able to ask natural-language follow-up questions such as:

- 鈥滃睍寮€绗?7 涓换鍔♀€?- 鈥滀负浠€涔堝畠鍋滀簡鈥?- 鈥滅粰鎴戠湅澶辫触鍒嗘敮鈥?- 鈥滃厛缁х画涓讳换鍔♀€?
## Initial Shell Screen

The swarm shell should open in a `reception desk view`.

Not blank, not dashboard-heavy.

Expected first-screen behavior:

- lightweight current summary
- concise pending alerts if any
- immediate readiness for natural-language input

Example:

```text
Agent Hub Receptionist
Workspace: E:\claude skill\agent-hub
Running: 3 work orders
Waiting for approval: 1
Blocked: 0

What do you want the swarm to work on?
>
```

## Task-type Routing Expectations

The receptionist must be able to recognize at least these broad task classes:

- software development
- bug fixing
- deep research
- report generation
- PPT generation
- documentation / knowledge distillation

It should then route each work order into:

- an existing DAG template
- or a dynamically synthesized DAG plan

## Relationship to Existing Architecture

The receptionist does not replace the lower layers. It activates them.

### Layer mapping

Receptionist:

- understands user intent
- creates work orders
- manages clarification and interrupt boundaries

Coordinator:

- decomposes work
- chooses roles
- chooses execution strategy

Session system:

- tracks context lineage
- supports fork / rollback / clone / recovery

Sandbox workers:

- execute node-level work in isolated environments

Cloud SessionStore:

- eventually makes all of the above durable and portable

## Out of Scope for First Implementation

The first receptionist implementation does not need:

- a web UI
- a complex dashboard
- full cloud SessionStore
- distributed cluster discovery
- polished visual analytics

The first version only needs to prove:

- persistent swarm shell
- natural-language front desk
- work order tracking
- async background progress
- controlled user interruption

## Acceptance Criteria

The receptionist layer should be considered real only when all of the following are true:

1. The user can enter a persistent swarm shell
2. The user can interact using natural language only
3. A natural-language request creates a tracked work order
4. The system can clarify with grill-me when needed
5. The system can keep working while the user is away
6. The system supports multiple parallel work orders in one workspace
7. The current conversation task is always treated as foreground priority
8. The system only interrupts on approved hard-stop conditions
9. When the user returns, the system can summarize task-hall state and answer follow-up questions naturally
10. Work orders keep a durable timeline so completed, blocked, failed, and resumed work can be audited after the user returns
11. Work-order timeline events can be consumed through a stable cursor so external notification surfaces do not need to scrape task detail output
12. A daemon-managed outbox can export notification events without taking ownership of task execution or coordinator decisions
13. An opt-in OS startup wrapper can keep the daemon alive without bypassing approval gates or changing coordinator/worker boundaries
14. A daemon status heartbeat can expose queue health without becoming a scheduler or execution control surface

## Bottom Line

The receptionist is not a minor UX enhancement.

It is the missing top architectural layer required to turn the current repository from:

`a CLI orchestration prototype`

into:

`a swarm system with a real front desk`
