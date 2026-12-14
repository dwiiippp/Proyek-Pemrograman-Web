#!/bin/sh
set -e

echo "Checking database schema..."

# Try to connect and check if tables exist
psql "$DATABASE_URL" -c "SELECT 1 FROM users LIMIT 1;" 2>/dev/null && {
  echo "Database tables already exist"
} || {
  echo "Creating database schema..."
  psql "$DATABASE_URL" < /app/db/postgres_schema.sql
  echo "Schema created successfully"
}

echo "Starting server..."
exec ./server
