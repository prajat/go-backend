package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prajat/go-backend/internal/order"
	"github.com/prajat/go-backend/internal/user"
)

// entrypoint
// server setup
// lego building -> create our layers
// dependecy inject
func main() {
	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewService(orderRepo)
	ordersHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()
	userHandler.Register(mux)
	ordersHandler.Register(mux)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is running...")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
