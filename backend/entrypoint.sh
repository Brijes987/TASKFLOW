#!/bin/sh
set -e

echo "Waiting for database to be ready..."
until pg_isready -h db -U taskflow; do
  echo "Database is unavailable - sleeping"
  sleep 2
done

echo "Database is up - running migrations"
migrate -path=./migrations -database="${DATABASE_URL}" up

echo "Starting application..."
exec ./main
