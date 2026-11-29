package main

import (
	"log"
	"net/http"
)

// entrypoint
// server setup
// lego building -> create our layers
// dependecy inject

type server struct {
	addr string
}

func main() {
	srv := &server{
		addr: ":8080",
	}

	// Routing
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", srv.getUsersListHandler)
	mux.HandleFunc("POST /users", srv.createUserHandler)
	mux.HandleFunc("GET /users/{id}", srv.getUserHandler)

	mux.HandleFunc("POST /orders", srv.createOrder)
	mux.HandleFunc("GET /orders/{id}", srv.getOrder)
	mux.HandleFunc("GET /orders", srv.getOrders) // authentication

	log.Println("Server is running...")

	http.ListenAndServe(srv.addr, mux)
}
