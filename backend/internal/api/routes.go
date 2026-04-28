package api

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r *chi.Mux) {
	r.Route("/api", func(r chi.Router) {
		r.Route("/dishes", func(r chi.Router) {
			r.Get("/", GetDishes)
			r.Post("/", CreateDish)
			r.Put("/{id}", UpdateDish)
			r.Delete("/{id}", DeleteDish)
		})
		r.Route("/customers", func(r chi.Router) {
			r.Get("/", GetCustomers)
			r.Post("/", CreateCustomer)
			r.Get("/{id}", GetCustomerByID)
			r.Put("/{id}", UpdateCustomer)
			r.Delete("/{id}", DeleteCustomer)
		})
		r.Route("/orders", func(r chi.Router) {
			r.Post("/", CreateOrder)
			r.Get("/history/{id}", GetOrderHistory)
		})
		r.Route("/reports", func(r chi.Router) {
			r.Get("/categories", GetCategoriesReport)
			r.Get("/rankings", GetRankingsReport)
			r.Get("/out-of-stock", GetOutOfStockReport)
			r.Get("/revenue", GetRevenueReport)
		})
	})
}
