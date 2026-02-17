# 🐘 PostgreSQL Setup Guide

## Quick Start with Docker (Recommended)

### 1. Start PostgreSQL with Docker Compose

```bash
# Start PostgreSQL and pgAdmin
docker-compose up -d

# Check if containers are running
docker-compose ps

# View logs
docker-compose logs -f postgres
```

### 2. Verify Database Connection

```bash
# Test connection with psql (if you have it installed)
psql -h localhost -p 5432 -U postgres -d juniordev

# Or use Docker
docker exec -it juniordev_postgres psql -U postgres -d juniordev
```

### 3. Run the Application

```bash
# Make sure .env file exists (copy from .env.example)
cp .env.example .env

# Run the server
go run main.go serve
```

---

## Alternative: Local PostgreSQL Installation

### macOS

```bash
# Install with Homebrew
brew install postgresql@16

# Start PostgreSQL service
brew services start postgresql@16

# Create database
createdb juniordev

# Access database
psql juniordev
```

### Linux (Ubuntu/Debian)

```bash
# Install PostgreSQL
sudo apt update
sudo apt install postgresql postgresql-contrib

# Start service
sudo systemctl start postgresql
sudo systemctl enable postgresql

# Create database
sudo -u postgres createdb juniordev

# Access database
sudo -u postgres psql juniordev
```

### Windows

1. Download PostgreSQL from https://www.postgresql.org/download/windows/
2. Run the installer
3. Set password for postgres user
4. Use pgAdmin (included) or command line:

```bash
# Create database
createdb -U postgres juniordev

# Access database
psql -U postgres juniordev
```

---

## Environment Variables

### Setup .env file

```bash
# Copy example file
cp .env.example .env

# Edit with your values
nano .env  # or use your favorite editor
```

### .env Configuration

```bash
# Server settings
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database settings
DB_HOST=localhost          # Use 'postgres' if using Docker Compose
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=juniordev
DB_SSLMODE=disable        # Use 'require' in production
DB_LOGLEVEL=4             # 1=Silent, 2=Error, 3=Warn, 4=Info
```

---

## Docker Commands Cheat Sheet

```bash
# Start containers
docker-compose up -d

# Stop containers
docker-compose down

# View logs
docker-compose logs -f

# Restart containers
docker-compose restart

# Remove containers and volumes (⚠️ deletes all data)
docker-compose down -v

# Execute commands in container
docker exec -it juniordev_postgres psql -U postgres
```

---

## Database Management with pgAdmin

When using Docker Compose, pgAdmin is available at http://localhost:5050

**Login:**
- Email: admin@admin.com
- Password: admin

**Add Server:**
1. Right-click "Servers" → Register → Server
2. General Tab: Name = "Junior Dev DB"
3. Connection Tab:
   - Host: postgres
   - Port: 5432
   - Username: postgres
   - Password: postgres
   - Save Password: Yes

---

## Useful PostgreSQL Commands

```sql
-- List all databases
\l

-- Connect to database
\c juniordev

-- List all tables
\dt

-- Describe table structure
\d products

-- View all products
SELECT * FROM products;

-- Delete all products (for testing)
DELETE FROM products;

-- Drop and recreate table (reset)
DROP TABLE products;
-- Run app again to auto-migrate

-- Quit psql
\q
```

---

## Troubleshooting

### Connection Refused

```bash
# Check if PostgreSQL is running
docker ps  # for Docker
# or
brew services list  # for macOS Homebrew

# Check port availability
lsof -i :5432
# or
netstat -an | grep 5432
```

### Authentication Failed

```bash
# Check credentials in .env file
cat .env | grep DB_

# Reset Docker containers
docker-compose down
docker-compose up -d
```

### Database Does Not Exist

The application will auto-migrate and create tables, but the database must exist.

```bash
# Create database manually
docker exec -it juniordev_postgres createdb -U postgres juniordev

# Or with local PostgreSQL
createdb juniordev
```

### Port Already in Use

```bash
# Find what's using port 5432
lsof -i :5432

# Kill the process or change port in docker-compose.yml
# Change "5432:5432" to "5433:5432" for example
```

---

## Environment Variables Deep Dive

### Why use .env files?

1. **Security**: Keep sensitive data out of code
2. **Flexibility**: Easy to change settings per environment
3. **12-Factor App**: Industry best practice
4. **Team Collaboration**: Each developer has their own config

### How it works

1. Application reads `.env` file using Viper
2. Environment variables override .env values
3. Defaults are used if nothing is set

### Priority Order (highest to lowest)

1. Environment variables (export DB_HOST=...)
2. .env file values
3. Default values in config.go

### Example Usage

```bash
# Override just the port
SERVER_PORT=9090 go run main.go serve

# Override database
DB_HOST=production-db.example.com go run main.go serve

# Use different .env file
export ENV_FILE=.env.production
go run main.go serve
```

---

## Production Considerations

### Security Checklist

- ✅ Never commit .env to git
- ✅ Use strong passwords
- ✅ Enable SSL in production (DB_SSLMODE=require)
- ✅ Use environment variables in production (not .env file)
- ✅ Restrict database user permissions
- ✅ Use connection pooling
- ✅ Set appropriate log levels

### Connection String

The app builds PostgreSQL connection string (DSN) from env vars:

```
host=localhost user=postgres password=postgres dbname=juniordev port=5432 sslmode=disable
```

### Migration

GORM auto-migrates tables on startup. For production:
- Use proper migration tools (golang-migrate, etc.)
- Version control your migrations
- Test migrations in staging first

---

## Next Steps

1. ✅ Setup PostgreSQL (Docker or local)
2. ✅ Copy .env.example to .env
3. ✅ Configure database credentials
4. ✅ Run `go run main.go serve`
5. ✅ Start debugging the 5 bugs!

Happy Learning! 🎓
