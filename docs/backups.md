# Backups, exports and restore (F24, F25)

## What runs on its own

The worker schedules these jobs. Admins can also start any of them from the governance dashboard.

| Job | When | Kept | Where |
|---|---|---|---|
| Database backup (`pg_dump -Fc`, checked with `pg_restore --list`) | every 24 h | the newest 14 | `backups/<time>-<id>.dump` |
| Public export (public items, credits and playable recordings) | every 7 days, and after a removal | the newest one that is not withdrawn | `exports/<id>.tar.gz` |
| Full export (everything, including removals in progress and original recordings) | every 7 days | admins only | `exports/<id>.tar.gz` |

Files go to the S3 bucket when `S3_BUCKET` is set. Otherwise they go under `DATA_DIR`, and recordings under `MEDIA_DIR`.

The worker needs `pg_dump` and `pg_restore` from the same PostgreSQL major version as the server (17). Set `PG_DUMP` and `PG_RESTORE` when the tools sit somewhere other than the PATH. For local development, use `PG_DUMP="docker exec -i hambaa-postgres-1 pg_dump"`.

## Removals and old copies

When an item is removed or stops being public, every public export that holds it is marked withdrawn and can no longer be downloaded. A new public export is queued in its place.

When an item is purged, full exports that hold it are withdrawn as well.

Database backups are not edited. A purged item stays in older backups until they age out, at most 14 days later. The privacy policy must say this.

## Restoring a database backup

1. Download the dump from Governance → Backups. Or copy it from the bucket.
2. Restore into a new, empty database. Never restore over the live one.

   ```sh
   createdb hambaa_restored
   pg_restore --no-owner -d hambaa_restored backup.dump
   ```

3. Compare the row counts with the live database or the backup record:

   ```sh
   psql -d hambaa_restored -c "select count(*) from catalog_entries"
   ```

4. Point `DATABASE_URL` at the restored database. Then restart the API and the worker.

Recordings are not in the database dump. Restore the bucket, or `MEDIA_DIR`, from its own snapshot, or load a full export (see below).

**Last tested 2026-12-21.** I dumped the dev database and restored it into `hambaa_restore_check`. Entries, proverbs, revisions, users and credits all matched (5/1/6/5/2). The automated test `TestExportImportAndBackup` also takes and checks a backup when `HAMBAA_TEST_PG_DUMP` and `HAMBAA_TEST_PG_RESTORE` are set.

## Moving to a new server with a full export

A full export holds the content and the recordings together, so it can rebuild a site without the database dump:

```sh
ctl export full archive.tar.gz      # on the old server
ctl migrate && ctl import archive.tar.gz   # on the new, empty server
```

The import refuses to run on an archive that already has content, and it refuses public exports. Accounts are not part of an export: people sign up again, and credits keep their display names. The format is described in `backend/internal/exports/format.md`, which also ships inside each export as README.md.
