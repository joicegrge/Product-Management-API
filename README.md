# Product Management API – Go + Gin

## Project Overview

This project implements a small REST API endpoint for accepting and validating product details using Go and the Gin framework. It uses JSON request bodies and JSON responses. The product endpoint validates incoming data and returns it in the response; it does not save product data.

## Technologies Used

- Go
- Gin Web Framework
- JSON
- Postman for manual API requests

## Project Structure

| File | Purpose |
|---|---|
| `main.go` | Defines the `Product` type, its validation rules, the request handler, both routes, and starts the HTTP server. |
| `go.mod` | Identifies the Go module and declares Gin and the module's Go version. |
| `go.sum` | Records checksums used by Go to verify downloaded dependencies. |
| `README.md` | Documents setup, endpoints, request validation, and manual testing scenarios. |

## Installation and Setup

Install Go if it is not already installed. The following commands show the initial setup for a new project:

```sh
go mod init product-management-api
go get github.com/gin-gonic/gin
go mod tidy
```

These commands are for initial setup. This project is already initialized as the `product-management-api` module and already declares Gin, so do not repeat `go mod init` or dependency setup unnecessarily. In an existing checkout, run `go mod tidy` only when you need to reconcile dependencies after changing imports or module requirements.

## Running the Application

From the project directory, run:

```sh
go run .
```

Gin starts the HTTP server on port `8080`. The API is then available at `http://localhost:8080` until the process is stopped.

## API Endpoints

### `GET /health`

- **Purpose:** Check whether the API server is running.
- **Expected status:** `200 OK`
- **Response:**

```json
{
  "message": "Product Management API is running"
}
```

### `POST /products`

- **Purpose:** Accept a product JSON body, bind it to the `Product` struct, and validate its fields.
- **Content-Type:** `application/json`
- **Expected success status:** `201 Created`
- **Invalid request status:** `400 Bad Request`

This handler returns the accepted product in its response. It does not persist the product.

## Product Structure and Validation Rules

| Field | Go Type | Validation |
|---|---|---|
| `ProductName` (`productName`) | `string` | Required; minimum 3 characters |
| `Description` (`description`) | `string` | Required |
| `Price` (`price`) | `float64` | Required; greater than 0 |
| `Category` (`category`) | `string` | Required |
| `Stock` (`stock`) | `int` | Greater than or equal to 0 |
| `Email` (`email`) | `string` | Required; valid email format |

Each field has a JSON tag that defines the lowercase key used in JSON. For example, `ProductName` uses `json:"productName"`, so a request sends `productName`. The `binding` tags specify validation rules Gin applies when `ShouldBindJSON()` binds a request. `Stock` has only `gte=0`; an omitted stock field takes Go's integer zero value and satisfies that rule.

## Sample JSON Request

Send this body to `POST http://localhost:8080/products` with `Content-Type: application/json`:

```json
{
  "productName": "Wireless Mouse",
  "description": "Ergonomic wireless mouse with adjustable DPI",
  "price": 29.99,
  "category": "Electronics",
  "stock": 25,
  "email": "support@example.com"
}
```

## Successful Response

For a valid request, `createProduct` returns HTTP `201 Created` with this JSON structure (field order follows the struct):

```json
{
  "message": "Product created successfully",
  "product": {
    "productName": "Wireless Mouse",
    "description": "Ergonomic wireless mouse with adjustable DPI",
    "price": 29.99,
    "category": "Electronics",
    "stock": 25,
    "email": "support@example.com"
  }
}
```

## Error Response

If the request cannot be decoded or any validation rule fails, the handler returns HTTP `400 Bad Request`:

```json
{
  "error": "Invalid product data. Check the request body and required fields."
}
```

The handler uses the same generic error message for JSON binding and validation failures; it does not expose internal parser or validator details.

## Binding and Validation

**JSON binding** is the process of reading a JSON request body and filling a Go value with the data. In this API, Gin binds the request body to a `Product` value.

The `json` tags on `Product` fields map JSON keys to Go fields. For example, JSON key `productName` maps to the Go field `ProductName`, and `price` maps to `Price`. The names can differ because the JSON tags specify the wire format explicitly.

`ShouldBindJSON()` reads and decodes the request body as JSON. Once values have been mapped to the struct, Gin checks the `binding` tags:

