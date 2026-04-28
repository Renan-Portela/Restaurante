# API Contracts: Restaurante Management System

## Dishes (Pratos)
- `GET /api/dishes`: List all dishes (supports `?q=searchterm`)
- `POST /api/dishes`: Create a new dish
- `GET /api/dishes/{id}`: Get dish details
- `PUT /api/dishes/{id}`: Update dish (requires confirmation flag)
- `DELETE /api/dishes/{id}`: Delete dish (requires confirmation flag)

## Customers (Clientes)
- `GET /api/customers`: List all customers (supports `?q=searchterm`)
- `POST /api/customers`: Create a new customer
- `GET /api/customers/{id}`: Get customer details (including order count)
- `PUT /api/customers/{id}`: Update customer
- `DELETE /api/customers/{id}`: Delete customer (blocked if orders exist)

## Orders (Pedidos)
- `POST /api/orders`: Create a new order
  - Request body: `{ "customer_id": 1, "items": [{ "dish_id": 1, "quantity": 2 }] }`
  - Logic: Validate availability, calculate total, increment customer `total_pedidos`.
- `GET /api/orders/{id}`: Get detailed invoice
- `GET /api/orders/history/{customer_id}`: Get customer's order history

## Reports
- `GET /api/reports/categories`: Dishes grouped by category
- `GET /api/reports/rankings`: Top-selling dishes and active customers
- `GET /api/reports/out-of-stock`: List of unavailable dishes
- `GET /api/reports/revenue?start=YYYY-MM-DD&end=YYYY-MM-DD`: Revenue calculation
