# Go Ledger

A payment simulator for synthetic VND transactions. The initial commit contains a wallet model and a baseline test. The transfer feature is your first assignment. No real accounts, payment integrations or production data belong here.

Run `make check` with a supported Go toolchain, Make and a C compiler. Open [W01](tickets/W01.md) and create branch `feat/w01-transfer`. Start with a failing transfer test. Keep the domain logic under internal/wallet and add cmd/ledger for the CLI.

Target invocation after W01 is `go run ./cmd/ledger 100 20 30`. Print `70 50` on success. For invalid input, report an error on stderr and return a nonzero exit code. Use fresh in-memory wallets for each invocation.

[Delivery backlog](BACKLOG.md) · [Decision template](docs/adr/template.md) · [Incident template](docs/postmortems/template.md)

Keep the ledger in one process through W12. Extract notifications in W13. All money movement stays inside a single local transaction. Treat notification delivery as recoverable. Document what remains unproven at every milestone.
