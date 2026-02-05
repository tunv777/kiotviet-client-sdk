// Package kiotviet provides a Go client for the KiotViet Public API.
//
// This SDK provides a simple and idiomatic way to interact with the KiotViet API
// for retail management operations including products, customers, orders, invoices,
// and more.
//
// Basic usage:
//
//	client, err := kiotviet.NewClient(kiotviet.Config{
//	    ClientID:     "your_client_id",
//	    ClientSecret: "your_client_secret",
//	    RetailerName: "your_retailer_name",
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// List products
//	products, err := client.Products.List(&types.ProductListParams{PageSize: 20})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Get a customer by ID
//	customer, err := client.Customers.GetByID(123)
//	if err != nil {
//	    log.Fatal(err)
//	}
package kiotviet

import (
	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/resources"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// Config is an alias for types.ClientConfig for convenience
type Config = types.ClientConfig

// Client represents the KiotViet API client with all resource services
type Client struct {
	// Products provides access to product-related API operations
	Products *resources.ProductService

	// Customers provides access to customer-related API operations
	Customers *resources.CustomerService

	// Orders provides access to order-related API operations
	Orders *resources.OrderService

	// Invoices provides access to invoice-related API operations
	Invoices *resources.InvoiceService

	// Categories provides access to category-related API operations
	Categories *resources.CategoryService

	// Branches provides access to branch-related API operations
	Branches *resources.BranchService

	// Users provides access to user/employee-related API operations
	Users *resources.UserService

	// BankAccounts provides access to bank account-related API operations
	BankAccounts *resources.BankAccountService

	// Webhooks provides access to webhook-related API operations
	Webhooks *resources.WebhookService

	// PriceBooks provides access to price book-related API operations
	PriceBooks *resources.PriceBookService

	// Surcharges provides access to surcharge-related API operations
	Surcharges *resources.SurchargeService

	// The underlying HTTP client
	httpClient *client.KiotVietClient
}

// NewClient creates a new KiotViet client with the provided configuration
func NewClient(config Config) (*Client, error) {
	httpClient, err := client.New(config)
	if err != nil {
		return nil, err
	}

	return &Client{
		Products:     resources.NewProductService(httpClient),
		Customers:    resources.NewCustomerService(httpClient),
		Orders:       resources.NewOrderService(httpClient),
		Invoices:     resources.NewInvoiceService(httpClient),
		Categories:   resources.NewCategoryService(httpClient),
		Branches:     resources.NewBranchService(httpClient),
		Users:        resources.NewUserService(httpClient),
		BankAccounts: resources.NewBankAccountService(httpClient),
		Webhooks:     resources.NewWebhookService(httpClient),
		PriceBooks:   resources.NewPriceBookService(httpClient),
		Surcharges:   resources.NewSurchargeService(httpClient),
		httpClient:   httpClient,
	}, nil
}

// RefreshToken manually refreshes the OAuth access token
func (c *Client) RefreshToken() (string, error) {
	return c.httpClient.RefreshToken()
}

// GetHTTPClient returns the underlying HTTP client for advanced usage
func (c *Client) GetHTTPClient() *client.KiotVietClient {
	return c.httpClient
}
