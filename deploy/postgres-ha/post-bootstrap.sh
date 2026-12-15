#!/bin/sh
set -eu

psql --no-psqlrc --set ON_ERROR_STOP=on --dbname "$1" \
    --command 'CREATE DATABASE autoeda OWNER autoeda_owner'

export PGHOST=/var/run/postgresql PGUSER=autoeda_owner PGDATABASE=autoeda
PGPASSWORD=$(cat /run/secrets/db_owner_password)
export PGPASSWORD
exec /usr/local/bin/autoeda-provision-role
