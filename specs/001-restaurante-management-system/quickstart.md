# Quickstart: Restaurante Management System

## Prerequisites
- Go 1.21+
- SQLite3
- Modern Web Browser (Chrome/Firefox/Edge)

## Local Development

### 1. Backend Setup
```bash
cd backend
go mod tidy
go run cmd/server/main.go
```
The server will start on `http://localhost:8080`.

### 2. Frontend Setup
The frontend is a static SPA. You can serve it using any local server, for example:
```bash
cd frontend
python3 -m http.server 3000
```
Open `http://localhost:3000` in your browser.

## Database
The system automatically creates a `restaurant.db` SQLite file in the `backend/` directory on the first run.

## API Documentation
Refer to `specs/001-restaurante-management-system/contracts/api.md` for the full list of available endpoints.
