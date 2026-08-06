package handlers

import "net/http"

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	// public
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("POST /sessions", h.Login)
	mux.HandleFunc("POST /sessions/refresh", h.Refresh)
	mux.HandleFunc("GET /token", h.RefreshFromHeader)
	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)

	// protected
	mux.HandleFunc("GET /users/{email}", h.RequireAuth(h.GetUserByEmail))
	mux.HandleFunc("POST /orders", h.RequireAuth(h.CreateOrder))
	mux.HandleFunc("GET /users/{id}/orders", h.RequireAuth(h.GetOrderHistory))
	mux.HandleFunc("GET /user/cart", h.RequireAuth(h.GetUserCart))
	mux.HandleFunc("POST /user/cart", h.RequireAuth(h.CreateUserCartAndAddItems))
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.RequireAuth(h.UpdateCartItem))
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.RequireAuth(h.DeleteCartItem))
	mux.HandleFunc("POST /user/orders", h.RequireAuth(h.PlaceOrder))

	return mux
}
