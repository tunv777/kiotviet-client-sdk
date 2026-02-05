package resources

import (
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// CategoryService handles category-related API calls
type CategoryService struct {
	client *client.KiotVietClient
}

// NewCategoryService creates a new CategoryService instance
func NewCategoryService(c *client.KiotVietClient) *CategoryService {
	return &CategoryService{client: c}
}

// List retrieves a list of categories with optional filtering
func (s *CategoryService) List(params *types.CategoryListParams) (*types.ListResponse[types.Category], error) {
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
		if params.HierarchicalData {
			queryParams["hierarchicalData"] = "true"
		}
		if params.OrderBy != "" {
			queryParams["orderBy"] = params.OrderBy
		}
		if params.OrderDirection != "" {
			queryParams["orderDirection"] = params.OrderDirection
		}
	}

	var result types.ListResponse[types.Category]
	err := s.client.Get("/categories", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a category by its ID
func (s *CategoryService) GetByID(categoryID int) (*types.Category, error) {
	var result types.Category
	err := s.client.Get(fmt.Sprintf("/categories/%d", categoryID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new category
func (s *CategoryService) Create(params *types.CategoryCreateParams) (*types.Category, error) {
	var result types.Category
	err := s.client.Post("/categories", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing category
func (s *CategoryService) Update(categoryID int, params *types.CategoryCreateParams) (*types.Category, error) {
	updateParams := &types.CategoryUpdateParams{
		ID:       categoryID,
		Name:     params.Name,
		ParentID: params.ParentID,
	}

	var result types.Category
	err := s.client.Put(fmt.Sprintf("/categories/%d", categoryID), updateParams, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a category
func (s *CategoryService) Delete(categoryID int) error {
	return s.client.Delete(fmt.Sprintf("/categories/%d", categoryID), nil)
}

// GetHierarchical retrieves categories with hierarchical structure
func (s *CategoryService) GetHierarchical(params *types.CategoryListParams) (*types.ListResponse[types.Category], error) {
	if params == nil {
		params = &types.CategoryListParams{}
	}
	params.HierarchicalData = true
	return s.List(params)
}
