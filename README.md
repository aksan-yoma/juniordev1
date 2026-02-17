# Junior Developer Debug Challenge 🐛

Welcome to the Junior Developer Debug Challenge! This is a production-grade REST API with **intentional bugs** designed to help you practice real-world debugging skills.

## Overview

This is a Product CRUD API built with:
- **Go** (Golang) - Modern, efficient programming language
- **Clean Architecture** - Industry-standard project structure
- **Cobra CLI** - Professional command-line interface
- **Echo Framework** - High-performance web framework
- **GORM** - Feature-rich ORM for database operations
- **PostgreSQL** - Production-ready relational database
- **Viper** - Configuration management with .env support

## 🏗️ Architecture

This project follows **Clean Architecture** principles:

```
┌─────────────────────────────────────┐
│      Delivery Layer (HTTP)          │  ← Bug 5
├─────────────────────────────────────┤
│      Use Case Layer (Business)      │  ← Bugs 1, 4
├─────────────────────────────────────┤
│      Domain Layer (Core)            │
├─────────────────────────────────────┤
│      Infrastructure (Database)      │  ← Bugs 2, 3
└─────────────────────────────────────┘
```

**Why Clean Architecture?**
- Separation of concerns
- Easy to test and maintain
- Real-world production structure
- Industry best practice

Read more: `CLEAN_ARCHITECTURE.md`

## The Challenge

There are **5 bugs** spread across different architectural layers! 🐛

Each bug represents a common error type you'll encounter:

1. **POST /api/v1/products** - Validation Logic Error (⭐⭐)
2. **GET /api/v1/products** - Database Query Error (⭐)
3. **GET /api/v1/products/:id** - Syntax Error (⭐)
4. **PUT /api/v1/products/:id** - Business Logic Error (⭐⭐⭐)
5. **DELETE /api/v1/products/:id** - Type Mismatch Error (⭐⭐)

## 🚀 Quick Start

### Prerequisites
- Go 1.24+ installed
- PostgreSQL database (or Docker)
- Basic understanding of REST APIs

### Setup

#### Option 1: Docker (Recommended)

```bash
# 1. Start PostgreSQL with Docker Compose
docker-compose up -d

# 2. Copy environment variables
cp .env.example .env

# 3. Run the application
go run main.go serve
```

#### Option 2: Local PostgreSQL

```bash
# 1. Install and start PostgreSQL
# See DATABASE_SETUP.md for detailed instructions

# 2. Create database
createdb juniordev

# 3. Copy and configure environment
cp .env.example .env
# Edit .env with your database credentials

# 4. Run the application
go run main.go serve
```

### Verify Installation

```bash
# Check health
curl http://localhost:8080/health

# Should return: {"status":"ok"}
```

## 🎯 Your Mission

1. ✅ Setup PostgreSQL (Docker or local)
2. ✅ Configure `.env` file
3. ✅ Run the server: `go run main.go serve`
4. ✅ Test each endpoint
5. ✅ Find and fix all 5 bugs
6. ✅ Learn Clean Architecture patterns

## 📚 Documentation

- **QUICKSTART_CLEAN.md** - Quick setup guide
- **CLEAN_ARCHITECTURE.md** - Architecture explanation
- **DATABASE_SETUP.md** - PostgreSQL setup guide
- **HINTS.md** - Gradual hints for each bug
- **SOLUTIONS.md** - Complete solutions (use as last resort!)
- **TEST_CASES.md** - Comprehensive test scenarios

## 🧪 API Endpoints

All endpoints use the `/api/v1` prefix:

### 1. Create Product
```bash
POST http://localhost:8080/api/v1/products
Content-Type: application/json

{
  "name": "Laptop",
  "description": "High-performance laptop",
  "price": 999.99,
  "stock": 10
}
```

### 2. Get All Products
```bash
GET http://localhost:8080/api/v1/products
```

### 3. Get Product by ID
```bash
GET http://localhost:8080/api/v1/products/1
```

### 4. Update Product
```bash
PUT http://localhost:8080/api/v1/products/1
Content-Type: application/json

{
  "name": "Updated Laptop",
  "description": "Updated description",
  "price": 1299.99,
  "stock": 5
}
```

### 5. Delete Product
```bash
DELETE http://localhost:8080/api/v1/products/1
```

## 🧪 Testing

Use the automated test script:

```bash
# Make sure server is running first
go run main.go serve

# In another terminal, run tests
chmod +x test_api_clean.sh
./test_api_clean.sh
```