- `required` means the value must be present and non-empty (for numeric fields, it must not be zero).
- `min=3` means a string must contain at least three characters.
- `gt=0` means a number must be greater than zero.
- `gte=0` means a number must be greater than or equal to zero.
- `email` checks that a string has a valid email format.

These are the tags defined on the actual struct:

```go
ProductName string  `json:"productName" binding:"required,min=3"`
Price       float64 `json:"price" binding:"required,gt=0"`
Stock       int     `json:"stock" binding:"gte=0"`
Email       string  `json:"email" binding:"required,email"`
```

The handler calls Gin and handles any returned error before preparing a success response:

```go
var product Product
if err := c.ShouldBindJSON(&product); err != nil {
	c.JSON(400, gin.H{"error": "Invalid product data. Check the request body and required fields."})
	return
}

c.JSON(201, gin.H{
	"message": "Product created successfully",
	"product": product,
})
```

There are two different reasons `ShouldBindJSON()` can return an error:

- **JSON decoding errors** happen before validation, when the body is not valid JSON or a JSON value cannot be decoded into its Go type. For example, a string such as `"29.99"` cannot be decoded into the `float64` `Price` field.
- **Validation errors** happen after successful decoding, when a decoded value does not satisfy a `binding` rule. Examples include a product name shorter than three characters, a negative price, or an invalid email address.

For either kind of error, the handler returns HTTP `400 Bad Request` with the same generic JSON error message, then returns from the function so it cannot also send a success response. If decoding and validation succeed, it returns HTTP `201 Created` with a success message and the bound product. The handler returns the product in the response; it does not save it.

## Postman Testing

Use `POST http://localhost:8080/products` with `Content-Type: application/json` for each scenario. These are manual test scenarios and expected results; record the actual result when you run them in Postman.

| Test case | Input condition | Expected result | Actual result |
|---|---|---|---|
| 1. Valid product details | All fields have valid values. | `201 Created`; success message and product JSON. | Not yet recorded; run manually in Postman. |
| 2. Invalid product name | `productName` has fewer than 3 characters, e.g. `"TV"`. | `400 Bad Request`; generic error JSON. | Not yet recorded; run manually in Postman. |
| 3. Invalid email | `email` is not a valid email address, e.g. `"not-an-email"`. | `400 Bad Request`; generic error JSON. | Not yet recorded; run manually in Postman. |
| 4. Negative price | `price` is below zero, e.g. `-5`. | `400 Bad Request`; generic error JSON. | Not yet recorded; run manually in Postman. |
| 5. Incorrect price data type | `price` is a string, e.g. `"29.99"`, instead of a JSON number. | `400 Bad Request`; generic error JSON due to binding failure. | Not yet recorded; run manually in Postman. |

## Postman Screenshots

Add your screenshots to `Postman_Screenshots/` using these filenames. The image files are placeholders and are not included in this project yet.

### Test 1 – Valid Product

<img width="1600" height="851" alt="WhatsApp Image 2026-12-04 at 1 34 23 PM" src="https://github.com/user-attachments/assets/f18d41a2-55b5-4c3c-adc9-fd2be49d39cd" />


### Test 2 – Invalid Product Name

<img width="1600" height="851" alt="WhatsApp Image 2026-12-04 at 1 34 58 PM" src="https://github.com/user-attachments/assets/ec5ac739-84a5-45df-9aec-5a9b8ac1075e" />


### Test 3 – Invalid Email

<img width="1600" height="852" alt="WhatsApp Image 2026-12-04 at 1 35 32 PM" src="https://github.com/user-attachments/assets/a090bdda-8e5a-48cb-8527-4a78b7195f3d" />


### Test 4 – Negative Price

<img width="1600" height="853" alt="WhatsApp Image 2026-12-04 at 1 36 03 PM" src="https://github.com/user-attachments/assets/8a032667-f064-4daa-aa0d-3f30d3d35831" />


### Test 5 – Incorrect Price Data Type

<img width="1600" height="848" alt="WhatsApp Image 2026-12-04 at 1 36 35 PM" src="https://github.com/user-attachments/assets/7940e3aa-1b12-4f87-b1ed-9da68c7c28b4" />


## Important Note

This is an API assignment demonstrating JSON request binding and validation with Go and Gin. Product data is returned in the response but is not saved in a database, so this implementation does not provide permanent product storage.
