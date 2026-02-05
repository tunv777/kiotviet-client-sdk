package resources

import (
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// ProductService handles product-related API calls
type ProductService struct {
	client *client.KiotVietClient
}

// NewProductService creates a new ProductService instance
func NewProductService(c *client.KiotVietClient) *ProductService {
	return &ProductService{client: c}
}

// List retrieves a list of products with optional filtering
func (s *ProductService) List(params *types.ProductListParams) (*types.ListResponse[types.Product], error) {
	queryParams := make(map[string]string)
	if params != nil {
		if params.PageSize > 0 {
			queryParams["pageSize"] = strconv.Itoa(params.PageSize)
		}
		if params.CurrentItem > 0 {
			queryParams["currentItem"] = strconv.Itoa(params.CurrentItem)
		}
		if params.Code != "" {
			queryParams["code"] = params.Code
		}
		if params.Name != "" {
			queryParams["name"] = params.Name
		}
		if params.CategoryID > 0 {
			queryParams["categoryId"] = strconv.Itoa(params.CategoryID)
		}
		if params.LastModifiedFrom != "" {
			queryParams["lastModifiedFrom"] = params.LastModifiedFrom
		}
		if params.OrderBy != "" {
			queryParams["orderBy"] = params.OrderBy
		}
		if params.OrderDirection != "" {
			queryParams["orderDirection"] = params.OrderDirection
		}
		if params.IncludeRemoveIds {
			queryParams["includeRemoveIds"] = "true"
		}
		if params.IncludeInventory {
			queryParams["includeInventory"] = "true"
		}
		if params.IncludePriceBook {
			queryParams["includePriceBook"] = "true"
		}
		if params.BranchID > 0 {
			queryParams["branchId"] = strconv.Itoa(params.BranchID)
		}
		if params.Barcode != "" {
			queryParams["barcode"] = params.Barcode
		}
	}

	var result types.ListResponse[types.Product]
	err := s.client.Get("/products", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a product by its ID
func (s *ProductService) GetByID(productID int) (*types.Product, error) {
	var result types.Product
	err := s.client.Get(fmt.Sprintf("/products/%d", productID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByCode retrieves a product by its code
func (s *ProductService) GetByCode(code string) (*types.Product, error) {
	var result types.Product
	err := s.client.Get(fmt.Sprintf("/products/code/%s", code), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new product
func (s *ProductService) Create(params *types.ProductCreateParams) (*types.Product, error) {
	var result types.Product
	err := s.client.Post("/products", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing product
func (s *ProductService) Update(productID int, params *types.ProductCreateParams) (*types.Product, error) {
	updateParams := &types.ProductUpdateParams{
		ID:                  productID,
		ProductCreateParams: *params,
	}

	var result types.Product
	err := s.client.Put(fmt.Sprintf("/products/%d", productID), updateParams, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a product
func (s *ProductService) Delete(productID int) error {
	return s.client.Delete(fmt.Sprintf("/products/%d", productID), nil)
}

// GetByCategory retrieves products by category ID
func (s *ProductService) GetByCategory(categoryID int, params *types.ProductListParams) (*types.ListResponse[types.Product], error) {
	if params == nil {
		params = &types.ProductListParams{}
	}
	params.CategoryID = categoryID
	return s.List(params)
}

// Search searches products by name
func (s *ProductService) Search(query string, params *types.ProductListParams) (*types.ListResponse[types.Product], error) {
	if params == nil {
		params = &types.ProductListParams{}
	}
	params.Name = query
	return s.List(params)
}

// GetByBarcode retrieves a product by its barcode
func (s *ProductService) GetByBarcode(barcode string) (*types.Product, error) {
	params := &types.ProductListParams{
		Barcode:  barcode,
		PageSize: 1,
	}

	result, err := s.List(params)
	if err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("product with barcode %s not found", barcode)
	}

	return &result.Data[0], nil
}

// GetAttributes retrieves all product attributes with distinct values
func (s *ProductService) GetAttributes() (interface{}, error) {
	var result interface{}
	err := s.client.Get("/attributes/allwithdistinctvalue", &result, nil)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// BulkCreate creates multiple products at once
func (s *ProductService) BulkCreate(products []*types.ProductCreateParams) error {
	body := map[string]interface{}{
		"listProducts": products,
	}
	return s.client.Post("/listaddproducts", body, nil)
}

// BulkUpdate updates multiple products at once
func (s *ProductService) BulkUpdate(products []*types.ProductUpdateParams) error {
	body := map[string]interface{}{
		"listProducts": products,
	}
	return s.client.Put("/listupdatedproducts", body, nil)
}

// GetInventoryLevels retrieves product inventory levels across branches
func (s *ProductService) GetInventoryLevels(params map[string]string) (interface{}, error) {
	var result interface{}
	err := s.client.Get("/productOnHands", &result, params)
	if err != nil {
		return nil, err
	}

	return result, nil
}
