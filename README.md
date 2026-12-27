# bridge-contracts

Single source of truth for the data contracts between WoolRadar
(intelligence layer) and Switchyard (runtime layer). Neither side
hand-writes these types anymore; both consume generated types and
validate at the boundary.

## Contracts

| Schema | Producer | Consumer |
|---|---|---|
| `schema/offers.schema.json` | WoolRadar feed | Switchyard offers/plan+apply |
| `schema/probe-evidence.schema.json` | Switchyard offers/probe, WoolRadar probe-offers | WoolRadar merge (7-day key_pinned preservation) |
| `schema/lifecycle-event.schema.json` | Switchyard serving/probe failures | WoolRadar writeback |

The routing hint (`switchyard.suggested_aliases` etc.) is part of
the offers schema, not a separate contract.

## Rules

- Schema change = PR here first, with fixture updates; then bump
  the dependency on each side. Drift fails CI here, not production.
- `schema_version` major mismatch must be rejected loudly by
  consumers, never silently parsed into zero values.
- Contracts never contain user API keys or bound key names.
- Generated types: `contracts.go` (Go module
  `github.com/wxm0394/bridge-contracts`), `gen/ts/types.ts`.

## Verify

    python3 scripts/validate.py   # fixtures vs schemas
    go test ./...                 # Go types vs fixtures
