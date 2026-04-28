package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"restaurante/internal/database"
	"restaurante/internal/models"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func GetDishes(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	query := "SELECT id, nome, preco, ingredientes, categoria, disponibilidade FROM pratos"
	var rows *sql.Rows
	var err error

	if search != "" {
		query += " WHERE nome LIKE ?"
		rows, err = database.DB.Query(query, "%"+search+"%")
	} else {
		rows, err = database.DB.Query(query)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var dishes []models.Prato
	for rows.Next() {
		var d models.Prato
		if err := rows.Scan(&d.ID, &d.Nome, &d.Preco, &d.Ingredientes, &d.Categoria, &d.Disponibilidade); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dishes = append(dishes, d)
	}
	json.NewEncoder(w).SetEscapeHTML(false)
	json.NewEncoder(w).Encode(dishes)
}

func CreateDish(w http.ResponseWriter, r *http.Request) {
	var d models.Prato
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := database.DB.Exec("INSERT INTO pratos (nome, preco, ingredientes, categoria, disponibilidade) VALUES (?, ?, ?, ?, ?)",
		d.Nome, d.Preco, d.Ingredientes, d.Categoria, d.Disponibilidade)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()
	d.ID = int(id)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(d)
}

func UpdateDish(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid dish ID", http.StatusBadRequest)
		return
	}

	var d models.Prato
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec("UPDATE pratos SET nome=?, preco=?, ingredientes=?, categoria=?, disponibilidade=? WHERE id=?",
		d.Nome, d.Preco, d.Ingredientes, d.Categoria, d.Disponibilidade, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteDish(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid dish ID", http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec("DELETE FROM pratos WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
