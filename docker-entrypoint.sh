#!/bin/sh
set -e

echo "=== Waiting for database ==="
sleep 3

echo "=== Running migrations ==="
/bin/migrate &

echo "=== Starting server ==="
exec ./server bin/web