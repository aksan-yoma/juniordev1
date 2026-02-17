# Quick Start Guide 🚀

Get up and running with the Junior Dev Debug Challenge in just a few minutes!

## Step 1: Verify Go Installation

```bash
go version
```

You should see Go 1.21 or higher. If not, install Go from https://golang.org/dl/

## Step 2: Download Dependencies

```bash
cd /Users/aksan/Desktop/project/juniordev
go mod download
```

This will download Echo framework, GORM, and other dependencies.

## Step 3: Start the Server

```bash
go run main.go
```

You should see output like:
```
   ____    __
  / __/___/ /  ___
 / _// __/ _ \/ _ \
/___/\__/_//_/\___/ v4.11.4
High performance, minimalist Go web framework
https://echo.labstack.com
____________________________________O/_______
                                    O\
⇨ http server started on [::]:8080
```

## Step 4: Test the APIs

Open a new terminal window (keep the server running) and run:

```bash
chmod +x test_api.sh
./test_api.sh
```

Or test manually with cURL:

```bash
# Test CREATE (will fail due to bug)
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Product",
    "description": "A test product",
    "price": 99.99,
    "stock": 10
  }'
```

## Step 5: Observe the Errors

You should see errors for each endpoint. This is expected! Each endpoint has a bug.

## Step 6: Start Debugging!

1. Open `main.go` in your editor
2. Read the error messages carefully
3. Find and fix the bugs
4. Test again to verify your fixes

## Need Help?

- **Stuck?** Check `HINTS.md` for hints on each bug
- **Really stuck?** Check `SOLUTIONS.md` (but try to solve it yourself first!)
- **Want structured tests?** See `TEST_CASES.md`

## What to Expect

Each API endpoint has a different type of bug:

1. **POST /products** → Validation logic error
2. **GET /products** → Wrong method name
3. **GET /products/:id** → Typo/syntax error
4. **PUT /products/:id** → Logic error
5. **DELETE /products/:id** → Type mismatch

## Stopping the Server

Press `Ctrl+C` in the terminal where the server is running.

## Cleaning Up

To remove the database file:
```bash
rm products.db
```

To start fresh:
```bash
rm products.db
go run main.go
```

---

Good luck, and remember: **Every bug you fix makes you a better developer!** 💪
