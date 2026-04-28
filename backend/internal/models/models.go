package models

import "time"

type Prato struct {
	ID              int     `json:"id"`
	Nome            string  `json:"nome"`
	Preco           float64 `json:"preco"`
	Ingredientes    string  `json:"ingredientes"`
	Categoria       string  `json:"categoria"`
	Disponibilidade bool    `json:"disponibilidade"`
}

type Cliente struct {
	ID           int    `json:"id"`
	Nome         string `json:"nome"`
	Telefone     string `json:"telefone"`
	Email        string `json:"email"`
	TotalPedidos int    `json:"total_pedidos"`
}

type Pedido struct {
	ID         int          `json:"id"`
	ClienteID  int          `json:"cliente_id"`
	DataHora   time.Time    `json:"data_hora"`
	ValorTotal float64      `json:"valor_total"`
	Status     string       `json:"status"`
	Items      []PedidoItem `json:"items,omitempty"`
}

type PedidoItem struct {
	PedidoID      int     `json:"pedido_id"`
	PratoID       int     `json:"prato_id"`
	Quantidade    int     `json:"quantidade"`
	PrecoUnitario float64 `json:"preco_unitario"`
}
