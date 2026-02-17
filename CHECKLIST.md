# Bug Fix Checklist ✅

Use this checklist to track your progress as you debug each endpoint!

## Setup Phase

- [ ] Go is installed (version 1.21+)
- [ ] Project dependencies downloaded (`go mod download`)
- [ ] Server starts without compilation errors
- [ ] Can access server at http://localhost:8080

---

## Bug 1: Create Product (POST /products) 🐛

**Status**: ⬜ Not Started | ⬜ In Progress | ⬜ Fixed | ⬜ Verified

### Error Symptoms
- [ ] Observed: Valid products rejected with error message
- [ ] Error says "Price and stock must be positive values"
- [ ] Even happens with positive price and stock values

### Debugging Steps
- [ ] Located the `createProduct()` function
- [ ] Found the validation logic
- [ ] Identified the boolean operator issue
- [ ] Identified the comparison operator issue
- [ ] Found the missing name validation

### Fix Applied
- [ ] Changed validation condition logic
- [ ] Added name validation check
- [ ] Code compiles without errors

### Testing
- [ ] ✅ Can create product with valid data
- [ ] ✅ Rejects product with negative price
- [ ] ✅ Rejects product with negative stock
- [ ] ✅ Rejects product with empty name
- [ ] ✅ Returns proper error messages

**Notes:**
```
[Write your notes here about what you learned]
```

---

## Bug 2: Get All Products (GET /products) 🐛

**Status**: ⬜ Not Started | ⬜ In Progress | ⬜ Fixed | ⬜ Verified

### Error Symptoms
- [ ] Observed: Server error when getting products
- [ ] Error message mentions "Finds" method
- [ ] Compilation or runtime error

### Debugging Steps
- [ ] Located the `getAllProducts()` function
- [ ] Found the GORM query line
- [ ] Identified the incorrect method name
- [ ] Checked GORM documentation

### Fix Applied
- [ ] Changed method name from `Finds` to `Find`
- [ ] Code compiles without errors

### Testing
- [ ] ✅ Can retrieve all products
- [ ] ✅ Returns empty array when no products exist
- [ ] ✅ Returns all products when they exist
- [ ] ✅ Returns proper JSON format

**Notes:**
```
[Write your notes here about what you learned]
```

---

## Bug 3: Get Product by ID (GET /products/:id) 🐛

**Status**: ⬜ Not Started | ⬜ In Progress | ⬜ Fixed | ⬜ Verified

### Error Symptoms
- [ ] Observed: Compilation error
- [ ] Error mentions undefined variable
- [ ] Error message shows "prodcut"

### Debugging Steps
- [ ] Located the `getProduct()` function
- [ ] Found the return statement
- [ ] Identified the typo in variable name
- [ ] Compared variable declaration vs usage

### Fix Applied
- [ ] Fixed variable name typo
- [ ] Code compiles without errors

### Testing
- [ ] ✅ Can retrieve product by valid ID
- [ ] ✅ Returns 404 for non-existent product
- [ ] ✅ Returns proper product data
- [ ] ✅ ID parameter works correctly

**Notes:**
```
[Write your notes here about what you learned]
```

---

## Bug 4: Update Product (PUT /products/:id) 🐛

**Status**: ⬜ Not Started | ⬜ In Progress | ⬜ Fixed | ⬜ Verified

### Error Symptoms
- [ ] Observed: Update appears to succeed
- [ ] But product data doesn't actually change
- [ ] Returns old values instead of new values
- [ ] No error messages shown

### Debugging Steps
- [ ] Located the `updateProduct()` function
- [ ] Traced the data flow from request to database
- [ ] Identified which variable has NEW data
- [ ] Identified which variable has OLD data
- [ ] Found the backwards assignment

### Fix Applied
- [ ] Reversed the assignment direction
- [ ] Now copying NEW data into EXISTING product
- [ ] Code compiles without errors

### Testing
- [ ] ✅ Can update product successfully
- [ ] ✅ Updated values persist in database
- [ ] ✅ Can verify update with GET request
- [ ] ✅ Returns updated product data
- [ ] ✅ Returns 404 for non-existent product

**Notes:**
```
[Write your notes here about what you learned]
```

---

## Bug 5: Delete Product (DELETE /products/:id) 🐛

**Status**: ⬜ Not Started | ⬜ In Progress | ⬜ Fixed | ⬜ Verified

### Error Symptoms
- [ ] Observed: Type conversion issue
- [ ] Converting string to wrong type
- [ ] May work sometimes, fail other times

### Debugging Steps
- [ ] Located the `deleteProduct()` function
- [ ] Checked the Product struct definition
- [ ] Identified Product.ID type (uint)
- [ ] Found incorrect conversion function (ParseFloat)
- [ ] Realized GORM can handle string directly

### Fix Applied
- [ ] Changed ParseFloat to correct function (or removed conversion)
- [ ] Code compiles without errors

### Testing
- [ ] ✅ Can delete product successfully
- [ ] ✅ Product is removed from database
- [ ] ✅ Returns success message
- [ ] ✅ Returns 404 for non-existent product
- [ ] ✅ Can verify deletion with GET request

**Notes:**
```
[Write your notes here about what you learned]
```

---

## Final Verification ✨

### All Endpoints Working
- [ ] POST /products - Creates products correctly
- [ ] GET /products - Returns all products
- [ ] GET /products/:id - Returns specific product
- [ ] PUT /products/:id - Updates products correctly
- [ ] DELETE /products/:id - Deletes products correctly

### Full CRUD Cycle Test
- [ ] Create a product
- [ ] Read all products (see the new one)
- [ ] Read single product by ID
- [ ] Update the product
- [ ] Verify update worked
- [ ] Delete the product
- [ ] Verify deletion worked

### Code Quality
- [ ] No compilation errors
- [ ] No runtime errors
- [ ] Code is clean and readable
- [ ] Proper error handling maintained

---

## Reflection Questions 🤔

Answer these to solidify your learning:

1. **Which bug was the easiest to find and fix? Why?**
   ```
   [Your answer here]
   ```

2. **Which bug was the hardest? Why?**
   ```
   [Your answer here]
   ```

3. **What debugging techniques did you use?**
   ```
   [Your answer here]
   ```

4. **What did you learn about reading error messages?**
   ```
   [Your answer here]
   ```

5. **What will you do differently next time you encounter a bug?**
   ```
   [Your answer here]
   ```

6. **How can you prevent similar bugs in your future code?**
   ```
   [Your answer here]
   ```

---

## Completion 🎉

- [ ] All bugs fixed
- [ ] All tests passing
- [ ] Reflection questions answered
- [ ] Ready to tackle real-world debugging!

**Congratulations!** You've completed the Junior Dev Debug Challenge! 

You've learned valuable debugging skills that will serve you throughout your career. Remember:
- **Bugs are normal** - every developer encounters them
- **Error messages are your friends** - they tell you what's wrong
- **Take it step by step** - debug systematically
- **Practice makes perfect** - the more you debug, the better you get

Keep coding, keep learning, and keep debugging! 💪🚀
