# 🏗️ Clean Architecture Structure

## Project Structure

```
juniordev1/
├── cmd/                                    # Application entry points
│   ├── root.go                            # Root Cobra command
│   ├── serve.go                           # HTTP server command
│   └── version.go                         # Version command
│
├── internal/                              # Private application code
│   ├── domain/                           # Domain Layer (Business Logic)
│   │   ├── entity/                       # Business entities
│   │   │   ├── product.go               # Product entity (Bug 1 location)
│   │   │   └── errors.go                # Domain errors
│   │   └── repository/                   # Repository interfaces (ports)
│   │       └── product_repository.go    # Product repository interface
│   │
│   ├── usecase/                          # Use Case Layer (Application Logic)
│   │   └── product_usecase.go           # Product business logic (Bugs 1, 4)
│   │
│   ├── infrastructure/                   # Infrastructure Layer
│   │   ├── database/                    # Database connection
│   │   │   └── database.go
│   │   └── repository/                   # Repository implementations
│   │       └── product_repository_impl.go  # GORM implementation (Bugs 2, 3)
│   │
│   └── delivery/                         # Delivery Layer (Presentation)
│       └── http/
│           ├── handler/                  # HTTP handlers
│           │   └── product_handler.go   # Product API handlers (Bug 5)
│           └── router/                   # Route configuration
│               └── router.go
│
├── pkg/                                   # Public libraries
│   └── config/                           # Configuration management
│       └── config.go
│
├── main.go                               # Application entry point
├── go.mod                                # Go module file
├── go.sum                                # Dependency checksums
├── products.db                           # SQLite database (auto-created)
│
└── Documentation/
    ├── README.md
    ├── ARCHITECTURE.md                   # This file
    ├── QUICKSTART.md
    ├── HINTS.md
    ├── SOLUTIONS.md
    └── TEST_CASES.md
```

## 🎯 Clean Architecture Layers

### 1. Domain Layer (Innermost - No Dependencies)
**Location**: `internal/domain/`

The core business logic. This layer has NO dependencies on other layers.

```
┌─────────────────────────────────────┐
│       DOMAIN LAYER                  │
│  • Entities (Product)               │
│  • Repository Interfaces (Ports)    │
│  • Business Rules                   │
│  • Domain Errors                    │
│                                     │
│  Dependencies: NONE ✅              │
└─────────────────────────────────────┘
```

**Files:**
- `entity/product.go` - Product entity with validation
- `entity/errors.go` - Domain-specific errors
- `repository/product_repository.go` - Repository interface (port)

### 2. Use Case Layer (Application Logic)
**Location**: `internal/usecase/`

Orchestrates data flow between domain and infrastructure.

```
┌─────────────────────────────────────┐
│      USE CASE LAYER                 │
│  • Product Use Cases                │
│  • Business Workflows               │
│  • Orchestration Logic              │
│                                     │
│  Dependencies: Domain Only ✅       │
└─────────────────────────────────────┘
```

**Files:**
- `product_usecase.go` - Product business operations

### 3. Infrastructure Layer (External Tools)
**Location**: `internal/infrastructure/`

Implements interfaces defined by domain layer.

```
┌─────────────────────────────────────┐
│   INFRASTRUCTURE LAYER              │
│  • Database (GORM + SQLite)         │
│  • Repository Implementations       │
│  • External Services                │
│                                     │
│  Dependencies: Domain ✅            │
└─────────────────────────────────────┘
```

**Files:**
- `database/database.go` - Database connection
- `repository/product_repository_impl.go` - GORM implementation

### 4. Delivery Layer (Presentation)
**Location**: `internal/delivery/http/`

Handles HTTP requests and responses.

```
┌─────────────────────────────────────┐
│      DELIVERY LAYER                 │
│  • HTTP Handlers                    │
│  • REST API Routes                  │
│  • Request/Response DTOs            │
│                                     │
│  Dependencies: Use Case ✅          │
└─────────────────────────────────────┘
```

**Files:**
- `handler/product_handler.go` - HTTP request handlers
- `router/router.go` - Route configuration

## 🔄 Dependency Flow

```
┌──────────────────────────────────────────────────────────────┐
│                      CLEAN ARCHITECTURE                      │
│                                                              │
│  ┌────────────┐      ┌────────────┐      ┌────────────┐   │
│  │  Delivery  │──────│  Use Case  │──────│   Domain   │   │
│  │   Layer    │      │   Layer    │      │   Layer    │   │
│  └────────────┘      └────────────┘      └────────────┘   │
│         │                   │                    ▲         │
│         │                   │                    │         │
│         ▼                   ▼                    │         │
│  ┌────────────────────────────────┐             │         │
│  │   Infrastructure Layer         │─────────────┘         │
│  │   (implements interfaces)      │                       │
│  └────────────────────────────────┘                       │
│                                                              │
│  Dependency Direction: Inward ──────────────────────────▶  │
└──────────────────────────────────────────────────────────────┘
```

