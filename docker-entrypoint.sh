#!/bin/sh
set -e

echo "=== Docker Entrypoint Starting ==="
echo "Env vars: DB_HOST=$DB_HOST DB_PORT=$DB_PORT DB_USER=$DB_USER DB_NAME=$DB_NAME"

echo "Waiting for database..."
sleep 3

echo "Building connection string..."
DB_URL="postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSL_MODE:-disable}"

echo "Testing database connection..."
if psql "$DB_URL" -c "SELECT version();" 2>&1 | head -1; then
  echo "✓ Database connection successful"
else
  echo "✗ Database connection failed - will continue anyway"
fi

echo "Checking if tables exist..."
if psql "$DB_URL" -c "SELECT 1 FROM pg_tables WHERE tablename='users';" 2>&1 | grep -q "1"; then
  echo "✓ Tables already exist"
else
  echo "✗ Tables missing - creating schema..."
  if [ -f /app/db/postgres_schema.sql ]; then
    echo "Schema file found, executing..."
    if psql "$DB_URL" -f /app/db/postgres_schema.sql 2>&1; then
      echo "✓ Schema created successfully"
    else
      echo "✗ Schema creation failed"
    fi
  else
    echo "✗ Schema file not found at /app/db/postgres_schema.sql"
    ls -la /app/db/ 2>&1 || echo "db directory not found"
  fi
fi

echo "Starting server..."
exec ./server


