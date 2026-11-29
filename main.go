package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type server struct {
	addr string
}

func (s *server) getUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	// validation
	user, exists := users[id]
	if !exists {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	// return the user properties
	WriteJSON(w, http.StatusOK, user)
}

func (s *server) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "name is mandatory", http.StatusBadRequest)
		return
	}

	newID := uuid.New().String()
	newUser := User{
		ID:   newID,
		Name: req.Name,
	}

	users[newID] = newUser
	WriteJSON(w, http.StatusCreated, newUser)
}

func (s *server) getUsersListHandler(w http.ResponseWriter, r *http.Request) {
	usersList := make([]User, 0)
	for _, user := range users {
		usersList = append(usersList, user)
	}
	WriteJSON(w, http.StatusOK, usersList)
}

/*
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not found", http.StatusBadRequest)
}*/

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
