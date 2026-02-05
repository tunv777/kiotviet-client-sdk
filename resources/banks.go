package resources

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// BankAccountService handles bank account-related API calls
type BankAccountService struct {
	client *client.KiotVietClient
}

// NewBankAccountService creates a new BankAccountService instance
func NewBankAccountService(c *client.KiotVietClient) *BankAccountService {
	return &BankAccountService{client: c}
}

// List retrieves a list of bank accounts with optional filtering
func (s *BankAccountService) List(params *types.BankAccountListParams) (*types.ListResponse[types.BankAccount], error) {
	return s.ListContext(context.Background(), params)
}

// ListContext retrieves a list of bank accounts with context
func (s *BankAccountService) ListContext(ctx context.Context, params *types.BankAccountListParams) (*types.ListResponse[types.BankAccount], error) {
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
		if params.BranchID > 0 {
			queryParams["branchId"] = strconv.Itoa(params.BranchID)
		}
		if params.Type > 0 {
			queryParams["type"] = strconv.Itoa(params.Type)
		}
	}

	var result types.ListResponse[types.BankAccount]
	err := s.client.GetContext(ctx, "/banks", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a bank account by its ID
func (s *BankAccountService) GetByID(bankAccountID int) (*types.BankAccount, error) {
	return s.GetByIDContext(context.Background(), bankAccountID)
}

// GetByIDContext retrieves a bank account by its ID with context
func (s *BankAccountService) GetByIDContext(ctx context.Context, bankAccountID int) (*types.BankAccount, error) {
	var result types.BankAccount
	err := s.client.GetContext(ctx, fmt.Sprintf("/banks/%d", bankAccountID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
