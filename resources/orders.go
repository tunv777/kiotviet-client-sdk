package resources

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// OrderService handles order-related API calls
type OrderService struct {
	client *client.KiotVietClient
}

// NewOrderService creates a new OrderService instance
func NewOrderService(c *client.KiotVietClient) *OrderService {
	return &OrderService{client: c}
}

// List retrieves a list of orders with optional filtering
func (s *OrderService) List(params *types.OrderListParams) (*types.OrderListResponse, error) {
	queryParams := make(map[string]string)
	if params != nil {
		if params.PageSize > 0 {
			queryParams["pageSize"] = strconv.Itoa(params.PageSize)
		}
		if params.CurrentItem > 0 {
			queryParams["currentItem"] = strconv.Itoa(params.CurrentItem)
		}
		if len(params.BranchIDs) > 0 {
			ids := make([]string, len(params.BranchIDs))
			for i, id := range params.BranchIDs {
				ids[i] = strconv.Itoa(id)
			}
			queryParams["branchIds"] = strings.Join(ids, ",")
		}
		if len(params.CustomerIDs) > 0 {
			ids := make([]string, len(params.CustomerIDs))
			for i, id := range params.CustomerIDs {
				ids[i] = strconv.Itoa(id)
			}
			queryParams["customerIds"] = strings.Join(ids, ",")
		}
		if params.CustomerCode != "" {
			queryParams["customerCode"] = params.CustomerCode
		}
		if params.CustomerPhone != "" {
			queryParams["customerPhone"] = params.CustomerPhone
		}
		if len(params.Status) > 0 {
			statuses := make([]string, len(params.Status))
			for i, status := range params.Status {
				statuses[i] = strconv.Itoa(status)
			}
			queryParams["status"] = strings.Join(statuses, ",")
		}
		if params.IncludePayment {
			queryParams["includePayment"] = "true"
		}
		if params.IncludeOrderDelivery {
			queryParams["includeOrderDelivery"] = "true"
		}
		if params.LastModifiedFrom != "" {
			queryParams["lastModifiedFrom"] = params.LastModifiedFrom
		}
		if params.ToDate != "" {
			queryParams["toDate"] = params.ToDate
		}
		if params.FromPurchaseDate != "" {
			queryParams["fromPurchaseDate"] = params.FromPurchaseDate
		}
		if params.ToPurchaseDate != "" {
			queryParams["toPurchaseDate"] = params.ToPurchaseDate
		}
		if params.OrderBy != "" {
			queryParams["orderBy"] = params.OrderBy
		}
		if params.OrderDirection != "" {
			queryParams["orderDirection"] = params.OrderDirection
		}
		if params.CreatedDate != "" {
			queryParams["createdDate"] = params.CreatedDate
		}
		if params.SaleChannelID > 0 {
			queryParams["saleChannelId"] = strconv.Itoa(params.SaleChannelID)
		}
	}

	var result types.OrderListResponse
	err := s.client.Get("/orders", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves an order by its ID
func (s *OrderService) GetByID(orderID int) (*types.Order, error) {
	var result types.Order
	err := s.client.Get(fmt.Sprintf("/orders/%d", orderID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByCode retrieves an order by its code
func (s *OrderService) GetByCode(code string) (*types.Order, error) {
	var result types.Order
	err := s.client.Get(fmt.Sprintf("/orders/code/%s", code), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new order
func (s *OrderService) Create(params *types.OrderCreateParams) (*types.Order, error) {
	var result types.Order
	err := s.client.Post("/orders", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing order
func (s *OrderService) Update(orderID int, params *types.OrderUpdateParams) (*types.Order, error) {
	params.ID = orderID

	var result types.Order
	err := s.client.Put(fmt.Sprintf("/orders/%d", orderID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Cancel cancels an order
func (s *OrderService) Cancel(orderID int, reason string) (*types.Order, error) {
	params := &types.OrderUpdateParams{
		ID:          orderID,
		Status:      types.OrderStatusCancelled,
		Description: reason,
	}

	var result types.Order
	err := s.client.Put(fmt.Sprintf("/orders/%d", orderID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes an order
func (s *OrderService) Delete(orderID int, isVoidPayment bool) error {
	queryParams := make(map[string]string)
	if isVoidPayment {
		queryParams["IsVoidPayment"] = "true"
	}
	return s.client.Delete(fmt.Sprintf("/orders/%d", orderID), queryParams)
}

// GetByDateRange retrieves orders within a date range
func (s *OrderService) GetByDateRange(fromDate, toDate string, params *types.OrderListParams) (*types.OrderListResponse, error) {
	if params == nil {
		params = &types.OrderListParams{}
	}
	params.FromPurchaseDate = fromDate
	params.ToPurchaseDate = toDate
	return s.List(params)
}

// GetByCustomer retrieves orders by customer identifier (phone number or code)
func (s *OrderService) GetByCustomer(customerIdentifier string, params *types.OrderListParams) (*types.OrderListResponse, error) {
	if params == nil {
		params = &types.OrderListParams{}
	}

	// Check if the identifier is a phone number (all digits)
	isPhone := regexp.MustCompile(`^\d+$`).MatchString(customerIdentifier)
	if isPhone {
		params.CustomerPhone = customerIdentifier
	} else {
		params.CustomerCode = customerIdentifier
	}

	return s.List(params)
}
