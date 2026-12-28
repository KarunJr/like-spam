#! /bin/bash
set -euo pipefail

LIMIT=$1
LAST_ID="${2:-00000000-0000-0000-0000-000000000000}"
POST_ID="63ce9b24-7c0b-4f9e-a506-637a403ab731"


while true; do 
    mapfile -t ids < <(docker exec -i docker-postgres-1 psql -U karun -d X_DB -t -A -c "SELECT id FROM users WHERE id > '$LAST_ID' ORDER BY id ASC LIMIT $LIMIT;")

    count=${#ids[@]}
    echo "Fetched $count IDs (starting after ${LAST_ID})"

    if [ "$count" -eq 0 ]; then
        echo "All users processed"
        break
    fi

    # for id in "${ids[@]}"; do
    # curl -s -f -X POST localhost:8090/postlikes \
    # -H "Content-Type: application/json" \
    # -d "{\"postId\": \"$POST_ID\", \"userId\": \"$id\"}" > /dev/null
    # done
    for i in "${!ids[@]}"; do
        if [ "$i" -gt 0 ]; then
            printf 'next\n'
        fi
        printf 'url = "http://localhost:8090/postlikes"\n'
        printf 'request = "POST"\n'
        printf 'header = "Content-Type: application/json"\n'
        printf 'data = "{\\"postId\\": \\"%s\\", \\"userId\\": \\"%s\\"}"\n' "$POST_ID" "${ids[$i]}"
    done | curl -sS -f -K - > /dev/null

    LAST_ID="${ids[-1]}"
    echo "Batch complete. LAST ID: $LAST_ID"
done