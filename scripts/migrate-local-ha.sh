#!/bin/sh
# Transfer an existing single-node AutoEDA database to a new local cluster.
set -eu

cd "$(dirname "$0")/.."
umask 077
source_compose() { docker compose -f compose.yaml "$@"; }
ha_compose() { docker compose -f compose.yaml -f compose.override.yaml "$@"; }
target_sql() {
    ha_compose exec -T pg-a sh -ec '
        PGPASSWORD=$(cat /run/secrets/db_owner_password) exec psql \
            -h db-router -U autoeda_owner -d autoeda -XAt -v ON_ERROR_STOP=on -c "$1"
    ' autoeda-migration "$1"
}

if [ -z "$(source_compose ps --status running --quiet db)" ]; then
    printf '%s\n' 'Start the existing single-node database before migrating it.' >&2
    exit 1
fi

./scripts/init-secrets.sh
ha_compose up -d --build --wait --wait-timeout 120 pg-a pg-b db-router db-router-replica
if [ "$(target_sql "SELECT to_regnamespace('autoeda') IS NULL")" != "t" ]; then
    printf '%s\n' 'The destination already contains the AutoEDA schema. Migration stopped.' >&2
    exit 1
fi

attempt=0
while [ "$(target_sql "SELECT count(*) FROM pg_stat_replication WHERE state = 'streaming' AND sync_state = 'sync'")" != "1" ]; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 30 ]; then
        printf '%s\n' 'The replica is not synchronized. Migration stopped.' >&2
        exit 1
    fi
    sleep 1
done

dump=$(mktemp "${TMPDIR:-/tmp}/autoeda-ha.XXXXXXXX")
phase=before-reroute
cleanup() {
    result=$?
    rm -f "$dump"
    if [ "$result" -ne 0 ] && [ "$phase" = before-reroute ]; then
        source_compose up -d --no-build api api-replica || true
    fi
    exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

source_compose stop api api-replica
counts_sql='SELECT (SELECT count(*) FROM autoeda.users), (SELECT count(*) FROM autoeda.sessions)'
source_counts=$(source_compose exec -T db psql -U autoeda_owner -d autoeda -XAt -v ON_ERROR_STOP=on -c "$counts_sql")
source_compose exec -T db pg_dump -U autoeda_owner -d autoeda --format=custom > "$dump"
ha_compose exec -T pg-a sh -ec '
    PGPASSWORD=$(cat /run/secrets/db_owner_password) exec pg_restore \
        -h db-router -U autoeda_owner -d autoeda --single-transaction --exit-on-error --no-owner
' < "$dump"
if [ "$(target_sql "$counts_sql")" != "$source_counts" ]; then
    printf '%s\n' 'Account or session counts differ after the transfer.' >&2
    exit 1
fi

phase=reroute-started
ha_compose up -d --no-build --wait --wait-timeout 90 migrate api api-replica gateway
source_compose stop db
printf '%s\n' 'Existing accounts and sessions are now on the local PostgreSQL cluster. The original volume is retained.'
