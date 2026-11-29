package main

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}

var users = map[string]User{
	"f6fcfebc-280a-412c-bc0c-4b8222e8d96e": {
		ID:   "f6fcfebc-280a-412c-bc0c-4b8222e8d96e",
		Name: "Rajat",
	},
	"7626df54-a261-4b83-bf4d-11274e7a3947": User{
		ID:   "7626df54-a261-4b83-bf4d-11274e7a3947",
		Name: "Lokesh",
	},
}
