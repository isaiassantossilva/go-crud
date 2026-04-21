#!/usr/bin/env bash
# Sample requests for the go-crud API. Start the server first (`make run`),
# then copy these commands into Postman or run them directly.

BASE_URL="${BASE_URL:-http://localhost:8080}"

# -- Health check ------------------------------------------------------------
curl -i "$BASE_URL/health"

# -- Create a product --------------------------------------------------------
curl -i -X POST "$BASE_URL/products" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Go Programming Language",
    "description": "Canonical Go book by Donovan & Kernighan",
    "price_cents": 5990,
    "stock": 25
  }'

# -- List all products -------------------------------------------------------
curl -i "$BASE_URL/products"

# -- Get a product by id (replace <id> with the value returned from POST) ----
curl -i "$BASE_URL/products/<id>"

# -- Partially update a product (PATCH; send only the fields you change) -----
curl -i -X PATCH "$BASE_URL/products/<id>" \
  -H "Content-Type: application/json" \
  -d '{"price_cents": 4990, "stock": 30}'

# -- Delete a product --------------------------------------------------------
curl -i -X DELETE "$BASE_URL/products/<id>"

# -- Error examples ----------------------------------------------------------
# 400 Bad Request (missing required "name")
curl -i -X POST "$BASE_URL/products" \
  -H "Content-Type: application/json" \
  -d '{"price_cents": 100}'

# 404 Not Found
curl -i "$BASE_URL/products/does-not-exist"
