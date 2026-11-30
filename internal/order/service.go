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

	orderID := uuid.New().String()
	items := []OrderItem{}
	quantities := map[string]int{}
	// make sure the order has items/products that we actually have
	for _, item := range req.Items {
		if item.Quantity < 1 {
			return Order{}, fmt.Errorf("%w: product %s", ErrInvalidQuantity, item.ProductID)
		}

		p, err := s.prodcuts.ByID(ctx, item.ProductID)
		if err != nil {
			if errors.Is(err, product.ErrNotFound) {
				return Order{}, fmt.Errorf("%w: %s", ErrProductNotFound, item.ProductID)
			}
			return Order{}, err
		}

		items = append(items, OrderItem{
			ID:        uuid.New().String(),
			OrderID:   orderID,
			ProductID: p.ID,
			Quantity:  item.Quantity,
			Price:     p.Price,
			CreatedAt: time.Now().UTC(),
		})

		quantities[p.ID] += item.Quantity
	}

	order := Order{
		ID:         orderID,
		CustomerID: req.CustomerID,
		Status:     StatusPending,
		Items:      items,
		CreatedAt:  time.Now().UTC(),
	}

	// reserves stock before creating a order
	if err := s.prodcuts.TakeStock(ctx, quantities); err != nil {
		return Order{}, err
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
