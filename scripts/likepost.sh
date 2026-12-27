mapfile -t ids < <(docker exec -i docker-postgres-1 psql -U karun -d X_DB -t -A -c "SELECT id FROM users LIMIT 50;")

# # Verify the array
# echo "Total IDs: ${#ids[@]}"
# echo "First ID: ${ids[0]}"
POST_ID="63ce9b24-7c0b-4f9e-a506-637a403ab731"
echo "Total Ids: ${#ids[@]}"
for id in "${ids[@]}"; do
    curl -X POST localhost:8090/postlikes \
    -H "Content-Type: application/json" \
    -d "{\"postId\": \"$POST_ID\", \"userId\": \"$id\"}"
done