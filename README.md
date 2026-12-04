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

## Understanding JSON Binding and Validation

**JSON binding** means decoding a JSON request body into a Go value. The endpoint declares a `Product` variable and passes its address to Gin:

```go
var product Product
if err := c.ShouldBindJSON(&product); err != nil {
    c.JSON(400, gin.H{"error": "Invalid product data. Check the request body and required fields."})
    return
}
```

`ShouldBindJSON()` reads the request body as JSON and maps keys such as `productName` and `price` to the corresponding struct fields using their JSON tags. It then applies the rules in each field's `binding` tag. For example:

```go
ProductName string `json:"productName" binding:"required,min=3"`
Price       float64 `json:"price" binding:"required,gt=0"`
```

For `ProductName`, the value must be provided and contain at least three characters. For `Price`, it must be provided and greater than zero.

There are two kinds of failure the handler treats the same way:

- **JSON decoding or binding errors:** The body is malformed JSON, or a value cannot be decoded into its Go type. For instance, a string value for `price` cannot be decoded as a `float64`.
- **Validation errors:** JSON decoding succeeds, but a value violates a binding rule, such as a two-character product name or an invalid email address.

In either case, `ShouldBindJSON()` returns an error. The handler sends the generic HTTP 400 response and immediately returns. That return prevents the success response from being sent after a failed bind. If binding and validation both succeed, the handler returns HTTP 201 with a success message and the bound product.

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

![Valid Product](Postman_Screenshots/Test_1_Valid_Product.png)

### Test 2 – Invalid Product Name

![Invalid Product Name](Postman_Screenshots/Test_2_Invalid_Product_Name.png)

### Test 3 – Invalid Email

![Invalid Email](Postman_Screenshots/Test_3_Invalid_Email.png)

### Test 4 – Negative Price

![Negative Price](Postman_Screenshots/Test_4_Negative_Price.png)

### Test 5 – Incorrect Price Data Type

![Incorrect Price Data Type](Postman_Screenshots/Test_5_Incorrect_Price_Data_Type.png)

## Important Note

This is an API assignment demonstrating JSON request binding and validation with Go and Gin. Product data is returned in the response but is not saved in a database, so this implementation does not provide permanent product storage.
