#!/bin/sh
set -eu
password_file=${DB_APP_PASSWORD_FILE:-/run/secrets/db_app_password}
AUTOEDA_APP_PASSWORD=$(cat "$password_file")
if [ "${#AUTOEDA_APP_PASSWORD}" -lt 16 ]; then
    printf '%s\n' 'Application database password is too short' >&2
    exit 1
fi
export AUTOEDA_APP_PASSWORD

psql --no-psqlrc --set ON_ERROR_STOP=on \
    --username "${POSTGRES_USER:-${PGUSER:-autoeda_owner}}" \
    --dbname "${POSTGRES_DB:-${PGDATABASE:-autoeda}}" <<'SQL'
\getenv app_password AUTOEDA_APP_PASSWORD
SELECT format(
    'CREATE ROLE autoeda_app LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION PASSWORD %L',
    :'app_password'
)
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'autoeda_app')
\gexec
SELECT format('ALTER ROLE autoeda_app PASSWORD %L', :'app_password')
\gexec
SELECT format('REVOKE ALL ON DATABASE %I FROM PUBLIC', current_database())
\gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO autoeda_app', current_database())
\gexec
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SQL
