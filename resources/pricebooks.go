package resources

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// PriceBookService handles price book-related API calls
type PriceBookService struct {
	client *client.KiotVietClient
}

// NewPriceBookService creates a new PriceBookService instance
func NewPriceBookService(c *client.KiotVietClient) *PriceBookService {
	return &PriceBookService{client: c}
}

// List retrieves a list of price books with optional filtering
func (s *PriceBookService) List(params *types.PriceBookListParams) (*types.ListResponse[types.PriceBook], error) {
	return s.ListContext(context.Background(), params)
}

// ListContext retrieves a list of price books with context
func (s *PriceBookService) ListContext(ctx context.Context, params *types.PriceBookListParams) (*types.ListResponse[types.PriceBook], error) {
	queryParams := make(map[string]string)
	if params != nil {
		if params.PageSize > 0 {
			queryParams["pageSize"] = strconv.Itoa(params.PageSize)
		}
		if params.CurrentItem > 0 {
			queryParams["currentItem"] = strconv.Itoa(params.CurrentItem)
		}
		if params.LastModifiedFrom != "" {
			queryParams["lastModifiedFrom"] = params.LastModifiedFrom
		}
		if params.IncludeRemoveIds {
			queryParams["includeRemoveIds"] = "true"
		}
		if params.IsActive != nil {
			queryParams["isActive"] = strconv.FormatBool(*params.IsActive)
		}
		if params.Name != "" {
			queryParams["name"] = params.Name
		}
		if params.OrderBy != "" {
			queryParams["orderBy"] = params.OrderBy
		}
		if params.OrderDirection != "" {
			queryParams["orderDirection"] = params.OrderDirection
		}
	}

	var result types.ListResponse[types.PriceBook]
	err := s.client.GetContext(ctx, "/pricebooks", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a price book by its ID
func (s *PriceBookService) GetByID(priceBookID int) (*types.PriceBook, error) {
	return s.GetByIDContext(context.Background(), priceBookID)
}

// GetByIDContext retrieves a price book by its ID with context
func (s *PriceBookService) GetByIDContext(ctx context.Context, priceBookID int) (*types.PriceBook, error) {
	var result types.PriceBook
	err := s.client.GetContext(ctx, fmt.Sprintf("/pricebooks/%d", priceBookID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new price book
func (s *PriceBookService) Create(params *types.PriceBookCreateParams) (*types.PriceBook, error) {
	return s.CreateContext(context.Background(), params)
}

// CreateContext creates a new price book with context
func (s *PriceBookService) CreateContext(ctx context.Context, params *types.PriceBookCreateParams) (*types.PriceBook, error) {
	var result types.PriceBook
	err := s.client.PostContext(ctx, "/pricebooks", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing price book
func (s *PriceBookService) Update(priceBookID int, params *types.PriceBookUpdateParams) (*types.PriceBook, error) {
	return s.UpdateContext(context.Background(), priceBookID, params)
}

// UpdateContext updates an existing price book with context
func (s *PriceBookService) UpdateContext(ctx context.Context, priceBookID int, params *types.PriceBookUpdateParams) (*types.PriceBook, error) {
	params.ID = priceBookID

	var result types.PriceBook
	err := s.client.PutContext(ctx, fmt.Sprintf("/pricebooks/%d", priceBookID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a price book
func (s *PriceBookService) Delete(priceBookID int) error {
	return s.DeleteContext(context.Background(), priceBookID)
}

// DeleteContext deletes a price book with context
func (s *PriceBookService) DeleteContext(ctx context.Context, priceBookID int) error {
	return s.client.DeleteContext(ctx, fmt.Sprintf("/pricebooks/%d", priceBookID), nil)
}

// ListDetails retrieves price book details (product prices)
func (s *PriceBookService) ListDetails(params *types.PriceBookDetailListParams) (*types.ListResponse[types.PriceBookDetail], error) {
	return s.ListDetailsContext(context.Background(), params)
}

// ListDetailsContext retrieves price book details with context
func (s *PriceBookService) ListDetailsContext(ctx context.Context, params *types.PriceBookDetailListParams) (*types.ListResponse[types.PriceBookDetail], error) {
	queryParams := make(map[string]string)
	if params != nil {
		if params.PageSize > 0 {
			queryParams["pageSize"] = strconv.Itoa(params.PageSize)
		}
		if params.CurrentItem > 0 {
			queryParams["currentItem"] = strconv.Itoa(params.CurrentItem)
		}
		if params.PriceBookID > 0 {
			queryParams["priceBookId"] = strconv.Itoa(params.PriceBookID)
		}
		if params.ProductID > 0 {
			queryParams["productId"] = strconv.Itoa(params.ProductID)
		}
		if params.ProductCode != "" {
			queryParams["productCode"] = params.ProductCode
		}
	}

	var result types.ListResponse[types.PriceBookDetail]
	err := s.client.GetContext(ctx, "/pricebookdetails", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// AddProduct adds a product to a price book
func (s *PriceBookService) AddProduct(params *types.PriceBookDetailCreateParams) (*types.PriceBookDetail, error) {
	return s.AddProductContext(context.Background(), params)
}

// AddProductContext adds a product to a price book with context
func (s *PriceBookService) AddProductContext(ctx context.Context, params *types.PriceBookDetailCreateParams) (*types.PriceBookDetail, error) {
	var result types.PriceBookDetail
	err := s.client.PostContext(ctx, "/pricebookdetails", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
