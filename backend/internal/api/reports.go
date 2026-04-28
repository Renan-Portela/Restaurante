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
		if err := rows.Scan(&cat, &name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		report[cat] = append(report[cat], name)
	}
	json.NewEncoder(w).Encode(report)
}

func GetRankingsReport(w http.ResponseWriter, r *http.Request) {
	// Top selling dishes
	dishRows, err := database.DB.Query(`
		SELECT p.nome, SUM(pi.quantidade) as total
		FROM pratos p
		JOIN pedido_itens pi ON p.id = pi.prato_id
		GROUP BY p.id
		ORDER BY total DESC LIMIT 5`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dishRows.Close()

	var topDishes []map[string]interface{}
	for dishRows.Next() {
		var name string
		var total int
		if err := dishRows.Scan(&name, &total); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		topDishes = append(topDishes, map[string]interface{}{"name": name, "total": total})
	}

	// Active customers
	custRows, err := database.DB.Query("SELECT nome, total_pedidos FROM clientes ORDER BY total_pedidos DESC LIMIT 5")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer custRows.Close()

	var topCustomers []map[string]interface{}
	for custRows.Next() {
		var name string
		var total int
		if err := custRows.Scan(&name, &total); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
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
		if err := rows.Scan(&d.Nome, &d.Categoria); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dishes = append(dishes, d)
	}
	json.NewEncoder(w).Encode(dishes)
}

func GetRevenueReport(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")

	query := "SELECT COALESCE(SUM(valor_total), 0) FROM pedidos"
	var total float64
	var err error

	if start != "" && end != "" {
		query += " WHERE data_hora BETWEEN ? AND ?"
		err = database.DB.QueryRow(query, start+" 00:00:00", end+" 23:59:59").Scan(&total)
	} else {
		err = database.DB.QueryRow(query).Scan(&total)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"total_revenue": total})
}
