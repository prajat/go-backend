## Request to a server

GET /coffees HTTP/1.1
Host: api.example.com
Accept: application/json

## Server responds with:

HTTP/1.1 200 OK
Content-Type: application/json
[
{
"id": 1,
"name": "espresso"
}
]

## What happens behind the scenes

1. find api.axample.com
2. Get its IP address using DNS
3. Establish a connection
4. Secure it with TLS
5. Send an HTTP request
6. Receive an HTTP Response
7. Show you the response

## Clean-Layered-Architecture

1. Transport -> http/json
2. Service -> business logic
3. Storage -> database, memory
