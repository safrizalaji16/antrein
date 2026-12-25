# Runbooks

Procedures for operators of the local stack. There is no production environment (ADR-0005), so these pages name no on-call person, provider or recovery target. A production release must add them.

| Situation | Runbook |
|---|---|
| Back up, restore, rehearse a restore | [backup-restore.md](backup-restore.md) |
| Deletion job, legal hold, dead letters, first administrator, migrations | [data-operations.md](data-operations.md) |
| Something is broken: signals, diagnosis, manual fallback | [incidents.md](incidents.md) |

Commands use this short form:

```bash
ctl() { docker compose --file deploy/compose.yaml run --rm ctl "$@"; }
sql() { docker compose --file deploy/compose.yaml exec postgres psql --username antrein_owner --dbname antrein "$@"; }
```
