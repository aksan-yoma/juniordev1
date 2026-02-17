#!/bin/bash

echo "======================================"
echo "Junior Dev Debug Challenge - API Test"
echo "======================================"
echo ""

BASE_URL="http://localhost:8080"

echo "Make sure the server is running on $BASE_URL"
echo "Press Enter to start testing..."
read

echo ""
echo "1️⃣  Testing CREATE Product (POST /products)"
echo "-------------------------------------------"
curl -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "description": "High-performance laptop",
    "price": 999.99,
    "stock": 10
  }' | jq .
echo ""
echo ""

echo "2️⃣  Testing GET All Products (GET /products)"
echo "-------------------------------------------"
curl -X GET $BASE_URL/products | jq .
echo ""
echo ""

echo "3️⃣  Testing GET Product by ID (GET /products/1)"
echo "-------------------------------------------"
curl -X GET $BASE_URL/products/1 | jq .
echo ""
echo ""

echo "4️⃣  Testing UPDATE Product (PUT /products/1)"
echo "-------------------------------------------"
curl -X PUT $BASE_URL/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Laptop",
    "description": "Updated description",
    "price": 1299.99,
    "stock": 5
  }' | jq .
echo ""
echo ""

echo "5️⃣  Testing DELETE Product (DELETE /products/1)"
echo "-------------------------------------------"
curl -X DELETE $BASE_URL/products/1 | jq .
echo ""
echo ""

echo "======================================"
echo "Testing Complete!"
echo "======================================"
echo ""
echo "Did you encounter errors? Good! 🐛"
echo "Now it's time to debug and fix them!"
echo ""
