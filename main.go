package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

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
