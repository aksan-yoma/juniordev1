# Test Cases for Debugging

Use these test cases to verify each endpoint. Try them before and after fixing the bugs!

## Prerequisites
- Server running on http://localhost:8080
- cURL or Postman installed
- jq installed (optional, for pretty JSON output)

---

## Test Case 1: Create Product (POST)

### Test with Valid Data
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gaming Mouse",
    "description": "RGB gaming mouse with 16000 DPI",
    "price": 59.99,
    "stock": 25
  }'
```

**Expected (BEFORE fix)**: Error - "Price and stock must be positive values"  
**Expected (AFTER fix)**: Status 201, product created successfully

### Test with Invalid Data (Negative Price)
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Invalid Product",
    "description": "This should fail",
    "price": -10.00,
    "stock": 5
  }'
```

**Expected (BEFORE fix)**: Product created (BUG!)  
**Expected (AFTER fix)**: Error - "Price and stock must be positive values"

### Test with Empty Name
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "",
    "description": "No name product",
    "price": 10.00,
    "stock": 5
  }'
```

**Expected (BEFORE fix)**: Product created (BUG!)  
**Expected (AFTER fix)**: Error - "Product name is required"

---

## Test Case 2: Get All Products (GET)

```bash
curl -X GET http://localhost:8080/products
```

**Expected (BEFORE fix)**: Error - undefined method "Finds"  
**Expected (AFTER fix)**: Status 200, array of all products

---

## Test Case 3: Get Product by ID (GET)

### Get Existing Product
```bash
curl -X GET http://localhost:8080/products/1
```

**Expected (BEFORE fix)**: Compilation error - "prodcut" undefined  
**Expected (AFTER fix)**: Status 200, product details

### Get Non-Existent Product
```bash
curl -X GET http://localhost:8080/products/9999
```

**Expected**: Status 404, "Product not found"

---

## Test Case 4: Update Product (PUT)

### First, create a product to update
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Original Product",
    "description": "Original description",
    "price": 100.00,
    "stock": 10
  }'
```

### Then update it
```bash
curl -X PUT http://localhost:8080/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "UPDATED Product",
    "description": "UPDATED description",
    "price": 150.00,
    "stock": 20
  }'
```

**Expected (BEFORE fix)**: Returns original values (no update happens)  
**Expected (AFTER fix)**: Returns updated values

### Verify the update
```bash
curl -X GET http://localhost:8080/products/1
```

**Check**: Does the product show updated values?

---

## Test Case 5: Delete Product (DELETE)

### Create a product to delete
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "To Be Deleted",
    "description": "This will be deleted",
    "price": 25.00,
    "stock": 5
  }'
```

### Delete it
```bash
curl -X DELETE http://localhost:8080/products/1
```

**Expected (BEFORE fix)**: May work or fail depending on implementation  
**Expected (AFTER fix)**: Status 200, "Product deleted successfully"

### Verify deletion
```bash
curl -X GET http://localhost:8080/products/1
```

**Expected**: Status 404, "Product not found"

---

## Full Test Sequence

Here's a complete test sequence to run through all endpoints:

```bash
# 1. Create multiple products
echo "Creating products..."
curl -X POST http://localhost:8080/products -H "Content-Type: application/json" -d '{"name":"Laptop","description":"High-end laptop","price":1200.00,"stock":5}'
curl -X POST http://localhost:8080/products -H "Content-Type: application/json" -d '{"name":"Mouse","description":"Wireless mouse","price":25.00,"stock":50}'
curl -X POST http://localhost:8080/products -H "Content-Type: application/json" -d '{"name":"Keyboard","description":"Mechanical keyboard","price":80.00,"stock":30}'

# 2. Get all products
echo "Getting all products..."
curl -X GET http://localhost:8080/products

# 3. Get specific product
echo "Getting product ID 2..."
curl -X GET http://localhost:8080/products/2

# 4. Update product
echo "Updating product ID 2..."
curl -X PUT http://localhost:8080/products/2 -H "Content-Type: application/json" -d '{"name":"Premium Mouse","description":"RGB Wireless mouse","price":45.00,"stock":40}'

# 5. Verify update
echo "Verifying update..."
curl -X GET http://localhost:8080/products/2

# 6. Delete product
echo "Deleting product ID 3..."
curl -X DELETE http://localhost:8080/products/3

# 7. Verify deletion
echo "Verifying deletion..."
curl -X GET http://localhost:8080/products/3

# 8. Get all products again
echo "Final product list..."
curl -X GET http://localhost:8080/products
```

---

## Debugging Checklist

Use this checklist as you debug each endpoint:

- [ ] **Bug 1 (POST)**: Can you create a product with valid data?
- [ ] **Bug 1 (POST)**: Are negative prices/stock rejected?
- [ ] **Bug 1 (POST)**: Are empty names rejected?
- [ ] **Bug 2 (GET)**: Can you retrieve all products without errors?
- [ ] **Bug 3 (GET by ID)**: Can you get a specific product?
- [ ] **Bug 3 (GET by ID)**: Does it compile without errors?
- [ ] **Bug 4 (PUT)**: Do updates actually change the product data?
- [ ] **Bug 4 (PUT)**: Can you verify the changes persist?
- [ ] **Bug 5 (DELETE)**: Can you delete a product?
- [ ] **Bug 5 (DELETE)**: Is the product actually removed from the database?

---

## Tips for Testing

1. **Test one endpoint at a time** - Fix and verify before moving to the next
2. **Use the error messages** - They tell you exactly what's wrong
3. **Check the server logs** - Look at the terminal where the server is running
4. **Read the code** - Understand what each function is supposed to do
5. **Compare before/after** - See how your fixes change the behavior

Happy debugging! 🐛➡️✨
