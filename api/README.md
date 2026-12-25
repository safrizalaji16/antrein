# API Contract

[`openapi.yaml`](openapi.yaml) is the versioned HTTP contract of `/api/v1`. `SETUP-004` owns it. It contains no handler code and no database model.

- The backend test harness checks every request and response of every API test against this file, and a test compares the list of routes in both directions.
- `frontend/src/lib/api/types.ts` mirrors the schemas by hand. Change both together.
- All replies use one envelope: `data`, or `error` with a stable `code`, an Indonesian `message`, optional `fields` and the `requestId`.
- Mutations that may be repeated take an `Idempotency-Key`. The same key and body replays the first answer.
- Tickets have no endpoint that sets a status. Each allowed change is an operation of its own.

## Changing the contract

Adding an optional field or an endpoint is compatible. Removing or renaming a field, a new required input, or another meaning of a code breaks clients: it needs approval and, once there are external clients, a new version. Change the contract, backend, frontend types and tests in one commit.
