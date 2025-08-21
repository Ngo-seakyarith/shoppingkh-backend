# Telegram Mini App Backend

This is the Go backend for the Telegram Mini App, built with Gin and GORM.

## Project Structure

```
backend/
├── config/           # Database configuration
├── handlers/         # HTTP request handlers
├── middleware/       # Custom middleware (CORS implemented in routes)
├── models/           # Database models
├── routes/           # API route definitions
├── main.go           # Application entry point
├── go.mod            # Go modules file
├── go.sum            # Go modules checksums
└── .env.example      # Environment variables template
```

## Quick Start

1. **Set up environment variables**:
   ```bash
   cp .env.example .env
   # Edit .env with your PostgreSQL connection string
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Run the application**:
   ```bash
   go run main.go
   ```

4. **Build for production**:
   ```bash
   go build -o telegram-mini-app .
   ./telegram-mini-app
   ```

## Environment Variables

Set the following in your `.env` file:

```bash
# Primary method - PostgreSQL connection string
DATABASE_URL=postgres://postgres:password@localhost:5432/telegram_mini_app?sslmode=disable

# Server port
PORT=8080
```

## API Endpoints

The backend provides RESTful API endpoints for:

- **Users**: `/api/v1/users`
- **Stores**: `/api/v1/stores`
- **Products**: `/api/v1/products`
- **Orders**: `/api/v1/orders`
- **Cart**: `/api/v1/cart`

Health check available at: `/health`

## Database Schema

The application uses PostgreSQL with the schema defined in the main directory's `contact.sql` file.

## Features

- RESTful API with JSON responses
- CORS enabled for web integration
- GORM-based database operations
- Auto-migration of database schema
- Comprehensive error handling
- Clean separation of concerns