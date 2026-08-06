package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	//itemStore := store.PostgresStore{}.NewPostgres
	ctx := context.Background()
	conn, err := pgxpool.New(ctx, "postgresql://postgres:postgres@localhost:5433/postgres")
	if err != nil {
		panic(err)
	}

	defer conn.Close()
	postgreStore := store.NewPostgresStore(conn)
	handler := handlers.NewHandler(postgreStore)

	http.HandleFunc("/user/cart",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				handler.GetUserCart(w, r)
			case http.MethodPost:
				handler.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.HandleFunc("/user/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetOrderHistory)
	http.HandleFunc("/user/cart/items/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			handler.UpdateCartItem(w, r)
		case http.MethodDelete:
			handler.DeleteCartItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/user/signup", handler.SignUp)

	log.Println("Server :8080 portunda işə düşdü...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
