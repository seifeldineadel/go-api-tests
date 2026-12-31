# Go API tests

Black-box REST API tests in Go, using only the standard library (`net/http`, `testing`, `encoding/json`). There are no third-party dependencies to download, audit or keep up to date.

The system under test, **QuickCart**, is a small shop API in [`app/`](app/). `TestMain` starts it on a free port, waits for `/health` and stops it afterwards. Set `BASE_URL` to test a deployed environment instead.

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

---
Built by Seif Adel, QA Automation Engineer. See also: [Playwright framework](https://github.com/seifeldineadel/playwright-ts-qa-framework), [k6 performance tests](https://github.com/seifeldineadel/k6-performance-tests) and [Pact contract tests](https://github.com/seifeldineadel/pact-contract-tests).
