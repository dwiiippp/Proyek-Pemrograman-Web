#!/bin/sh
set -e

echo "Waiting for database..."
sleep 2

echo "Checking database schema..."

# Build connection string from env vars
DB_URL="postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSL_MODE:-disable}"

# Check if tables exist
if psql "$DB_URL" -c "SELECT 1 FROM users LIMIT 1;" 2>/dev/null; then
  echo "Database tables already exist"
else
  echo "Creating database schema..."
  psql "$DB_URL" < /app/db/postgres_schema.sql
  echo "Schema created successfully"
fi

echo "Starting server..."
exec ./server

