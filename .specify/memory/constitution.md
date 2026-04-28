<!--
Sync Impact Report:
- Version change: [NEW] -> 1.0.0
- List of modified principles:
    - [PRINCIPLE_1_NAME] -> I. Language & Architecture
    - [PRINCIPLE_2_NAME] -> II. Data Management (SQLite)
    - [PRINCIPLE_3_NAME] -> III. RESTful API & Business Logic
    - [PRINCIPLE_4_NAME] -> IV. Interactive & Secure Frontend
    - [PRINCIPLE_5_NAME] -> V. Reporting & Insights
- Added sections: Security & Integrity, Performance & Clean Code
- Removed sections: None
- Templates requiring updates:
    - .specify/templates/plan-template.md (✅ updated)
    - .specify/templates/spec-template.md (✅ updated)
    - .specify/templates/tasks-template.md (✅ updated)
- Follow-up TODOs: None
-->

# Restaurante Management System Constitution

## Core Principles

### I. Language & Architecture
Backend must be implemented in Go (Golang). Frontend must be a Single Page Application (SPA) or static pages using Vanilla HTML5, CSS3, and ES6+ JavaScript. No heavy external libraries. Code must be clean and modular.

### II. Data Management (SQLite)
SQLite must be used as the primary database. Backend must handle connections efficiently. Schema must include tables for Pratos (Dishes), Clientes (Customers), and Pedidos (Orders) with specific fields and relationships as defined in requirements. SQL injection prevention is mandatory.

### III. RESTful API & Business Logic
Implement REST routes for CRUD operations for Dishes and Customers. Business logic must include: availability check before ordering, automatic order counter increment for customers, detailed invoice generation, and revenue calculation over defined intervals.

### IV. Interactive & Secure Frontend
Frontend must be responsive and intuitive. It must include a Dashboard, dynamic search tables, and validated forms. Confirmation prompts are mandatory before any delete or update actions to ensure data integrity and prevent accidental loss.

### V. Reporting & Insights
System must provide specific reports: categorized dish lists, ranking of best-selling dishes and active customers, per-customer order history, and out-of-stock reports. Reports should be easily accessible via the Dashboard.

## Security & Integrity

Backend must validate all inputs. Frontend must provide immediate feedback on validation errors. Destructive actions (delete/update) MUST be gated by user confirmation dialogs. SQLite access must use parameterized queries to prevent SQL injection.

## Performance & Clean Code

Codebase must follow a modular structure. Backend must manage SQLite connections efficiently to prevent database locks or leaks. Frontend must avoid heavy frameworks, prioritizing performance and maintainability through vanilla web technologies.

## Governance

All development activities must align with these principles. The constitution is the foundational document for the project. Any deviations must be justified and documented. Amendments to this constitution require a version bump and updates to all dependent artifacts.

**Version**: 1.0.0 | **Ratified**: 2026-04-27 | **Last Amended**: 2026-04-27
