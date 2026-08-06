package handlers

import "net/http"

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("GET /users/{email}", h.GetUserByEmail)
	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /users/{id}/orders", h.GetOrderHistory)
	mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("POST /user/cart", h.CreateUserCartAndAddItems)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateCartItem)
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.DeleteCartItem)
	mux.HandleFunc("POST /user/orders", h.PlaceOrder)

	return mux
}
