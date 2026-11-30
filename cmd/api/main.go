package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/prajat/go-backend/internal/order"
	"github.com/prajat/go-backend/internal/product"
	"github.com/prajat/go-backend/internal/user"
)

// entrypoint
// server setup
// lego building -> create our layers
// dependecy inject
func main() {
	ctx := context.Background()

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	productRepo := product.NewMemoryRepository()
	productSvc := product.NewService(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewService(orderRepo, productRepo)
	ordersHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()
	userHandler.Register(mux)
	productHandler.Register(mux)
	ordersHandler.Register(mux)

	// Seed initial state
	if err := product.Seed(ctx, productRepo); err != nil {
		log.Fatal(err)
	}
	if err := user.Seed(ctx, userRepo); err != nil {
		log.Fatal(err)
	}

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
