# Go API tests

[![go](https://github.com/seifeldineadel/go-api-tests/actions/workflows/go.yml/badge.svg)](https://github.com/seifeldineadel/go-api-tests/actions/workflows/go.yml)

Black-box REST API tests in Go, using only the standard library (`net/http`, `testing`, `encoding/json`). There are no third-party dependencies to download, audit or keep up to date.

The system under test, **QuickCart**, is a small shop API in [`app/`](app/). `TestMain` starts it on a free port, waits for `/health` and stops it afterwards. Set `BASE_URL` to test a deployed environment instead.

- [How it fits together](#how-it-fits-together)
- [Run it](#run-it)
- [What's covered](#whats-covered)
- [Design decisions](#design-decisions)
- [The app under test](#the-app-under-test)
- [Settings](#settings)
- [Add a test](#add-a-test)
- [Troubleshooting](#troubleshooting)
- [Limits](#limits)

## How it fits together

```mermaid
flowchart LR
  M[TestMain] -- starts on a free port, waits for /health --> Q[QuickCart]
  T[apitest: auth, products, orders] --> C[client: typed calls and raw requests]
  C --> Q
  T --> J[JUnit report in CI]
```

## Run it

```bash
go test -race ./...                    # or: make test
go test -v -run Concurrency ./apitest  # just the overselling test
BASE_URL=https://staging.example.com go test ./...
```

Requires Go 1.25 or later and Node.js (for the demo app).

## What's covered

| Area | Tests |
|---|---|
| Auth | valid login, case-insensitive email, fresh token per login, 7 table-driven bad inputs (wrong password, unknown user, missing fields, wrong types, malformed JSON, empty body) |
| Catalogue | list invariants (total, unique ids, positive prices, `inStock` ⇔ `stock > 0`), case-insensitive search, no-match search, get by id, 404 |
| Orders | server-side total calculation, read back own order, **IDOR check** (another user gets 404, not 403), no session, forged token, empty cart, unknown product, out of stock, **quantity boundaries** (0, −1, 10, 11, 1.5) |
| Concurrency | **no overselling:** 3× more simultaneous orders than stock. Exactly `stock` succeed, the rest get 409, and stock ends at 0 |

## Design decisions

- **Typed client plus a raw escape hatch.** [`client.Client`](client/client.go) keeps happy paths readable. `Do` sends exactly the bytes a negative test needs (malformed JSON, wrong types), which a typed client would refuse to build.
- **Strict decoding.** Responses decode with `DisallowUnknownFields`, so an unannounced new or renamed field fails a test instead of slipping through.
- **Table-driven and parallel.** Every case is a row; `t.Parallel()` runs them concurrently. `-race` runs in CI to keep the test code itself race-free.
- **Tests own their data.** The concurrency test is the only one that buys the monitor (`p3`) and runs before the parallel tests, so its assertion is exact rather than "roughly right".
- **Errors as values.** `wantAPIError` uses `errors.As` on the API's error envelope and checks both the status and the machine-readable `code`.

## CI ([`.github/workflows/go.yml`](.github/workflows/go.yml))

`gofmt` and `go vet` checks, then tests with the race detector through `gotestsum`. A JUnit report is uploaded so CI dashboards can show each test.

## The app under test

QuickCart is a small shop with an in-memory store and no dependencies. It is included in the repo, so nothing external is needed.

| Method | Path | What it does |
|---|---|---|
| GET | `/health` | Says the app is ready |
| POST | `/api/login` | Returns a session token |
| GET | `/api/products` | Lists or searches products |
| GET | `/api/products/:id` | One product |
| POST | `/api/orders` | Places an order (needs a session) |
| GET | `/api/orders/:id` | One of your own orders |
| POST | `/api/test/reset` | Resets the data. Only on when `ALLOW_RESET=1` |

The demo accounts and passwords in the code belong to this app only.

## Settings

| Variable | Default | Use |
|---|---|---|
| `BASE_URL` | the local app | Test a deployed API. The local app is not started |
| `QC_PASSWORD` | the demo password | Password of the test accounts there |

## Layout

```text
client/client.go           typed API client
apitest/main_test.go       starts and stops the app
apitest/auth_test.go       login
apitest/products_test.go   catalogue
apitest/orders_test.go     orders, permissions, concurrency
```

## Add a test

1. For another invalid input, add a row to the table in the matching file.
2. For a new endpoint, add a typed method to `client.go` first.
3. Use `Do` when the request has to be wrong on purpose.
4. Call `t.Parallel()` unless the test changes stock that another test reads.

## Troubleshooting

| Problem | Fix |
|---|---|
| The app does not start | Check that `node` is installed and on your `PATH` |
| "unknown field" in a response | The API returned a field the client does not know. Add it to the struct if the change is intended |
| The overselling test fails on a deployed site | It expects fresh stock. Reset the data first |

## Limits

- The concurrency test shows that this app does not oversell in one process. A real shop also needs it tested against its database.
- There is no load testing here. See the k6 repo for that.

---

Built by Seif Adel, QA automation and AI engineer in Dubai.

Other projects: [test failure triage](https://github.com/seifeldineadel/failure-triage) · [release gate for AI agents](https://github.com/seifeldineadel/agent-release-gate) · [cash-on-delivery reconciliation](https://github.com/seifeldineadel/cod-reconciler) · [agent with human approval](https://github.com/seifeldineadel/fde-agent-example) · [Wakeel](https://github.com/seifeldineadel/wakeel-showcase) · [Mirsal](https://github.com/seifeldineadel/mirsal-showcase) · [Playwright framework](https://github.com/seifeldineadel/playwright-ts-qa-framework) · [k6 performance tests](https://github.com/seifeldineadel/k6-performance-tests) · [Pact contract tests](https://github.com/seifeldineadel/pact-contract-tests)
