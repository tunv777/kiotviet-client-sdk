package resources

import (
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// BranchService handles branch-related API calls
type BranchService struct {
	client *client.KiotVietClient
}

// NewBranchService creates a new BranchService instance
func NewBranchService(c *client.KiotVietClient) *BranchService {
	return &BranchService{client: c}
}

// List retrieves a list of branches with optional filtering
func (s *BranchService) List(params *types.BranchListParams) (*types.ListResponse[types.Branch], error) {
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
		if params.OrderBy != "" {
			queryParams["orderBy"] = params.OrderBy
		}
		if params.OrderDirection != "" {
			queryParams["orderDirection"] = params.OrderDirection
		}
	}

	var result types.ListResponse[types.Branch]
	err := s.client.Get("/branches", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a branch by its ID
func (s *BranchService) GetByID(branchID int) (*types.Branch, error) {
	var result types.Branch
	err := s.client.Get(fmt.Sprintf("/branches/%d", branchID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new branch
func (s *BranchService) Create(params *types.BranchCreateParams) (*types.Branch, error) {
	var result types.Branch
	err := s.client.Post("/branches", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing branch
func (s *BranchService) Update(branchID int, params *types.BranchCreateParams) (*types.Branch, error) {
	updateParams := &types.BranchUpdateParams{
		ID:            branchID,
		Name:          params.Name,
		Address:       params.Address,
		ContactNumber: params.ContactNumber,
		LocationName:  params.LocationName,
		WardName:      params.WardName,
	}

	var result types.Branch
	err := s.client.Put(fmt.Sprintf("/branches/%d", branchID), updateParams, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a branch
func (s *BranchService) Delete(branchID int) error {
	return s.client.Delete(fmt.Sprintf("/branches/%d", branchID), nil)
}
