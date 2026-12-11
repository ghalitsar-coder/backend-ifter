#!/bin/sh
# Run inside the project's PostgreSQL container with make test-restore.
set -eu
umask 077
dir=$(mktemp -d)
target="ifter_restore_$(basename "$dir" | tr -cd '[:alnum:]')"
source_db=${1:-app}
created=false
cleanup() {
    if [ "$created" = true ]; then dropdb -U app "$target"; fi
    rm -f "$dir/archive" "$dir/expected.sql" "$dir/restored.sql" "$dir/expected" "$dir/restored"
    rmdir "$dir"
}
trap cleanup EXIT
pg_dump -U app -d "$source_db" -Fc --file="$dir/archive"
createdb -U app -T template0 "$target"
created=true
pg_restore -U app --exit-on-error --single-transaction --dbname="$target" "$dir/archive"
pg_restore --data-only --file="$dir/expected.sql" "$dir/archive"
pg_dump -U app --data-only --file="$dir/restored.sql" "$target"
# Compare COPY contents and sequence values from the same backup snapshot.
extract() {
    awk '/^COPY / {table=$0; print; next} /^\\\.$/ {table=""; next} table!="" {print table "\t" $0; next} /^SELECT pg_catalog.setval/ {print}' "$1" | LC_ALL=C sort
}
extract "$dir/expected.sql" > "$dir/expected"
extract "$dir/restored.sql" > "$dir/restored"
test -s "$dir/expected"
cmp "$dir/expected" "$dir/restored"
psql -U app -d "$target" -v ON_ERROR_STOP=1 -Atc 'SELECT version FROM schema_migrations WHERE NOT dirty' | grep -E '^[0-9]+$'
echo 'Restore verified: schema, table data and sequence values.'
