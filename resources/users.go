package resources

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// UserService handles user/employee-related API calls
type UserService struct {
	client *client.KiotVietClient
}

// NewUserService creates a new UserService instance
func NewUserService(c *client.KiotVietClient) *UserService {
	return &UserService{client: c}
}

// List retrieves a list of users with optional filtering
func (s *UserService) List(params *types.UserListParams) (*types.ListResponse[types.User], error) {
	return s.ListContext(context.Background(), params)
}

// ListContext retrieves a list of users with context
func (s *UserService) ListContext(ctx context.Context, params *types.UserListParams) (*types.ListResponse[types.User], error) {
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
		if params.BranchID > 0 {
			queryParams["branchId"] = strconv.Itoa(params.BranchID)
		}
		if params.IsActive != nil {
			queryParams["isActive"] = strconv.FormatBool(*params.IsActive)
		}
	}

	var result types.ListResponse[types.User]
	err := s.client.GetContext(ctx, "/users", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a user by their ID
func (s *UserService) GetByID(userID int) (*types.User, error) {
	return s.GetByIDContext(context.Background(), userID)
}

// GetByIDContext retrieves a user by their ID with context
func (s *UserService) GetByIDContext(ctx context.Context, userID int) (*types.User, error) {
	var result types.User
	err := s.client.GetContext(ctx, fmt.Sprintf("/users/%d", userID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByBranch retrieves users by branch ID
func (s *UserService) GetByBranch(branchID int, params *types.UserListParams) (*types.ListResponse[types.User], error) {
	return s.GetByBranchContext(context.Background(), branchID, params)
}

// GetByBranchContext retrieves users by branch ID with context
func (s *UserService) GetByBranchContext(ctx context.Context, branchID int, params *types.UserListParams) (*types.ListResponse[types.User], error) {
	if params == nil {
		params = &types.UserListParams{}
	}
	params.BranchID = branchID
	return s.ListContext(ctx, params)
}
