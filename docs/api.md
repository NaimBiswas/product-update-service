# API Documentation

## Base URL

```
http://localhost:8080/api/v1
```

## Endpoints

### POST /events

Submit a product update event.

**Request Body:**

```json
{
  "product_id": "string",
  "price": "number",
  "stock": "integer"
}
```

**Response:**

* `202 Accepted` - Event accepted for processing
* `400 Bad Request` - Invalid payload
* `500 Internal Server Error` - Server error

### GET /products/:id

Retrieve product information.

**Response:**

```json
{
  "success": true,
  "data": {
    "product_id": "string",
    "price": "number",
    "stock": "integer"
  }
}
```

**Status Codes:**

* `200 OK` - Product found
* `404 Not Found` - Product not found
* `500 Internal Server Error` - Server error

### GET /health

Health check endpoint.

**Response:**

```json
{
  "status": "healthy"
}
```
