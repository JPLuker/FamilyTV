# Household database backups

Run from the directory containing compose.yaml. The database contains parent credential hashes, active session credentials and child profile settings. Keep backups private. The legacy JSON volume remains read-only after import.

## Downloads and fact pictures

The database doesn't hold files. Videos added from YouTube and the pictures you add to facts live in the downloads volume (`familytv_downloads`, or the folder set by `MONTESSORI_DOWNLOAD_ROOT`). Back that up with your media. To copy the named volume into this folder:

```sh
docker run --rm -v familytv_familytv_downloads:/downloads:ro -v "$PWD":/backup alpine tar -czf /backup/montessori-downloads.tar.gz -C /downloads .
```

The volume's full name starts with your Compose project name; `docker volume ls` shows it.

## Make and verify a backup

Use a new private directory for each backup. PostgreSQL takes a consistent snapshot while Montessori is running.

```sh
set -eu
umask 077
backup_dir=$(mktemp -d ./montessori-backup-XXXXXXXX)
docker compose exec -T -u postgres db pg_dump -Fc -d familytv > "$backup_dir/household.dump"
docker compose exec -T -u postgres db pg_restore --list < "$backup_dir/household.dump" > "$backup_dir/contents.txt"
```

Verify recovery by restoring the archive into a fresh database. The following command stops if the verification database already exists. The final query prints the schema version and number of profiles.

```sh
set -eu
docker compose exec -T -u postgres db createdb --owner=familytv montessori_verify
docker compose exec -T -u postgres db pg_restore --exit-on-error --single-transaction -d montessori_verify < "$backup_dir/household.dump"
docker compose exec -T -u postgres db psql -d montessori_verify -c "SELECT version, coalesce(jsonb_array_length(document->'profiles'),0) AS profiles FROM familytv_household"
```

## Recover on a fresh installation

Start only the database in a fresh Compose project with empty volumes. Restore before starting the API.

```sh
set -eu
docker compose up -d --wait db
docker compose exec -T -u postgres db pg_restore --exit-on-error --single-transaction -d familytv < "$backup_dir/household.dump"
docker compose up -d api
```

Sign in and check the profiles. Keep the original installation and verified archive until recovery is confirmed.
