#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
compose_file=${COMPOSE_FILE:-compose.yaml}
docker compose -f "$compose_file" pull
docker compose -f "$compose_file" up --detach --remove-orphans
docker compose -f "$compose_file" ps
