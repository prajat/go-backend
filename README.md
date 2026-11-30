# go-backend

A simple Go backend project built with the standard library and organised into modular packages for users, products, and orders.

## Features

- HTTP server built with `net/http`
- Separate modules for:
  - user management
  - product management
  - order management
- In-memory repositories for fast local development
- Service and handler layers for clean separation of concerns
- Initial seed data for users and products

## Project Structure

- `internal/user`
- `internal/product`
- `internal/order`
- `main.go`

## How It Works

The application:

- creates in-memory repositories
- wires services and handlers
- registers routes on a shared HTTP mux
- seeds initial data
- starts the server on port `8080`

## Run Locally

```bash
go run main.go
```

## Notes

- The server listens on `:8080`
- Startup fails fast if seeding or server launch fails

## Example Endpoints

This project exposes routes through the user, product, and order handlers.  
Check the handler packages for the exact API paths and request formats.

```
curl --request GET \
  --url http://localhost:8080/users

curl --request POST \
  --url http://localhost:8080/users \
  --header 'Content-Type: application/json' \
  --data '{
	"name": "shivam"
}'

curl --request GET \
  --url http://localhost:8080/users/7626df54-a261-4b83-bf4d-11274e7a3947

curl --request POST \
  --url http://localhost:8080/orders \
  --header 'Content-Type: application/json' \
  --data '{
	"customer_id": "123",
	"items": [
		{
			"product_id": "37fff7da-6142-4995-807a-0f8419891444",
			"quantity": 1
		}
	]
}'

curl --request GET \
  --url http://localhost:8080/orders/4c3e64be-48e5-466e-b118-d879c63e8168

curl --request GET \
  --url http://localhost:8080/products
```
