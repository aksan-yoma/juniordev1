# Project Structure & API Flow

## 📁 Project Structure

```
juniordev/
├── main.go              # Main application file (with bugs!)
├── go.mod               # Go module dependencies
├── products.db          # SQLite database (auto-created)
│
├── README.md            # Start here! Project overview
├── QUICKSTART.md        # Quick setup guide
├── TEST_CASES.md        # Test cases for each endpoint
├── HINTS.md             # Hints for each bug
├── SOLUTIONS.md         # Complete solutions (spoilers!)
├── INSTRUCTOR.md        # Guide for teachers
│
├── test_api.sh          # Automated test script
└── .gitignore           # Git ignore file
```

## 🔄 API Flow Diagram

```
┌─────────────────────────────────────────────────────────┐
│                    CLIENT (You!)                        │
│              (cURL, Postman, Browser)                   │
└────────────┬────────────────────────────────────────────┘
             │
             │ HTTP Requests
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│                   ECHO FRAMEWORK                        │
│                   (Port 8080)                           │
│                                                         │
│  ┌──────────────────────────────────────────────┐     │
│  │  Middleware Layer                             │     │
│  │  • Logger (logs requests)                     │     │
│  │  • Recover (catches panics)                   │     │
│  │  • CORS (cross-origin requests)               │     │
│  └──────────────────────────────────────────────┘     │
│                                                         │
│  ┌──────────────────────────────────────────────┐     │
│  │  Routes & Handlers                            │     │
│  │                                               │     │
│  │  POST   /products        → createProduct()    │     │
│  │  GET    /products        → getAllProducts()   │     │
│  │  GET    /products/:id    → getProduct()       │     │
│  │  PUT    /products/:id    → updateProduct()    │     │
│  │  DELETE /products/:id    → deleteProduct()    │     │
│  │                                               │     │
│  │  Each handler has a BUG! 🐛                  │     │
│  └──────────────────────────────────────────────┘     │
└─────────────┬───────────────────────────────────────────┘
              │
              │ Database Operations
              │
              ▼
┌─────────────────────────────────────────────────────────┐
│                    GORM (ORM)                           │
│              Database Abstraction Layer                 │
└─────────────┬───────────────────────────────────────────┘
              │
              │ SQL Queries
              │
              ▼
┌─────────────────────────────────────────────────────────┐
│                  SQLite Database                        │
│                   (products.db)                         │
│                                                         │
│  Table: products                                        │
│  ┌────┬─────────┬─────────────┬───────┬───────┐       │
│  │ ID │  Name   │ Description │ Price │ Stock │       │
│  ├────┼─────────┼─────────────┼───────┼───────┤       │
│  │ 1  │ Laptop  │ High-end... │ 1200  │  5    │       │
│  │ 2  │ Mouse   │ Wireless... │  25   │  50   │       │
│  └────┴─────────┴─────────────┴───────┴───────┘       │
└─────────────────────────────────────────────────────────┘
```

## 🔍 Request Flow Example

### Example: Creating a Product

```
1. Client sends POST request
   ↓
   POST /products
   Content-Type: application/json
   {
     "name": "Laptop",
     "price": 999.99,
     "stock": 10
   }

2. Echo Framework receives request
   ↓
   Routes to: createProduct() handler

3. Handler processes request
   ↓
   • Binds JSON to Product struct
   • Validates data (BUG HERE! 🐛)
   • Creates product in database

4. GORM executes database operation
   ↓
   INSERT INTO products (name, price, stock) 
   VALUES ('Laptop', 999.99, 10)

5. Returns response to client
   ↓
   HTTP 201 Created
   {
     "id": 1,
     "name": "Laptop",
     "price": 999.99,
     "stock": 10
   }
```

## 🐛 Bug Locations Map

```go
main.go
│
├── createProduct()      ← 🐛 Bug 1: Validation Logic Error
│   └── Lines ~73-77
│
├── getAllProducts()     ← 🐛 Bug 2: Query/Database Error
│   └── Line ~91
│
├── getProduct()         ← 🐛 Bug 3: Syntax Error (Typo)
│   └── Line ~116
│
├── updateProduct()      ← 🐛 Bug 4: Logic Error
│   └── Lines ~149-152
│
└── deleteProduct()      ← 🐛 Bug 5: Type Mismatch
    └── Lines ~165-171
```

## 📊 Data Model

```
Product
├── ID          : uint     (Primary Key, Auto-increment)
├── Name        : string   (Required, Not Null)
├── Description : string   (Optional)
├── Price       : float64  (Required, Should be > 0)
└── Stock       : int      (Required, Should be > 0)
```

## 🎯 Debugging Workflow

```
1. Run the server
   $ go run main.go

2. Test an endpoint
   $ curl -X GET http://localhost:8080/products

3. Observe the error
   • Read error message
   • Check server logs
   • Identify which endpoint failed

4. Find the bug
   • Open main.go
   • Navigate to the handler function
   • Read the code carefully

5. Fix the bug
   • Modify the code
   • Save the file

6. Restart & test
   • Stop server (Ctrl+C)
   • Start again (go run main.go)
   • Test the endpoint again

7. Verify the fix
   • Does it work now?
   • Are there any new errors?
   • Test edge cases

8. Move to next bug
   Repeat steps 2-7 for each endpoint!
```

## 🧪 Testing Flow

```
┌─────────────────┐
│  Run Server     │
│  go run main.go │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Test Script    │
│  ./test_api.sh  │
└────────┬────────┘
         │
         ├─── POST /products      ❌ Bug 1
         ├─── GET /products       ❌ Bug 2
         ├─── GET /products/1     ❌ Bug 3
         ├─── PUT /products/1     ❌ Bug 4
         └─── DELETE /products/1  ❌ Bug 5
         
         (After fixing all bugs)
         
         ├─── POST /products      ✅ Works!
         ├─── GET /products       ✅ Works!
         ├─── GET /products/1     ✅ Works!
         ├─── PUT /products/1     ✅ Works!
         └─── DELETE /products/1  ✅ Works!
```

## 📝 Key Technologies

| Technology | Purpose | Documentation |
|------------|---------|---------------|
| **Go (Golang)** | Programming language | https://golang.org/doc/ |
| **Echo** | Web framework | https://echo.labstack.com/guide/ |
| **GORM** | ORM (Database) | https://gorm.io/docs/ |
| **SQLite** | Database | https://sqlite.org/docs.html |

## 🎓 Learning Path

```
Start Here
   │
   ├─ 1. Read README.md
   ├─ 2. Follow QUICKSTART.md
   ├─ 3. Run & test the API
   ├─ 4. Observe errors
   │
   ▼
Debug Phase
   │
   ├─ Try to fix bugs yourself
   ├─ Use HINTS.md if stuck
   ├─ Check TEST_CASES.md
   │
   ▼
Verify Phase
   │
   ├─ Test each fix
   ├─ Ensure all endpoints work
   │
   ▼
Learn Phase
   │
   ├─ Compare with SOLUTIONS.md
   ├─ Understand why bugs happened
   ├─ Document what you learned
   │
   ▼
Success! 🎉
```

---

Remember: The goal isn't to avoid bugs, but to **learn how to find and fix them!** 🚀
