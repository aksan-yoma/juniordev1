# Instructor Guide 👨‍🏫

## Project Overview

This is an educational debugging project designed for junior developers and students to practice debugging skills. It contains a REST API with **5 intentional bugs**, each representing common errors that developers encounter.

## Bug Summary

| Endpoint | HTTP Method | Bug Type | Difficulty | Learning Objective |
|----------|-------------|----------|------------|-------------------|
| `/products` | POST | Validation Logic Error | ⭐⭐ | Understanding boolean logic and validation |
| `/products` | GET | API Method Error | ⭐ | Reading documentation and fixing typos |
| `/products/:id` | GET | Syntax Error (Typo) | ⭐ | Attention to detail and variable naming |
| `/products/:id` | PUT | Logic Error | ⭐⭐⭐ | Data flow and assignment direction |
| `/products/:id` | DELETE | Type Mismatch | ⭐⭐ | Type safety and conversions |

## Detailed Bug Explanations

### Bug 1: POST /products - Validation Logic Error

**Location**: `createProduct` function, lines ~73-77

**The Bug**:
```go
if product.Price > 0 || product.Stock > 0 {
    return c.JSON(http.StatusBadRequest, ...)
}
```

**Problems**:
1. Logic is inverted - returns error when values ARE valid
2. Should use `<=` instead of `>`
3. Missing name validation

**What Students Learn**:
- Boolean operators (`||` vs `&&`)
- Validation logic flow
- Edge cases in validation

---

### Bug 2: GET /products - Query/Database Error

**Location**: `getAllProducts` function, line ~91

**The Bug**:
```go
result := db.Finds(&products)  // "Finds" doesn't exist
```

**Problem**: GORM method is `Find()`, not `Finds()` - extra 's'

**What Students Learn**:
- Reading API documentation
- Framework method names
- Error message interpretation

---

### Bug 3: GET /products/:id - Syntax Error

**Location**: `getProduct` function, line ~116

**The Bug**:
```go
return c.JSON(http.StatusOK, prodcut)  // Typo: "prodcut" vs "product"
```

**Problem**: Variable name typo

**What Students Learn**:
- Attention to detail
- Reading compiler errors
- Variable naming consistency

---

### Bug 4: PUT /products/:id - Logic Error

**Location**: `updateProduct` function, lines ~149-152

**The Bug**:
```go
// Copying OLD data over NEW data (backwards!)
updateData.Name = existingProduct.Name
updateData.Description = existingProduct.Description
updateData.Price = existingProduct.Price
updateData.Stock = existingProduct.Stock
```

**Problem**: Assignment direction is reversed - overwrites new data with old

**What Students Learn**:
- Data flow analysis
- Assignment direction
- Understanding variable roles
- Logic errors (harder to spot than syntax errors)

---

### Bug 5: DELETE /products/:id - Type Mismatch

**Location**: `deleteProduct` function, lines ~165-171

**The Bug**:
```go
id, err := strconv.ParseFloat(idStr, 64)  // Converting to float64
// ...
result := db.First(&product, id)  // But Product.ID is uint
```

**Problem**: Converting string to float64 when ID is uint

**What Students Learn**:
- Type awareness
- Type conversions
- Proper use of conversion functions
- GORM can handle string directly

---

## Teaching Progression

### Recommended Order for Students:

1. **Bug 2 (GET all)** - Easiest, builds confidence
2. **Bug 3 (GET by ID)** - Simple typo, teaches attention to detail
3. **Bug 5 (DELETE)** - Type awareness
4. **Bug 1 (POST)** - Logic and validation
5. **Bug 4 (PUT)** - Most challenging, requires careful analysis

## Difficulty Levels

- **Beginner**: Bugs 2, 3
- **Intermediate**: Bugs 1, 5
- **Advanced**: Bug 4

## Assessment Criteria

### Students should be able to:

✅ Read and interpret error messages  
✅ Use debugging tools (print statements, logs)  
✅ Check documentation when unsure  
✅ Understand data flow in code  
✅ Test their fixes properly  
✅ Explain what was wrong and why their fix works

## Classroom Usage

### Workshop Format (90 minutes):

1. **Introduction (10 min)**: Explain the project and objectives
2. **Setup (10 min)**: Students set up the project locally
3. **Individual Work (40 min)**: Students debug on their own
4. **Pair Programming (20 min)**: Students help each other
5. **Discussion (10 min)**: Review each bug as a class

### Homework Format:

- Assign as take-home project
- Students document their debugging process
- Require explanation of each fix
- Ask students to add one more feature (optional)

## Extension Activities

### For Advanced Students:

1. **Add More Validation**: Add more validation rules (e.g., max price, min stock)
2. **Add Pagination**: Implement pagination for GET all products
3. **Add Search**: Implement search functionality
4. **Add Tests**: Write unit tests for each endpoint
5. **Add Authentication**: Add JWT authentication
6. **Switch Database**: Change from SQLite to PostgreSQL

### Additional Challenges:

- Find and fix all bugs without looking at hints
- Write documentation for each fix
- Refactor code for better structure
- Add error handling for edge cases
- Implement soft delete instead of hard delete

## Common Student Mistakes

### When Debugging Bug 1:
- Might fix the operator but miss the comparison direction
- Might forget to add name validation

### When Debugging Bug 4:
- Might think the bug is in the binding or saving
- Might not trace the data flow carefully

### When Debugging Bug 5:
- Might not recognize it's a type issue
- Might try complex solutions when simple one works

## Hints for Instructors

### If Students Are Stuck:

1. **Ask guiding questions**:
   - "What does this error message tell you?"
   - "What type is this variable supposed to be?"
   - "What happens to the data at each step?"

2. **Encourage debugging techniques**:
   - Add print statements
   - Check variable values
   - Read documentation
   - Test one thing at a time

3. **Don't give direct answers**: Guide them to discover the solution

## Grading Rubric (if graded)

| Criteria | Points |
|----------|--------|
| All bugs fixed correctly | 50% |
| Code compiles and runs | 20% |
| All endpoints work as expected | 15% |
| Documentation of debugging process | 10% |
| Code quality after fixes | 5% |

## Files Overview

- `main.go` - Main application with bugs
- `README.md` - Project overview and instructions
- `QUICKSTART.md` - Quick setup guide
- `HINTS.md` - Gradual hints for each bug
- `SOLUTIONS.md` - Complete solutions with explanations
- `TEST_CASES.md` - Comprehensive test cases
- `test_api.sh` - Automated test script
- `INSTRUCTOR.md` - This file

## Success Metrics

Students successfully completed the challenge if they:
- ✅ Fixed all 5 bugs
- ✅ All endpoints work correctly
- ✅ Can explain what each bug was
- ✅ Can test the APIs successfully

## Feedback Loop

Encourage students to:
- Document their debugging process
- Share what they learned
- Explain which bug was hardest
- Suggest improvements to the project

---

**Note for Instructors**: Feel free to modify the bugs or add new ones to suit your teaching objectives. The goal is to create realistic debugging scenarios that students will encounter in real-world development.
