#!/usr/bin/env bash
#
# seed_people.sh — thin wrapper over the Go implementation seed_big.go.
#
# Goal: populate GraniteDB with EXACTLY 10,000 nodes and 1,000,000 edges.
#   Nodes: 9,914 Person + 10 Name + 10 Surname + 5 City + 5 Job + 5 Company
#         + 5 Skill + 46 BirthYear (int, 1960–2005)
#   Edges: 7 attribute edges per person (69,398) + located_in (5)
#          + friends 930,597 (clique of 1360 people + cross edges)
#
# Implementation: seed_big.go (Go stdlib) — /labels registration, wipe
# (delete+detach), insert in chunks of ~20,000 edges and self-verify via
# /query. Details: agent-data/reports/task_0014-seed-big-spec.md.
#
# Usage:
#   ./seed_people.sh            # server at http://localhost:8080
#   BASE_URL=http://host:port ./seed_people.sh
#   WIPE=0 ./seed_people.sh     # do not overwrite (keeps existing nodes)
#   CHUNK_SIZE=50000 ./seed_people.sh   # insert chunk size

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
WIPE="${WIPE:-1}"
CHUNK_SIZE="${CHUNK_SIZE:-20000}"

command -v go >/dev/null 2>&1 || { echo "error: go not found" >&2; exit 1; }

echo "→ target: $BASE_URL (wipe=$WIPE, chunk-size=$CHUNK_SIZE)"
go run seed_big.go \
    -base-url "$BASE_URL" \
    -chunk-size "$CHUNK_SIZE" \
    -wipe $([[ "$WIPE" == "1" ]] && echo true || echo false)
