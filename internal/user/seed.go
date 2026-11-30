package user

import (
	"context"
	"fmt"
)

var demoCustomers = []User{
	{ID: "1cb6ddca-8b10-4b73-99aa-a8e2f588d704", Name: "Rajat"},
	{ID: "1cb6ddca-8b10-4b73-99aa-a8e2f588d705", Name: "Lokesh"},
	{ID: "1cb6ddca-8b10-4b73-99aa-a8e2f588d706", Name: "Prachi"},
	{ID: "1cb6ddca-8b10-4b73-99aa-a8e2f588d707", Name: "Shivam"},
}

func Seed(ctx context.Context, repo Repository) error {
	for _, u := range demoCustomers {
		if err := repo.Create(ctx, u); err != nil {
			return fmt.Errorf("failed seed %s: %w", u.Name, err)
		}
	}

	return nil
}
