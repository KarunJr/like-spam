#!/bin/bash

for i in {1..10}; do
    curl -X POST localhost:8090/adduser \
    -H "Content-Type:application/json" \
    -d "{\"username\": \"kamala_$i\"}" &
done
wait

