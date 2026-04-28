package api

import (
	"encoding/json"
	"net/http"
	"restaurante/internal/database"
	"restaurante/internal/models"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CustomerID int `json:"customer_id"`
		Items      []struct {
			DishID     int `json:"dish_id"`
			Quantidade int `json:"quantidade"`
		} `json:"items"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var total float64
	for _, item := range input.Items {
		var price float64
		var available bool
		err := tx.QueryRow("SELECT preco, disponibilidade FROM pratos WHERE id = ?", item.DishID).Scan(&price, &available)
		if err != nil {
			http.Error(w, "Dish not found", http.StatusNotFound)
			return
		}
		if !available {
			http.Error(w, "Dish unavailable", http.StatusConflict)
			return
		}
		total += price * float64(item.Quantidade)
	}

	res, err := tx.Exec("INSERT INTO pedidos (cliente_id, valor_total) VALUES (?, ?)", input.CustomerID, total)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	pedidoID, _ := res.LastInsertId()

	for _, item := range input.Items {
		var price float64
		tx.QueryRow("SELECT preco FROM pratos WHERE id = ?", item.DishID).Scan(&price)
		_, err = tx.Exec("INSERT INTO pedido_itens (pedido_id, prato_id, quantidade, preco_unitario) VALUES (?, ?, ?, ?)",
			pedidoID, item.DishID, item.Quantidade, price)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	_, err = tx.Exec("UPDATE clientes SET total_pedidos = total_pedidos + 1 WHERE id = ?", input.CustomerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": pedidoID, "total": total})
}

func GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
		SELECT id, data_hora, valor_total, status 
		FROM pedidos 
		WHERE cliente_id = ? 
		ORDER BY data_hora DESC`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var history []models.Pedido
	for rows.Next() {
		var p models.Pedido
		if err := rows.Scan(&p.ID, &p.DataHora, &p.ValorTotal, &p.Status); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		history = append(history, p)
	}

	json.NewEncoder(w).Encode(history)
}
