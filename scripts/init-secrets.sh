#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
directory=${AUTOEDA_SECRETS_DIR:-.secrets}
umask 077
mkdir -p "$directory"
chmod 700 "$directory"
for name in db_owner_password db_app_password db_replication_password patroni_admin_password; do
    target="$directory/$name"
    if [ -f "$target" ]; then
        continue
    fi
    temporary=$(mktemp "$directory/.secret.XXXXXXXX")
    trap 'rm -f "$temporary"' EXIT HUP INT TERM
    openssl rand -hex 32 > "$temporary"
    # Containers use different numeric UIDs. The parent directory stays private.
    chmod 444 "$temporary"
    ln "$temporary" "$target" 2>/dev/null || test -f "$target"
    rm -f "$temporary"
    trap - EXIT HUP INT TERM
done
printf 'Database secret files are ready in %s\n' "$directory"
