package database

import "log"

func CreateTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS pratos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nome TEXT NOT NULL,
			preco REAL NOT NULL,
			ingredientes TEXT,
			categoria TEXT NOT NULL,
			disponibilidade BOOLEAN DEFAULT 1
		);`,
		`CREATE TABLE IF NOT EXISTS clientes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nome TEXT NOT NULL,
			telefone TEXT,
			email TEXT,
			total_pedidos INTEGER DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS pedidos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cliente_id INTEGER NOT NULL,
			data_hora DATETIME DEFAULT CURRENT_TIMESTAMP,
			valor_total REAL NOT NULL,
			status TEXT DEFAULT 'Finalizado',
			FOREIGN KEY (cliente_id) REFERENCES clientes(id)
		);`,
		`CREATE TABLE IF NOT EXISTS pedido_itens (
			pedido_id INTEGER NOT NULL,
			prato_id INTEGER NOT NULL,
			quantidade INTEGER NOT NULL,
			preco_unitario REAL NOT NULL,
			FOREIGN KEY (pedido_id) REFERENCES pedidos(id),
			FOREIGN KEY (prato_id) REFERENCES pratos(id)
		);`,
	}

	for _, q := range queries {
		_, err := DB.Exec(q)
		if err != nil {
			log.Fatalf("Failed to create table: %v", err)
		}
	}
}