## 🐞 Debugging Tips

- **Read error messages carefully** - They tell you exactly what's wrong
- **Navigate the layers** - Follow the request through the architecture
- **Use print statements** - Add `fmt.Println()` to trace values
- **Check types** - Ensure variables match expected types
- **Test incrementally** - Fix one bug at a time
- **Use the debugger** - Set breakpoints in VS Code
- **Review interfaces** - Check implementations match contracts

## 📖 Learning Objectives

By completing this challenge, you'll learn:

### Technical Skills
- ✅ Clean Architecture patterns
- ✅ Dependency injection
- ✅ Interface-based design
- ✅ Database operations with GORM
- ✅ REST API development
- ✅ Environment variable configuration
- ✅ PostgreSQL database setup

### Debugging Skills
- ✅ Reading compiler errors
- ✅ Finding validation bugs
- ✅ Fixing database query issues
- ✅ Identifying syntax errors
- ✅ Resolving logic errors
- ✅ Handling type mismatches
- ✅ Tracing code execution

### Professional Skills
- ✅ Working with production-grade code
- ✅ Understanding large project structures
- ✅ Following coding best practices
- ✅ Using CLI tools (Cobra)
- ✅ Managing configurations

## 🛠️ CLI Commands

This project uses Cobra for a professional CLI:

```bash
# Start server
go run main.go serve

# Start on custom port
go run main.go serve --port 9090
go run main.go serve -p 9090

# Check version
go run main.go version

# See all commands
go run main.go --help
```

## 🌟 Project Structure

```
juniordev1/
├── cmd/                    # CLI commands (Cobra)
│   ├── root.go
│   ├── serve.go
│   └── version.go
├── internal/               # Private application code
│   ├── domain/            # Business logic & entities
│   ├── usecase/           # Application logic
│   ├── infrastructure/    # Database & external services
│   └── delivery/          # HTTP handlers & routes
├── pkg/                    # Public libraries
│   └── config/            # Configuration management
├── .env.example           # Environment variables template
├── docker-compose.yml     # Docker setup
└── main.go                # Application entry point
```

## 🔐 Environment Variables

The app uses `.env` file for configuration:

```bash
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database (PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=juniordev
DB_SSLMODE=disable
DB_LOGLEVEL=4
```

**Security Note**: Never commit `.env` to git! It's in `.gitignore`.

## 🐳 Docker Support

Start PostgreSQL with one command:

```bash
# Start database
docker-compose up -d

# View logs
docker-compose logs -f

# Stop database
docker-compose down
```

Includes pgAdmin at http://localhost:5050 for database management.

## 🆘 Troubleshooting

### Server won't start
- Check PostgreSQL is running: `docker ps` or `pg_isready`
- Verify `.env` file exists and has correct values
- Check port 8080 is available: `lsof -i :8080`

### Database connection failed
- Ensure PostgreSQL is running
- Check credentials in `.env`
- Verify database exists: `psql -l`

### Compilation errors
- Run `go mod tidy`
- Check Go version: `go version` (need 1.24+)

See `DATABASE_SETUP.md` for detailed troubleshooting.

## 📦 Dependencies

- github.com/labstack/echo/v4 - Web framework
- github.com/spf13/cobra - CLI framework
- github.com/spf13/viper - Configuration management
- gorm.io/gorm - ORM
- gorm.io/driver/postgres - PostgreSQL driver

## 🎓 Additional Resources

- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go by Example](https://gobyexample.com/)
- [GORM Documentation](https://gorm.io/)
- [Echo Guide](https://echo.labstack.com/guide)
- [12-Factor App](https://12factor.net/)

## 🤝 Contributing

This is an educational project. Feel free to:
- Add more bugs
- Create new test cases
- Improve documentation
- Add more architectural layers

## 📄 License

MIT License - Feel free to use for learning and teaching!

---

**Good luck debugging!** 🍀

Remember: Real developers spend most of their time debugging. This is your practice ground!

## Hints

If you get stuck, here are the error categories for each endpoint:
1. POST - Look at the validation logic
2. GET (all) - Check the database query structure
3. GET (by ID) - Look for typos in the code
4. PUT - Examine the update logic carefully
5. DELETE - Check data types in the parameter handling

Good luck, and happy debugging! 🚀

---

**Remember**: Making mistakes is part of learning. Every bug you fix makes you a better developer!
