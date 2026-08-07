package transport

import (
	"checkout-api/internal/jwt_validator"
	"net/http"
	"time"
)

// RegisterRoutes attaches all the API endpoints to the HTTP server
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {

	const timeout = 3 * time.Second

	// Public Routes
	mux.HandleFunc("POST /signup", h.SignUp)
	mux.HandleFunc("POST /login", h.LoginUser)
	mux.HandleFunc("GET /token", h.IssueJWT)

	// Apply timeout to item fetching
	mux.HandleFunc("GET /items", WithTimeout(timeout, h.GetItems))
	mux.HandleFunc("GET /items/{id}", WithTimeout(timeout, h.GetItemByID))

	// Protected Routes
	mux.HandleFunc("POST /user/cart", jwt_validator.WithAuth(h.CreateUserCartAndAddItems))
	mux.HandleFunc("GET /user/cart", jwt_validator.WithAuth(h.GetUserCart))
	mux.HandleFunc("PATCH /user/cart/items/{id}", jwt_validator.WithAuth(h.PatchUserCartItem))
	mux.HandleFunc("DELETE /user/cart/items/{id}", jwt_validator.WithAuth(h.DeleteUserCartItem))
	mux.HandleFunc("POST /orders", jwt_validator.WithAuth(h.CreateOrder))
	mux.HandleFunc("GET /users/{id}/orders", jwt_validator.WithAuth(h.GetUserOrders)) // GET /users/{id}/orders
}
