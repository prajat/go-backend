package product

import (
	"context"
	"fmt"
	"time"
)

var catalog = []Product{
	{ID: "37fff7da-6142-4995-807a-0f8419891444", Name: "Wireless Mouse", Price: 2499, Stock: 25},
	{ID: "37fff7da-6142-4995-807a-0f8419891445", Name: "Mechanical Keyboard", Price: 8999, Stock: 3},
	{ID: "37fff7da-6142-4995-807a-0f8419891446", Name: "27-inch Monitor", Price: 22900, Stock: 5},
	{ID: "37fff7da-6142-4995-807a-0f8419891447", Name: "USB-C Hub", Price: 3999, Stock: 0},
}

// Create a seed script to insert the following products when we start our API.
func Seed(ctx context.Context, repo *MemoryRepository) error {
	for _, p := range catalog {
		p.CreatedAt = time.Now().UTC()
		if err := repo.Create(ctx, p); err != nil {
			return fmt.Errorf("failed seed %s: %w", p.Name, err)
		}
	}

	return nil
}
