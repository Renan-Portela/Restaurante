package api

import (
	"encoding/json"
	"net/http"
	"restaurante/internal/database"
	"restaurante/internal/models"
)

func GetCategoriesReport(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT categoria, nome FROM pratos ORDER BY categoria")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	report := make(map[string][]string)
	for rows.Next() {
		var cat, name string
		rows.Scan(&cat, &name)
		report[cat] = append(report[cat], name)
	}
	json.NewEncoder(w).Encode(report)
}

func GetRankingsReport(w http.ResponseWriter, r *http.Request) {
	// Top selling dishes
	dishRows, _ := database.DB.Query(`
		SELECT p.nome, SUM(pi.quantidade) as total
		FROM pratos p
		JOIN pedido_itens pi ON p.id = pi.prato_id
		GROUP BY p.id
		ORDER BY total DESC LIMIT 5`)
	defer dishRows.Close()

	var topDishes []map[string]interface{}
	for dishRows.Next() {
		var name string
		var total int
		dishRows.Scan(&name, &total)
		topDishes = append(topDishes, map[string]interface{}{"name": name, "total": total})
	}

	// Active customers
	custRows, _ := database.DB.Query("SELECT nome, total_pedidos FROM clientes ORDER BY total_pedidos DESC LIMIT 5")
	defer custRows.Close()

	var topCustomers []map[string]interface{}
	for custRows.Next() {
		var name string
		var total int
		custRows.Scan(&name, &total)
		topCustomers = append(topCustomers, map[string]interface{}{"name": name, "total": total})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"top_dishes":    topDishes,
		"top_customers": topCustomers,
	})
}

func GetOutOfStockReport(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT nome, categoria FROM pratos WHERE disponibilidade = 0")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var dishes []models.Prato
	for rows.Next() {
		var d models.Prato
		rows.Scan(&d.Nome, &d.Categoria)
		dishes = append(dishes, d)
	}
	json.NewEncoder(w).Encode(dishes)
}

func GetRevenueReport(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")

	query := "SELECT SUM(valor_total) FROM pedidos"
	var total float64
	var err error

	if start != "" && end != "" {
		query += " WHERE data_hora BETWEEN ? AND ?"
		err = database.DB.QueryRow(query, start+" 00:00:00", end+" 23:59:59").Scan(&total)
	} else {
		err = database.DB.QueryRow(query).Scan(&total)
	}

	if err != nil {
		total = 0 // If no orders found
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"total_revenue": total})
}
