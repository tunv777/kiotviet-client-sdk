package main

import (
	"fmt"
	"log"
	"os"

	kiotviet "github.com/tunv777/kiotviet-client-sdk"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

func main() {
	// Create a new KiotViet client
	client, err := kiotviet.NewClient(kiotviet.Config{
		ClientID:     os.Getenv("KIOTVIET_CLIENT_ID"),
		ClientSecret: os.Getenv("KIOTVIET_CLIENT_SECRET"),
		RetailerName: os.Getenv("KIOTVIET_RETAILER_NAME"),
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Example 1: List products
	fmt.Println("=== Listing Products ===")
	products, err := client.Products.List(&types.ProductListParams{
		PageSize: 10,
	})
	if err != nil {
		log.Printf("Failed to list products: %v", err)
	} else {
		fmt.Printf("Total products: %d\n", products.Total)
		for _, product := range products.Data {
			fmt.Printf("- [%s] %s - %.0f VND\n", product.Code, product.Name, product.BasePrice)
		}
	}

	// Example 2: Get a product by ID
	fmt.Println("\n=== Get Product by ID ===")
	if len(products.Data) > 0 {
		product, err := client.Products.GetByID(products.Data[0].ID)
		if err != nil {
			log.Printf("Failed to get product: %v", err)
		} else {
			fmt.Printf("Product: %s\n", product.Name)
			fmt.Printf("  Code: %s\n", product.Code)
			fmt.Printf("  Price: %.0f VND\n", product.BasePrice)
			fmt.Printf("  Category: %s\n", product.CategoryName)
		}
	}

	// Example 3: List customers
	fmt.Println("\n=== Listing Customers ===")
	customers, err := client.Customers.List(&types.CustomerListParams{
		PageSize: 10,
	})
	if err != nil {
		log.Printf("Failed to list customers: %v", err)
	} else {
		fmt.Printf("Total customers: %d\n", customers.Total)
		for _, customer := range customers.Data {
			fmt.Printf("- [%s] %s - %s\n", customer.Code, customer.Name, customer.ContactNumber)
		}
	}

	// Example 4: Search customers
	fmt.Println("\n=== Search Customers ===")
	searchResults, err := client.Customers.Search("Nguyen", nil)
	if err != nil {
		log.Printf("Failed to search customers: %v", err)
	} else {
		fmt.Printf("Found %d customers matching 'Nguyen'\n", searchResults.Total)
	}

	// Example 5: List orders
	fmt.Println("\n=== Listing Orders ===")
	orders, err := client.Orders.List(&types.OrderListParams{
		PageSize:       10,
		IncludePayment: true,
	})
	if err != nil {
		log.Printf("Failed to list orders: %v", err)
	} else {
		fmt.Printf("Total orders: %d\n", orders.Total)
		for _, order := range orders.Data {
			fmt.Printf("- [%s] %s - %.0f VND (%s)\n",
				order.Code, order.CustomerName, order.Total, order.StatusValue)
		}
	}

	// Example 6: Create a new customer
	fmt.Println("\n=== Create Customer (commented out) ===")
	// Uncomment to create a customer:
	// newCustomer, err := client.Customers.Create(&types.CustomerCreateParams{
	//     Name:          "Test Customer",
	//     ContactNumber: "0912345678",
	//     Address:       "123 Test Street",
	// })
	// if err != nil {
	//     log.Printf("Failed to create customer: %v", err)
	// } else {
	//     fmt.Printf("Created customer: %s (ID: %d)\n", newCustomer.Name, newCustomer.ID)
	// }

	// Example 7: Create an order
	fmt.Println("\n=== Create Order (commented out) ===")
	// Uncomment to create an order:
	// newOrder, err := client.Orders.Create(&types.OrderCreateParams{
	//     BranchID: 1,
	//     OrderDetails: []types.OrderCreateProduct{
	//         {
	//             ProductID:   123,
	//             ProductCode: "SP001",
	//             ProductName: "Sample Product",
	//             IsMaster:    true,
	//             Quantity:    1,
	//             Price:       100000,
	//         },
	//     },
	// })
	// if err != nil {
	//     log.Printf("Failed to create order: %v", err)
	// } else {
	//     fmt.Printf("Created order: %s (ID: %d)\n", newOrder.Code, newOrder.ID)
	// }

	fmt.Println("\n=== Done ===")
}
