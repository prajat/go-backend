package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/prajat/go-backend/internal/product"
	"github.com/prajat/go-backend/internal/user"
)

type Repository interface {
	Create(context.Context, Order) error
	ByID(context.Context, string) (Order, error)
}

type Service struct {
	repo     Repository
	prodcuts product.Repository
	users    user.Repository
}

func NewService(repo Repository, products product.Repository) *Service {
	return &Service{
		repo:     repo,
		prodcuts: products,
	}
}

func (s *Service) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (Order, error) {
	if req.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}

	if len(req.Items) == 0 {
		return Order{}, ErrNoItems
	}

	// make sure customer who is ordering is actually exist
	if _, err := s.users.ByID(ctx, req.CustomerID); err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return Order{}, ErrCustomerNotFound
		}
		return Order{}, err
	}

	// make sure the order has items/products that we actually have
	for _, item := range req.Items {
		if _, err := s.prodcuts.ByID(ctx, item.ProductID); err != nil {
			if errors.Is(err, product.ErrNotFound) {
				return Order{}, fmt.Errorf("%w: %s", ErrProductNotFound, item.ProductID)
			}
			return Order{}, err
		}
	}

	newID := uuid.New().String()
	order := Order{
		ID:         newID,
		CustomerID: req.CustomerID,
		Status:     StatusPending,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, order); err != nil {
		return Order{}, err
	}

	return order, nil
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	order, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Order{}, err
	}

	return order, nil
}
