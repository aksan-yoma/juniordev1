#!/bin/bash

# Test script for Clean Architecture version
# Updated to use /api/v1 prefix

BASE_URL="http://localhost:8080"
API_URL="${BASE_URL}/api/v1"

echo "🧪 Testing Junior Dev Challenge API (Clean Architecture)"
echo "=========================================="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TESTS_RUN=0
TESTS_PASSED=0
TESTS_FAILED=0

# Function to test endpoint
test_endpoint() {
    local name=$1
    local method=$2
    local endpoint=$3
    local data=$4
    local expected_status=$5
    
    TESTS_RUN=$((TESTS_RUN + 1))
    echo "Test $TESTS_RUN: $name"
    
    if [ -z "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X $method "${API_URL}${endpoint}")
    else
        response=$(curl -s -w "\n%{http_code}" -X $method "${API_URL}${endpoint}" \
            -H "Content-Type: application/json" \
            -d "$data")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    echo "Response: $body"
    echo "Status: $http_code"
    
    if [ "$http_code" = "$expected_status" ]; then
        echo -e "${GREEN}✓ PASS${NC}"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        echo -e "${RED}✗ FAIL (Expected $expected_status, got $http_code)${NC}"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi
    echo ""
}

# Check if server is running
echo "Checking if server is running..."
if ! curl -s "${BASE_URL}/health" > /dev/null; then
    echo -e "${RED}❌ Server is not running!${NC}"
    echo "Please start the server first:"
    echo "  go run main.go serve"
    exit 1
fi
echo -e "${GREEN}✓ Server is running${NC}"
echo ""

# Test 1: Health Check
echo "=========================================="
echo "Health Check"
echo "=========================================="
response=$(curl -s "${BASE_URL}/health")
echo "Response: $response"
if [[ $response == *"ok"* ]]; then
    echo -e "${GREEN}✓ Health check passed${NC}"
else
    echo -e "${RED}✗ Health check failed${NC}"
fi
echo ""

# Test 2: Create Product (Bug 1 - Validation Error)
echo "=========================================="
echo "Bug 1: POST /api/v1/products (Validation Error)"
echo "=========================================="
test_endpoint \
    "Create product with valid data (should fail due to Bug 1)" \
    "POST" \
    "/products" \
    '{"name":"Laptop","description":"High-end gaming laptop","price":1200,"stock":5}' \
    "201"

# Test 3: Get All Products (Bug 2 - Query Error)
echo "=========================================="
echo "Bug 2: GET /api/v1/products (Query Error)"
echo "=========================================="
test_endpoint \
    "Get all products (should fail due to Bug 2)" \
    "GET" \
    "/products" \
    "" \
    "200"

# Test 4: Get Single Product (Bug 3 - Syntax Error)
echo "=========================================="
echo "Bug 3: GET /api/v1/products/1 (Syntax Error)"
echo "=========================================="
test_endpoint \
    "Get product by ID (should fail due to Bug 3)" \
    "GET" \
    "/products/1" \
    "" \
    "200"

# Test 5: Update Product (Bug 4 - Logic Error)
echo "=========================================="
echo "Bug 4: PUT /api/v1/products/1 (Logic Error)"
echo "=========================================="
test_endpoint \
    "Update product (will not actually update due to Bug 4)" \
    "PUT" \
    "/products/1" \
    '{"name":"Updated Laptop","description":"Updated description","price":1500,"stock":10}' \
    "200"

# Test 6: Delete Product (Bug 5 - Type Mismatch)
echo "=========================================="
echo "Bug 5: DELETE /api/v1/products/1 (Type Mismatch)"
echo "=========================================="
test_endpoint \
    "Delete product (type conversion issue - Bug 5)" \
    "DELETE" \
    "/products/1" \
    "" \
    "200"

# Summary
echo "=========================================="
echo "Test Summary"
echo "=========================================="
echo "Total tests run: $TESTS_RUN"
echo -e "${GREEN}Tests passed: $TESTS_PASSED${NC}"
echo -e "${RED}Tests failed: $TESTS_FAILED${NC}"
echo ""

if [ $TESTS_FAILED -gt 0 ]; then
    echo -e "${YELLOW}⚠️  Some tests failed - this is expected!${NC}"
    echo "The project has 5 intentional bugs for you to fix."
    echo ""
    echo "Next steps:"
    echo "1. Read CLEAN_ARCHITECTURE.md to understand the structure"
    echo "2. Check HINTS.md for clues"
    echo "3. Fix the bugs and rerun this script"
else
    echo -e "${GREEN}🎉 All tests passed! Great job!${NC}"
fi
