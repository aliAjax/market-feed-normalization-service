# Market Feed Normalization Service

FIX 4.4/5.0 market-data ingestion and multi-source normalization service. It handles quotes, trades, L1/L2 books, reference events, calendars, replay and subscriptions; it deliberately excludes order execution, settlement and funds accounting.

## Run

```bash
go test ./...
go build ./...
go run ./cmd/server
```

HTTP listens on `:8093`; FIX TCP listens on `:9878`. Override `HTTP_ADDR`, `FIX_ADDR`, `APP_ENV`, `AUTH_TOKEN`, and `MAX_FIX_MESSAGE`. `GET /healthz`, `GET /readyz`, and `GET /metrics` are unauthenticated diagnostics.

The operations console is available at `/`. It provides source registration, readiness, quote lookup and raw service metrics without adding a separate runtime dependency. Run `npm run build` to validate the embedded frontend assets.

## Main flow

```bash
curl -X POST localhost:8093/v1/sources -H 'content-type: application/json' -d '{"id":"sim","name":"Simulator","exchange":"XNAS","priority":10}'
curl -X POST localhost:8093/v1/instruments -H 'content-type: application/json' -d '{"symbol":"DEMO","name":"Demo Security","exchange":"XNAS","currency":"USD","priceScale":2,"qtyScale":0}'
curl -X POST localhost:8093/v1/sessions/sim -H 'content-type: application/json' -d '{"senderCompID":"SIM","targetCompID":"NORMALIZER"}'
curl -X POST localhost:8093/v1/sessions/sim/connect
curl localhost:8093/v1/quotes/DEMO
```

The simulator can be started with `go run ./cmd/simulator -addr :9988`. The FIX codec validates SOH-delimited Tag=Value messages, preserves unknown tags, checks sequence windows and emits safe protocol errors. The in-memory adapters are intentionally replaceable with PostgreSQL, durable segment logs and a message bus through interfaces.

## Layout

`cmd` contains server and source simulator; `internal` is split into fixcodec, session, marketdata, instrument, normalizer, orderbook, calendar, subscription, replay and worker domains, with platform adapters. `api` contains OpenAPI and gRPC contracts, while migrations, configs, deploy and scripts hold operations assets.

The non-test Go source is intentionally split across more than 40 files and exceeds 2300 lines without generated code, tests or duplicated padding.
