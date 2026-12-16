#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
umask 077
scratch=$(mktemp -d "${TMPDIR:-/tmp}/autoeda-restore.XXXXXXXX")
suffix=$(basename "$scratch" | tr '[:upper:]' '[:lower:]' | tr -cd '[:alnum:]')
project="autoeda-$suffix"
restore_compose() { docker compose -p "$project" -f compose.yaml "$@"; }

cleanup() {
    restore_compose down --volumes >&2 || true
    rm -f "$scratch/autoeda.dump"
    rmdir "$scratch"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

./scripts/backup.sh --stdout > "$scratch/autoeda.dump"
restore_compose up -d --wait --wait-timeout 90 db >&2
restore_compose exec -T db pg_restore -U autoeda_owner -d autoeda \
    --single-transaction --exit-on-error --no-owner < "$scratch/autoeda.dump"

result=$(restore_compose exec -T db sh -ec '
    PGPASSWORD=$(cat /run/secrets/db_app_password) exec psql \
       -h 127.0.0.1 -U autoeda_app -d autoeda -XAt -v ON_ERROR_STOP=1 -c "$1"
' restore-check 'SELECT (SELECT count(*) FROM autoeda.users),
    (SELECT count(*) FROM autoeda.sessions), (SELECT count(*) FROM autoeda.rate_limits),
    (SELECT count(*) FROM autoeda.login_failures)')
case "$result" in
    *'|0|0|0') printf 'PASS: fresh database restored. Accounts: %s. Sessions and rate limits: 0.\n' "${result%%|*}" ;;
    *) printf 'Unexpected restore results: %s\n' "$result" >&2; exit 1 ;;
esac
if [ "${1:-}" = --go-tests ]; then
    docker build --target build -t autoeda-go-tests:local ./backend >&2
    secret_dir=${AUTOEDA_SECRETS_DIR:-.secrets}
    secret_dir=$(cd "$secret_dir" && pwd)
    docker run --rm --network "${project}_database" \
        --mount "type=bind,source=$secret_dir/db_owner_password,target=/run/secrets/db_owner_password,readonly" \
        --mount "type=bind,source=$secret_dir/db_app_password,target=/run/secrets/db_app_password,readonly" \
        -e AUTOEDA_TEST_PG=1 -e APP_ENV=development -e DB_SSLMODE=disable \
        -e DB_PASSWORD_FILE=/run/secrets/db_owner_password \
        autoeda-go-tests:local go test ./internal/store -count=1 -v
fi
