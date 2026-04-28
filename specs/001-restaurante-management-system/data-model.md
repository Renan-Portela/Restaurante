# Data Model: Restaurante Management System

## Entities

### Prato (Dish)
- `id`: INTEGER (PK, Auto-increment)
- `nome`: TEXT (NOT NULL)
- `preco`: REAL (NOT NULL)
- `ingredientes`: TEXT (Comma-separated or JSON)
- `categoria`: TEXT (Enum: 'Entrada', 'Principal', 'Bebida', 'Sobremesa')
- `disponibilidade`: BOOLEAN (DEFAULT true)

### Cliente (Customer)
- `id`: INTEGER (PK, Auto-increment)
- `nome`: TEXT (NOT NULL)
- `telefone`: TEXT
- `email`: TEXT
- `total_pedidos`: INTEGER (DEFAULT 0)

### Pedido (Order)
- `id`: INTEGER (PK, Auto-increment)
- `cliente_id`: INTEGER (FK -> Cliente.id)
- `data_hora`: DATETIME (DEFAULT CURRENT_TIMESTAMP)
- `valor_total`: REAL (NOT NULL)
- `status`: TEXT (Enum: 'Finalizado')

### Pedido_Itens (Order Items - Junction Table)
- `pedido_id`: INTEGER (FK -> Pedido.id)
- `prato_id`: INTEGER (FK -> Prato.id)
- `quantidade`: INTEGER (NOT NULL)
- `preco_unitario`: REAL (NOT NULL - price at time of order)

## Relationships
- **One-to-Many**: `Cliente` -> `Pedido` (A customer can have many orders)
- **Many-to-Many**: `Pedido` <-> `Prato` (via `Pedido_Itens`)

## Validation Rules
- `preco` must be > 0.
- `categoria` must be one of the four allowed values.
- `disponibilidade` must be checked before creating `Pedido_Itens`.
- `total_pedidos` increments only after `Pedido` insertion is successful.
