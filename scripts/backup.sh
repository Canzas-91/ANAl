#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
umask 077

dump_cluster() {
    for node in pg-a pg-b; do
        if [ -n "$(docker compose ps --status running --quiet "$node")" ]; then
            docker compose exec -T "$node" sh -ec '
                PGPASSWORD=$(cat /run/secrets/db_owner_password) PGTARGETSESSIONATTRS=read-write PGCONNECT_TIMEOUT=2 exec pg_dump \
                    -h db-router,db-router-replica -U autoeda_owner -d autoeda -Fc \
                    --exclude-table-data=autoeda.sessions --exclude-table-data=autoeda.rate_limits \
                    --exclude-table-data=autoeda.login_failures
            '
            return
        fi
    done
    printf '%s\n' 'No PostgreSQL cluster node is running.' >&2
    return 1
}

if [ "${1:-}" = --stdout ]; then
    dump_cluster
    exit
fi
if [ "$#" -ne 0 ]; then
    printf '%s\n' 'Usage: scripts/backup.sh [--stdout]' >&2
    exit 2
fi
mkdir -p backups
dump=$(mktemp 'backups/autoeda.XXXXXXXX')
trap 'rm -f "$dump"' EXIT HUP INT TERM
dump_cluster > "$dump"
mv "$dump" "$dump.dump"
trap - EXIT HUP INT TERM
printf '%s\n' "$dump.dump"
