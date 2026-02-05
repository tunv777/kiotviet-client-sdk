package resources

import (
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/errors"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// CustomerService handles customer-related API calls
type CustomerService struct {
	client *client.KiotVietClient
}

// NewCustomerService creates a new CustomerService instance
func NewCustomerService(c *client.KiotVietClient) *CustomerService {
	return &CustomerService{client: c}
}

// List retrieves a list of customers with optional filtering
func (s *CustomerService) List(params *types.CustomerListParams) (*types.ListResponse[types.Customer], error) {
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
		if params.ContactNumber != "" {
			queryParams["contactNumber"] = params.ContactNumber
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
		if params.IncludeTotal {
			queryParams["includeTotal"] = "true"
		}
		if params.IncludeCustomerGroup {
			queryParams["includeCustomerGroup"] = "true"
		}
		if params.BirthDate != "" {
			queryParams["birthDate"] = params.BirthDate
		}
		if params.GroupID > 0 {
			queryParams["groupId"] = strconv.Itoa(params.GroupID)
		}
		if params.IncludeCustomerSocial {
			queryParams["includeCustomerSocial"] = "true"
		}
		if params.Keyword != "" {
			queryParams["keyword"] = params.Keyword
		}
	}

	var result types.ListResponse[types.Customer]
	err := s.client.Get("/customers", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a customer by their ID
func (s *CustomerService) GetByID(customerID int) (*types.Customer, error) {
	var result types.Customer
	err := s.client.Get(fmt.Sprintf("/customers/%d", customerID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new customer
func (s *CustomerService) Create(params *types.CustomerCreateParams) (*types.Customer, error) {
	if params.Name == "" {
		return nil, errors.NewValidationError("Customer name is required", "", nil)
	}

	var result types.Customer
	err := s.client.Post("/customers", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Search searches customers by keyword
func (s *CustomerService) Search(query string, params *types.CustomerListParams) (*types.ListResponse[types.Customer], error) {
	if params == nil {
		params = &types.CustomerListParams{}
	}
	params.Keyword = query
	return s.List(params)
}

// GetByGroup retrieves customers by group ID
func (s *CustomerService) GetByGroup(groupID int, params *types.CustomerListParams) (*types.ListResponse[types.Customer], error) {
	if params == nil {
		params = &types.CustomerListParams{}
	}
	params.GroupID = groupID
	return s.List(params)
}

// GetByContactNumber retrieves a customer by their contact number
func (s *CustomerService) GetByContactNumber(contactNumber string) (*types.Customer, error) {
	params := &types.CustomerListParams{
		ContactNumber: contactNumber,
		PageSize:      1,
	}

	result, err := s.List(params)
	if err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, nil // Return nil without error if not found
	}

	return &result.Data[0], nil
}
