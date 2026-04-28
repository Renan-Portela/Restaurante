# Tasks: Restaurante Management System

**Input**: Design documents from `/specs/001-restaurante-management-system/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x]
 T001 [P] Create backend and frontend directory structure per implementation plan
- [x]
 T002 Initialize Go project with `go mod init restaurante` in backend/
- [x]
 T003 [P] Create basic `index.html` with navigation placeholder in frontend/
- [x]
 T004 [P] Create empty `styles.css` in frontend/css/ and `app.js` in frontend/js/

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

- [x]
 T005 Implement SQLite connection manager with WAL mode in backend/internal/database/db.go
- [x]
 T006 Create database migration script for `pratos`, `clientes`, `pedidos`, and `pedido_itens` tables
- [x]
 T007 [P] Implement base Chi router and server startup in backend/cmd/server/main.go
- [x]
 T008 [P] Define Go structs for all entities in backend/internal/models/
- [x]
 T009 Create reusable Fetch API wrapper in frontend/js/api.js
- [x]
 T010 Implement central state management object in frontend/js/app.js

**Checkpoint**: Foundation ready - database and base API structure are functional.

---

## Phase 3: User Story 1 - Catalog and Customer Management (Priority: P1) 🎯 MVP

**Goal**: Manage dishes and customers catalog with CRUD operations and dynamic search.

**Independent Test**: Create, edit, and search for a dish/customer via UI; verify DB updates.

- [x]
 T011 [P] [US1] Implement CRUD handlers for Dishes in backend/internal/api/dishes.go
- [x]
 T012 [P] [US1] Implement CRUD handlers for Customers in backend/internal/api/customers.go
- [x]
 T013 [US1] Register Dish and Customer routes in backend/internal/api/routes.go
- [x]
 T014 [US1] Create Dish management component (list/table) in frontend/js/components/dishes.js
- [x]
 T015 [US1] Create Customer management component (list/table) in frontend/js/components/customers.js
- [x]
 T016 [P] [US1] Implement dynamic search filtering for Dish table in frontend/js/components/dishes.js
- [x]
 T017 [P] [US1] Implement dynamic search filtering for Customer table in frontend/js/components/customers.js
- [x]
 T018 [US1] Add Add/Edit forms for Dishes and Customers with pre-population logic

**Checkpoint**: User Story 1 complete - Catalog and customer management is fully functional.

---

## Phase 4: User Story 2 - Order Registration and Processing (Priority: P1) 🎯 MVP

**Goal**: Register orders, validate availability, and update customer history.

**Independent Test**: Finalize an order; verify invoice total, dish availability check, and customer order count increment.

- [x]
 T019 [US2] Implement Order creation handler with transaction logic in backend/internal/api/orders.go
- [x]
 T020 [US2] Add logic to prevent ordering unavailable dishes in backend/internal/api/orders.go
- [x]
 T021 [US2] Implement automatic `total_pedidos` increment for customers in backend/internal/api/orders.go
- [x]
 T022 [US2] Create Order registration UI with customer/dish selection in frontend/js/components/order_form.js
- [x]
 T023 [US2] Implement pre-finalization order summary in frontend/js/components/order_form.js
- [x]
 T024 [P] [US2] Create Invoice display component in frontend/js/components/invoice.js
- [x]
 T025 [US2] Add Order history view for specific customers in frontend/js/components/customer_history.js

**Checkpoint**: User Story 2 complete - Orders can be processed and history is tracked.

---

## Phase 5: User Story 3 - Business Reporting and Insights (Priority: P2)

**Goal**: Provide categorized lists, sales rankings, and revenue reports.

**Independent Test**: Filter revenue by date range; verify ranking accuracy against order data.

- [x]
 T026 [US3] Implement Categorized Dishes report endpoint in backend/internal/api/reports.go
- [x]
 T027 [US3] Implement Best-Selling and Active-Customer ranking endpoint in backend/internal/api/reports.go
- [x]
 T028 [US3] Implement Revenue calculation endpoint with date range filtering in backend/internal/api/reports.go
- [x]
 T029 [P] [US3] Create Out-of-Stock report view in frontend/js/components/reports/out_of_stock.js
- [x]
 T030 [P] [US3] Create Rankings view in frontend/js/components/reports/rankings.js
- [x]
 T031 [US3] Create Revenue report UI with date pickers in frontend/js/components/reports/revenue.js

**Checkpoint**: User Story 3 complete - All business reports are available.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x]
 T032 [P] Verify constitution compliance (Confirmation dialogs on all DELETE/PUT actions)
- [x]
 T033 [P] Implement global error notification system in frontend/js/app.js
- [x]
 T034 [P] Apply responsive CSS styling to the Dashboard and all tables in frontend/css/styles.css
- [x]
 T035 [P] Add input validation for all forms (Backend + Frontend)
- [x]
 T036 Update Quickstart guide with final deployment notes in specs/001-restaurante-management-system/quickstart.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Phase 1. Blocks all following phases.
- **User Stories (Phase 3 & 4)**: Depend on Phase 2. Can be worked on in parallel but US1 is usually done first as US2 needs data.
- **Reporting (Phase 5)**: Depends on Phase 3 & 4 (needs data to report on).
- **Polish (Phase 6)**: Final touchpoints.

### Parallel Opportunities

- T001-T004 can be done in parallel.
- T007-T009 can be done in parallel.
- Dish (T011) and Customer (T012) backend work can be done in parallel.
- Reporting views (T029-T031) can be developed in parallel once endpoints are ready.

---

## Implementation Strategy

### MVP First
1. Complete Setup + Foundational.
2. Implement US1 (Catalog/Customers) -> **Validate data entry**.
3. Implement US2 (Orders) -> **Validate business flow**.
4. Result: Functional restaurant system ready for basic use.

### Incremental Delivery
- Add Reporting (US3) to provide business value.
- Finalize Polish (Phase 6) for production readiness.
