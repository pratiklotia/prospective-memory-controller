# Prospective Memory Controller

Go-first hackathon demo of a parent brain supervising child agents with prospective memory.

## Run

```bash
go run ./cmd/demo
```

Open `http://localhost:5173`.

## Test

```bash
go test ./...
```

## Demo script

1. Open `http://localhost:5173`.
2. Point to the three concept panels:
   - the parent brain owns future obligations,
   - child agents execute bounded tasks,
   - the PMC protocol carries ledger entries, telemetry, and interrupts.
3. Click **correct**.
   - The itinerary child agent emits telemetry for `Borivali -> Dadar -> Churchgate`.
   - The parent brain matches `Dadar` against the farsan obligation.
   - The parent emits `soft_reminder`.
   - The child output now includes the farsan reminder.
4. Click **false-positive**.
   - The research child agent mentions Dadar, but with `history` and `trivia` tags.
   - The parent suppresses the reminder and emits `no_interrupt`.
5. Click **invalidation**.
   - The Dadar obligation is cancelled before the child runs.
   - The child still passes through Dadar, but the parent does not fire the reminder.
6. Click **approval**.
   - The message child agent wants to send a message to ba.
   - The parent emits `ask_user`.
   - The final output says the draft is not sent and is waiting for approval.

## Parent brain vs child brain

The parent brain lives in `internal/parentbrain`. It supervises work, owns the prospective memory policy, and decides when to interrupt.

The child brains live in `internal/subagents`. They execute simulated tasks:

- `ItineraryAgent` plans a Mumbai route.
- `ResearchAgent` summarizes Dadar station history.
- `MessageAgent` drafts a family message.

Child agents do not reveal hidden chain-of-thought. They emit structured telemetry:

- visible state,
- entities,
- intent tags,
- risk tags,
- confidence,
- parent review flags.

## Why this is not just reminders

A normal reminder fires at a time. Prospective memory fires when relevant context appears.

Example:

> When I plan to go through Dadar, remind me to buy farsan for mami.

The same word, `Dadar`, should trigger different behavior depending on context:

- route through Dadar: remind the user,
- history of Dadar station: do not interrupt.

## Protocol note

This MVP does not implement MCP, A2A, or ACP. It uses a small local PMC protocol inspired by those systems:

- obligations,
- child-agent telemetry,
- parent interrupts.

That keeps the hackathon demo reliable while making the parent/child agent architecture explicit.
