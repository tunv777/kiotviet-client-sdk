# KiotViet Go SDK

[![CI](https://github.com/tunv777/kiotviet-client-sdk/actions/workflows/ci.yml/badge.svg)](https://github.com/tunv777/kiotviet-client-sdk/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/tunv777/kiotviet-client-sdk.svg)](https://pkg.go.dev/github.com/tunv777/kiotviet-client-sdk)
[![Go Report Card](https://goreportcard.com/badge/github.com/tunv777/kiotviet-client-sdk)](https://goreportcard.com/report/github.com/tunv777/kiotviet-client-sdk)

A Go client library for the [KiotViet Public API](https://www.kiotviet.vn/).

## Installation

```bash
go get github.com/tunv777/kiotviet-client-sdk
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    kiotviet "github.com/tunv777/kiotviet-client-sdk"
    "github.com/tunv777/kiotviet-client-sdk/types"
)

func main() {
    // Create a new client
    client, err := kiotviet.NewClient(kiotviet.Config{
        ClientID:     "your_client_id",
        ClientSecret: "your_client_secret",
        RetailerName: "your_retailer_name",
    })
    if err != nil {
        log.Fatal(err)
    }

    // List products
    products, err := client.Products.List(&types.ProductListParams{
        PageSize: 20,
    })
    if err != nil {
        log.Fatal(err)
    }

    for _, product := range products.Data {
        fmt.Printf("%s: %s - %.0f VND\n", product.Code, product.Name, product.BasePrice)
    }
}
```

## Configuration

| Option | Description | Default |
|--------|-------------|---------|
| `ClientID` | Your KiotViet client ID | Required |
| `ClientSecret` | Your KiotViet client secret | Required |
| `RetailerName` | Your retailer name | Required |
| `BaseURL` | Base API URL | `https://public.kiotapi.com/` |
| `TokenURL` | OAuth token URL | `https://id.kiotviet.vn/connect/token` |
| `APIVersion` | API version | `v1` |
| `Timeout` | Request timeout (ms) | `30000` |

## Available Services

| Service | Description |
|---------|-------------|
| `Products` | Product management |
| `Customers` | Customer management |
| `Orders` | Order management |
| `Invoices` | Invoice management |
| `Categories` | Category management |
| `Branches` | Branch/store management |
| `Users` | User/employee management |
| `BankAccounts` | Bank account management |
| `Webhooks` | Webhook registration |
| `PriceBooks` | Price book management |
| `Surcharges` | Surcharge management |

### Products

```go
// List products
products, err := client.Products.List(&types.ProductListParams{
    PageSize:   20,
    CategoryID: 123,
})

// Get product by ID
product, err := client.Products.GetByID(123)

// Get product by code
product, err := client.Products.GetByCode("SP001")

// Get product by barcode
product, err := client.Products.GetByBarcode("8934567890123")

// Create product
product, err := client.Products.Create(&types.ProductCreateParams{
    Name:      "New Product",
    BasePrice: 100000,
})

// Update product
product, err := client.Products.Update(123, &types.ProductCreateParams{
    BasePrice: 120000,
})

// Delete product
err := client.Products.Delete(123)

// Bulk operations
err := client.Products.BulkCreate([]*types.ProductCreateParams{...})
err := client.Products.BulkUpdate([]*types.ProductUpdateParams{...})
```

### Customers

```go
// List customers
customers, err := client.Customers.List(&types.CustomerListParams{
    PageSize: 20,
})

// Get customer by ID
customer, err := client.Customers.GetByID(123)

// Create customer
customer, err := client.Customers.Create(&types.CustomerCreateParams{
    Name:          "John Doe",
    ContactNumber: "0912345678",
    Address:       "123 Main St",
})

// Search customers
customers, err := client.Customers.Search("keyword", nil)
```

### Orders

```go
// List orders
orders, err := client.Orders.List(&types.OrderListParams{
    PageSize:       20,
    IncludePayment: true,
})

// Create order
order, err := client.Orders.Create(&types.OrderCreateParams{
    BranchID: 1,
    OrderDetails: []types.OrderCreateProduct{
        {
            ProductID:   123,
            ProductCode: "SP001",
            ProductName: "Product Name",
            IsMaster:    true,
            Quantity:    2,
            Price:       100000,
        },
    },
})

// Cancel order
order, err := client.Orders.Cancel(123, "Cancelled by customer")
```

### Webhooks

```go
// Register webhook for order updates
webhook, err := client.Webhooks.RegisterOrderUpdate("https://your-webhook-url.com/orders")

// Register webhook for product updates
webhook, err := client.Webhooks.RegisterProductUpdate("https://your-webhook-url.com/products")

// Register custom webhook
webhook, err := client.Webhooks.Register(&types.WebhookCreateParams{
    Type: types.WebhookTypeInvoiceUpdate,
    URL:  "https://your-webhook-url.com/invoices",
})

// List webhooks
webhooks, err := client.Webhooks.List(nil)

// Delete webhook
err := client.Webhooks.Delete(types.WebhookTypeOrderUpdate)
```

### Users

```go
// List users/employees
users, err := client.Users.List(&types.UserListParams{
    PageSize: 20,
})

// Get user by ID
user, err := client.Users.GetByID(123)

// Get users by branch
users, err := client.Users.GetByBranch(branchID, nil)
```

### PriceBooks

```go
// List price books
priceBooks, err := client.PriceBooks.List(nil)

// Get price book by ID
priceBook, err := client.PriceBooks.GetByID(123)

// Create price book
priceBook, err := client.PriceBooks.Create(&types.PriceBookCreateParams{
    Name:      "VIP Price",
    IsActive:  &[]bool{true}[0],
    StartDate: "2024-01-01",
})

// Add product to price book
detail, err := client.PriceBooks.AddProduct(&types.PriceBookDetailCreateParams{
    PriceBookID: 123,
    ProductID:   456,
    Price:       90000,
})
```

## Context Support

All methods support context for timeout and cancellation:

```go
import "context"

// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

products, err := client.Products.ListContext(ctx, &types.ProductListParams{
    PageSize: 20,
})
```

## Error Handling

The SDK provides specific error types for different scenarios:

```go
import "github.com/tunv777/kiotviet-client-sdk/errors"

product, err := client.Products.GetByID(999999)
if err != nil {
    switch e := err.(type) {
    case *errors.NotFoundError:
        fmt.Println("Product not found")
    case *errors.AuthenticationError:
        fmt.Println("Authentication failed")
    case *errors.ValidationError:
        fmt.Printf("Validation error: %s\n", e.ErrorMessage)
    case *errors.RateLimitError:
        fmt.Println("Rate limit exceeded")
    case *errors.ForbiddenError:
        fmt.Println("Access forbidden")
    default:
        fmt.Printf("Unknown error: %v\n", err)
    }
}
```

## Token Management

The SDK automatically handles OAuth token management:

- Tokens are automatically fetched on first request
- Tokens are cached and reused until they expire
- Tokens are automatically refreshed 60 seconds before expiration
- Concurrent requests share the same token (thread-safe)

You can also manually refresh the token:

```go
token, err := client.RefreshToken()
```

## License

MIT
