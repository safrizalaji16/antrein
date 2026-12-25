# Back Up and Restore

The local stack has no automatic backup. Its volume holds synthetic data and may be thrown away. Production needs encrypted automatic backups with 35 days of retention and a quarterly restore test (`PRIVACY_POLICY_V1`); DEPLOY-004 is blocked by ARCH-005.

## Rehearse

```bash
make drill
```

The drill dumps the running database, restores it into a scratch database, compares the counts, runs the deletion job on the copy, checks that the audit log is still append-only, and drops the copy. It prints the time it took. It fails if any step fails.

## Back up by hand

```bash
umask 077
docker compose --file deploy/compose.yaml exec -T postgres \
  pg_dump --username antrein_owner --format custom antrein > antrein.dump
```

The dump contains encrypted personal data and all digests. Without the keys in `deploy/.env` the names and phone numbers cannot be read, and ticket links stop working. Keep the keys apart from the dump. Delete the dump within 24 hours.

## Restore

1. Stop everything that serves or changes data.

   ```bash
   docker compose --file deploy/compose.yaml stop proxy web api worker
   ```

2. Keep the damaged database under another name and create an empty one.

   ```bash
   docker compose --file deploy/compose.yaml exec -T postgres psql --username antrein_owner --dbname postgres \
     --command "ALTER DATABASE antrein RENAME TO antrein_damaged" --command "CREATE DATABASE antrein"
   ```

3. Restore the dump. The database roles must exist; the stack creates them with a new volume.

   ```bash
   docker compose --file deploy/compose.yaml exec -T postgres \
     pg_restore --username antrein_owner --dbname antrein --exit-on-error < antrein.dump
   ```

4. Before anybody uses it: apply missing migrations, delete what has expired since the backup, and end all sessions.

   ```bash
   ctl migrate up
   ctl retention
   sql --command "UPDATE auth_session_families SET revoked_at = now(), revoke_reason = 'RESTORED' WHERE revoked_at IS NULL"
   ```

   If data was deleted early on request, delete it again. Compare the `deletion_ledger` of the damaged database, if it can still be read.

5. Start the stack with `make up`, check `/readyz`, sign in, and call one test ticket.
6. Drop `antrein_damaged` when the cause is understood.

Bookings and calls made after the backup are lost. Tell the counters to compare the last called numbers with their notes before they continue.
