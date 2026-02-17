# 🚀 Quick Start Guide - Clean Architecture Version

## Prerequisites

- Go 1.24+ installed
- Basic understanding of REST APIs
- Text editor or IDE (VS Code recommended)

## 📥 Installation

```bash
# 1. Navigate to project directory
cd /Users/aksan/Desktop/project/juniordev1

# 2. Install dependencies
go mod download

# 3. Verify installation
go build
```

## 🏃 Running the Application

### Method 1: Using Cobra CLI (Recommended)

```bash
# Start the server (default port 8080)
go run main.go serve

# Start on custom port
go run main.go serve --port 9090
go run main.go serve -p 9090

# Check version
go run main.go version

# See all commands
go run main.go --help
```

### Method 2: Build and Run

```bash
# Build the binary
go build -o juniordev

# Run the binary
./juniordev serve

# Or with custom port
./juniordev serve -p 9090
```

## 🧪 Testing the API

### Health Check

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

### Create a Product (Bug 1 - Validation Error)

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "description": "High-end gaming laptop",
    "price": 1200.00,
    "stock": 5
  }'
```

⚠️ **This will fail due to Bug 1!**

### Get All Products (Bug 2 - Query Error)

```bash
curl http://localhost:8080/api/v1/products
```

⚠️ **This will fail due to Bug 2!**

### Get Single Product (Bug 3 - Syntax Error)

```bash
curl http://localhost:8080/api/v1/products/1
```

⚠️ **This will fail due to Bug 3!**

### Update Product (Bug 4 - Logic Error)

```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Laptop",
    "description": "Updated description",
    "price": 1500.00,
    "stock": 10
  }'
```

⚠️ **This will appear to work but won't actually update!**

### Delete Product (Bug 5 - Type Mismatch)

```bash
curl -X DELETE http://localhost:8080/api/v1/products/1
```

⚠️ **This might work but has type conversion issues!**

## 🐛 Finding the Bugs

### Start Here:

1. **Read the Architecture**
   - Check `CLEAN_ARCHITECTURE.md`
   - Understand the layer structure

2. **Try Each Endpoint**
   - Use the test commands above
   - Note which ones fail

3. **Check Error Messages**
   - Compilation errors
   - Runtime errors
   - Logic errors

4. **Navigate the Layers**
   ```
   Delivery Layer (handlers) 
      ↓
   Use Case Layer (business logic)
      ↓
   Infrastructure Layer (database)
   ```

5. **Use Hints**
   - Check `HINTS.md` if stuck
   - Hints organized by bug number

## 📁 Key Files to Check

```
Bug 1: internal/usecase/product_usecase.go (CreateProduct)
Bug 2: internal/infrastructure/repository/product_repository_impl.go (FindAll)
Bug 3: internal/infrastructure/repository/product_repository_impl.go (FindByID)
Bug 4: internal/usecase/product_usecase.go (UpdateProduct)
Bug 5: internal/delivery/http/handler/product_handler.go (DeleteProduct)
```

## 🔧 Development Tips

### Enable Verbose Logging

Edit `pkg/config/config.go` or set environment variables:

```bash
# Set log level
export DATABASE_LOGLEVEL=4  # Info level
```

### Use Air for Hot Reload (Optional)

```bash
# Install Air
go install github.com/air-verse/air@latest

# Create .air.toml configuration
air init

# Run with hot reload
air
```

### VS Code Debug Configuration

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Launch Server",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}",
      "args": ["serve"],
      "env": {}
    }
  ]
}
```

## 📊 Project Structure Quick Reference

```
cmd/                    # CLI commands (Cobra)
internal/
  ├── domain/          # Business entities & interfaces
  ├── usecase/         # Business logic
  ├── infrastructure/  # Database & external services
  └── delivery/        # HTTP handlers & routes
pkg/                   # Public libraries
main.go                # Entry point
```

## 🎯 Your Mission

1. **Start the server**: `go run main.go serve`
2. **Test each endpoint** using the curl commands above
3. **Find all 5 bugs** by following errors and logic issues
4. **Fix the bugs** one by one
5. **Verify fixes** by retesting

## 📚 Next Steps

- Read `CLEAN_ARCHITECTURE.md` for architecture details
- Read `TEST_CASES.md` for comprehensive test scenarios
- Check `HINTS.md` when you're stuck
- Look at `SOLUTIONS.md` only after trying yourself!

## 🆘 Getting Help

If the server won't start:
1. Check `go.mod` - run `go mod tidy`
2. Ensure port 8080 is available
3. Check for compilation errors: `go build`

If you're stuck on a bug:
1. Read the error message carefully
2. Check `HINTS.md` for gradual hints
3. Trace the request through layers
4. Use `fmt.Println()` for debugging

Good luck! 🍀