## 🐛 Bug Locations by Layer

### Bug 1: Validation Logic Error ⭐⭐
- **Layer**: Use Case Layer
- **File**: `internal/usecase/product_usecase.go`
- **Function**: `CreateProduct()`
- **Type**: Business logic error

### Bug 2: Database Query Error ⭐
- **Layer**: Infrastructure Layer  
- **File**: `internal/infrastructure/repository/product_repository_impl.go`
- **Function**: `FindAll()`
- **Type**: API method typo

### Bug 3: Syntax Error ⭐
- **Layer**: Infrastructure Layer
- **File**: `internal/infrastructure/repository/product_repository_impl.go`
- **Function**: `FindByID()`
- **Type**: Variable name typo

### Bug 4: Logic Error ⭐⭐⭐
- **Layer**: Use Case Layer
- **File**: `internal/usecase/product_usecase.go`
- **Function**: `UpdateProduct()`
- **Type**: Data flow error

### Bug 5: Type Mismatch ⭐⭐
- **Layer**: Delivery Layer
- **File**: `internal/delivery/http/handler/product_handler.go`
- **Function**: `DeleteProduct()`
- **Type**: Type conversion error

## 🚀 Request Flow Example

Let's trace a request through all layers:

```
1. CLIENT REQUEST
   POST /api/v1/products
   {
     "name": "Laptop",
     "price": 999.99,
     "stock": 10
   }
   
2. DELIVERY LAYER (HTTP Handler)
   ┌─────────────────────────────────────┐
   │ handler/product_handler.go          │
   │ CreateProduct()                     │
   │  • Binds JSON to Product entity     │
   │  • Calls use case                   │
   └─────────────────────────────────────┘
                  │
                  ▼
3. USE CASE LAYER
   ┌─────────────────────────────────────┐
   │ usecase/product_usecase.go          │
   │ CreateProduct()                     │
   │  • Validates business rules (BUG 1) │
   │  • Calls repository interface       │
   └─────────────────────────────────────┘
                  │
                  ▼
4. DOMAIN LAYER
   ┌─────────────────────────────────────┐
   │ repository/product_repository.go    │
   │ Interface: Create()                 │
   │  • Defines contract                 │
   └─────────────────────────────────────┘
                  │
                  ▼
5. INFRASTRUCTURE LAYER
   ┌─────────────────────────────────────┐
   │ repository/product_repository_impl  │
   │ Create()                            │
   │  • Executes GORM query              │
   │  • Saves to SQLite                  │
   └─────────────────────────────────────┘
                  │
                  ▼
6. DATABASE
   ┌─────────────────────────────────────┐
   │ SQLite (products.db)                │
   │ INSERT INTO products...             │
   └─────────────────────────────────────┘
```

## 💡 Why Clean Architecture?

### Benefits for Junior Developers:

1. **Separation of Concerns**
   - Each layer has one responsibility
   - Easy to understand and test

2. **Dependency Inversion**
   - Domain layer is independent
   - Infrastructure depends on domain (not vice versa)

3. **Testability**
   - Mock repository interface for testing
   - Test business logic without database

4. **Real-world Experience**
   - Production-grade structure
   - Industry best practices

5. **Maintainability**
   - Easy to swap databases
   - Easy to add new features
   - Easy to find bugs!

## 🔍 Debugging in Clean Architecture

### Strategy 1: Layer-by-Layer
```
1. Check Delivery Layer (HTTP handlers)
   → Is the request parsed correctly?
   
2. Check Use Case Layer
   → Is business logic correct?
   
3. Check Infrastructure Layer
   → Is database query correct?
```

### Strategy 2: Follow the Interface
```
1. Start at repository interface
   → What should it do?
   
2. Check implementation
   → Does it match the contract?
```

### Strategy 3: Test Isolation
```
1. Test each layer independently
2. Use interfaces to mock dependencies
3. Verify layer boundaries
```

## 🎓 Learning Objectives

By working with this structure, juniors will learn:

- ✅ Clean Architecture principles
- ✅ Dependency injection
- ✅ Interface-based design
- ✅ Separation of concerns
- ✅ Layer responsibilities
- ✅ How to navigate large projects
- ✅ Production-grade Go structure
- ✅ SOLID principles in practice

## 📚 Additional Resources

- [The Clean Architecture (Uncle Bob)](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
- [Go Project Layout](https://github.com/golang-standards/project-layout)
