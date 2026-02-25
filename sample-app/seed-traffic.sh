#!/usr/bin/env bash
set -euo pipefail

# Seed traffic for Reflect recording.
# Sends diverse HTTP requests through the Reflect proxy.

BASE_URL="${REFLECT_PROXY:-http://localhost:9090}"

echo "==> Sending traffic to ${BASE_URL}"

# 1. Health check
echo "--- GET /api/health"
curl -s "${BASE_URL}/api/health" | head -c 200
echo

# 2. List initial todos (seeded by init.sql)
echo "--- GET /api/todos"
curl -s "${BASE_URL}/api/todos" | head -c 500
echo

# 3. Get a single todo
echo "--- GET /api/todos/1"
curl -s "${BASE_URL}/api/todos/1" | head -c 200
echo

# 4. Create first new todo
echo "--- POST /api/todos (Learn Reflect)"
curl -s -X POST "${BASE_URL}/api/todos" \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Reflect"}' | head -c 200
echo

# 5. Create second new todo
echo "--- POST /api/todos (Record everything)"
curl -s -X POST "${BASE_URL}/api/todos" \
  -H "Content-Type: application/json" \
  -d '{"title":"Record everything"}' | head -c 200
echo

# 6. Update a todo (mark as completed)
echo "--- PUT /api/todos/1"
curl -s -X PUT "${BASE_URL}/api/todos/1" \
  -H "Content-Type: application/json" \
  -d '{"completed":true}' | head -c 200
echo

# 7. Verify the update
echo "--- GET /api/todos/1 (after update)"
curl -s "${BASE_URL}/api/todos/1" | head -c 200
echo

# 8. Delete a todo
echo "--- DELETE /api/todos/3"
curl -s -o /dev/null -w "HTTP %{http_code}" -X DELETE "${BASE_URL}/api/todos/3"
echo

# 9. List all todos (verify deletion)
echo "--- GET /api/todos (after changes)"
curl -s "${BASE_URL}/api/todos" | head -c 500
echo

echo "==> Done. Sent 9 requests."
