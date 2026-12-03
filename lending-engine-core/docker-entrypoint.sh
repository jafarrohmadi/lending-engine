#!/bin/sh
set -e

echo "Waiting for postgres at ${DB_HOST}:${DB_PORT}..."
until pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"; do
  sleep 1
done
echo "Postgres is ready!"

echo "Ensuring schema_migrations tracking table exists..."
psql -v ON_ERROR_STOP=1 -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations_applied (
    filename VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
SQL

echo "Running database SQL migrations..."
for f in $(ls database/migrations/*.up.sql | sort); do
  fname=$(basename "$f")
  applied=$(psql -tAc "SELECT 1 FROM schema_migrations_applied WHERE filename = '${fname}'" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME")
  if [ "$applied" = "1" ]; then
    echo "Skipping already applied migration: $fname"
  else
    echo "Applying migration: $fname"
    psql -v ON_ERROR_STOP=1 -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$f"
    psql -v ON_ERROR_STOP=1 -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "INSERT INTO schema_migrations_applied (filename) VALUES ('${fname}') ON CONFLICT DO NOTHING;"
  fi
done
echo "Migrations completed!"

echo "Starting server..."
exec ./server
