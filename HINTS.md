# Debugging Hints 💡

If you're stuck, here are some hints for each bug. Try to solve them yourself first!

## 🐛 Bug 1: Create Product (POST /products)

**Error Type**: Validation Logic Error

**Symptoms**: 
- Valid products are being rejected
- The error message says "Price and stock must be positive values" even when they ARE positive

**Hint**: 
- Look at line with the validation condition
- Think about what `||` (OR) means vs `&&` (AND)
- What should happen when price is GREATER than 0?
- Should we return an error when values are valid or invalid?

**Things to check**:
- Is the condition checking for valid or invalid data?
- Should it be `||` or `&&`?
- Should the comparison be `>` or `<=`?
- Is there any other validation missing?

---

## 🐛 Bug 2: Get All Products (GET /products)

**Error Type**: Method Name Error / API Misuse

**Symptoms**:
- Server crashes or returns error about undefined method
- Error message mentions "Finds" method

**Hint**:
- Check the GORM documentation
- What's the correct method name to retrieve all records?
- Look carefully at the method name - is there an extra letter?

**Things to check**:
- Is `Finds` a valid GORM method?
- What's the correct method name? (Hint: remove one letter)

---

## 🐛 Bug 3: Get Product by ID (GET /products/:id)

**Error Type**: Syntax Error / Typo

**Symptoms**:
- Compilation error
- Error message about undefined variable
- Error mentions "prodcut" is not defined

**Hint**:
- Read the error message - it tells you the exact variable name that's wrong
- Look at the return statement
- Compare the variable names used in the function
- This is a simple typo - look carefully at the spelling

**Things to check**:
- How is the variable declared at the top?
- How is it written in the return statement?
- Are they spelled the same way?

---

## 🐛 Bug 4: Update Product (PUT /products/:id)

**Error Type**: Logic Error

**Symptoms**:
- Update appears to succeed (returns 200 OK)
- But the product data doesn't actually change
- Old values persist after update

**Hint**:
- Follow the data flow carefully
- `updateData` contains the NEW data from the request
- `existingProduct` contains the OLD data from the database
- Which direction should the assignment go?
- Are we copying new → old or old → new?

**Things to check**:
- After binding, what data does `updateData` contain?
- What are we assigning to what?
- Should we be updating `existingProduct` with `updateData` or vice versa?
- Which product should we save to the database?

---

## 🐛 Bug 5: Delete Product (DELETE /products/:id)

**Error Type**: Type Mismatch

**Symptoms**:
- May or may not work depending on the ID
- Using wrong conversion function
- Product.ID is `uint` but we're converting to `float64`

**Hint**:
- Check what type `Product.ID` is (look at the struct definition)
- What type are we converting the string to?
- Should we use `ParseFloat` or `Atoi`/`ParseUint`?
- Actually, GORM can accept the string directly!

**Things to check**:
- What type is `Product.ID`? (uint)
- What type are we converting to? (float64)
- Do these types match?
- Can we just pass the string `idStr` directly to GORM?

---

## General Debugging Strategy

1. **Read the error message** - They usually tell you exactly what's wrong
2. **Check the line number** - Go to the line mentioned in the error
3. **Use print statements** - Add `fmt.Println()` to see variable values
4. **Check types** - Make sure you're using the right data types
5. **Test one at a time** - Fix and test each bug individually
6. **Read documentation** - Check GORM and Echo framework docs
7. **Think about the logic** - Does the code do what you think it does?

---

## Still Stuck?

If you're really stuck, check out the `SOLUTIONS.md` file for complete solutions with explanations. But try your best first - the learning comes from the struggle! 💪
