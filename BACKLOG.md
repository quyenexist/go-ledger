# Delivery backlog

## Go core

- [W01 Go values and ownership](tickets/W01.md) — Build a CLI that transfers whole VND between two in-memory wallets. Use int64 and reject invalid amounts.
- [W02 Errors and boundaries](tickets/W02.md) — Separate CLI parsing from Transfer. Define errors for missing wallets, insufficient funds, self-transfer and overflow.
- [W03 Concurrent transfers](tickets/W03.md) — Protect the entire transfer operation and add a concurrent snapshot test.
- [W04 Cancellation and profiling](tickets/W04.md) — Add cancellation before execution and a benchmark for competing transfers.

## HTTP and MySQL

- [W05 HTTP contracts](tickets/W05.md) — Expose POST /transfers and GET /wallets/{id} through net/http. Document response bodies and limits.
- [W06 MySQL persistence](tickets/W06.md) — Create migrations and a database/sql adapter. Add a disposable local MySQL environment.
- [W07 Isolation and locks](tickets/W07.md) — Update both wallets in one transaction. Lock rows in stable order and bound retries for transient failures.
- [W08 Ledger and idempotency](tickets/W08.md) — Write balanced entries, balances and a scoped idempotency record atomically. Bind keys to request payloads.

## Architecture

- [W09 Domain modeling](tickets/W09.md) — Add invoice creation and payment using the transfer operation. Define ownership of invoice and ledger state.
- [W10 Modular monolith](tickets/W10.md) — Separate billing and ledger packages behind a small application boundary while preserving atomic settlement.
- [W11 Integration testing](tickets/W11.md) — Build repeatable integration fixtures and an HTTP-to-database payment test.
- [W12 Access control](tickets/W12.md) — Inject a test identity provider. Enforce ownership for reads and debits. Document the limits of simulated authentication.

## Microservices

- [W13 Service extraction](tickets/W13.md) — Extract a notification simulator into a second executable with its own storage. Keep settlement local.
- [W14 Service contracts](tickets/W14.md) — Implement one protocol with versioned payloads, request IDs and a deadline.
- [W15 Bounded retries](tickets/W15.md) — Add bounded retry for transient notification failures and deduplication by delivery ID.
- [W16 Data ownership](tickets/W16.md) — Give notification storage independent credentials and add a replayable delivery status projection.

## Messaging

- [W17 Kafka basics](tickets/W17.md) — Publish versioned payment events keyed by wallet and consume them in notification. Disable the old direct path.
- [W18 Duplicate delivery](tickets/W18.md) — Persist event IDs and simulated deliveries in one local transaction. Quarantine malformed events.
- [W19 Transactional outbox](tickets/W19.md) — Write an outbox record inside settlement and add a restartable relay with bounded batches.
- [W20 Reconciliation](tickets/W20.md) — Implement a read-only reconciliation command with a repeatable report and a reviewed repair procedure.

## Operations

- [W21 Deployment](tickets/W21.md) — Package the services with Docker Compose, migrations, health checks and graceful shutdown.
- [W22 Observability](tickets/W22.md) — Add structured logs, latency and error metrics, and OpenTelemetry propagation to the consumer.
- [W23 Load and failure testing](tickets/W23.md) — Run a bounded local k6 test. Capture throughput, p95, error rate, backlog and recovery time.
- [W24 Architecture defense](tickets/W24.md) — Publish a local demo guide, architecture diagram, incident report and decision record with trade-offs.
