# Research: Restaurante Management System

## Decision: Go Backend Framework
- **Decision**: Use `go-chi/chi` for routing.
- **Rationale**: Minimalist, fast, and 100% compatible with `net/http`. It provides enough structure for RESTful routes without the bloat of larger frameworks like Gin or Echo, aligning with the "clean and modular" principle.
- **Alternatives considered**: `net/http` (stdlib only), `Gin`. `net/http` is great but `chi` makes URL parameter parsing (e.g., `/orders/{id}`) much cleaner.

## Decision: SQLite Driver
- **Decision**: `mattn/go-sqlite3`.
- **Rationale**: The industry standard for SQLite in Go. Requires CGO but is highly reliable and feature-complete.
- **Alternatives considered**: `modernc.org/sqlite` (pure Go). While pure Go is nice for cross-compilation, `mattn` is more widely battle-tested for concurrent read/write patterns.

## Decision: Frontend State Management
- **Decision**: Vanilla JavaScript with a simple custom Pub/Sub or State object.
- **Rationale**: Since we are avoiding heavy libraries, a simple `State` object that components can subscribe to will keep the SPA responsive without the weight of Redux or Vue.
- **Alternatives considered**: Redux, Vue. Rejected per constitution constraints.

## Decision: Database Connection Strategy
- **Decision**: Use a single connection pool with `SetMaxOpenConns(1)` for writes and WAL mode for reads.
- **Rationale**: SQLite handles concurrency best when one connection handles writes to avoid "database is locked" errors. WAL (Write-Ahead Logging) mode allows multiple readers alongside one writer.
- **Alternatives considered**: Multiple connection pools (risk of locking).
