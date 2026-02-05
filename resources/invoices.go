package resources

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// InvoiceService handles invoice-related API calls
type InvoiceService struct {
	client *client.KiotVietClient
}

// NewInvoiceService creates a new InvoiceService instance
func NewInvoiceService(c *client.KiotVietClient) *InvoiceService {
	return &InvoiceService{client: c}
}

// List retrieves a list of invoices with optional filtering
func (s *InvoiceService) List(params *types.InvoiceListParams) (*types.InvoiceListResponse, error) {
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
		if params.IncludeInvoiceDelivery {
			queryParams["includeInvoiceDelivery"] = "true"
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
		if params.OrderID > 0 {
			queryParams["orderId"] = strconv.Itoa(params.OrderID)
		}
		if params.CreatedDate != "" {
			queryParams["createdDate"] = params.CreatedDate
		}
	}

	var result types.InvoiceListResponse
	err := s.client.Get("/invoices", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves an invoice by its ID
func (s *InvoiceService) GetByID(invoiceID int) (*types.Invoice, error) {
	var result types.Invoice
	err := s.client.Get(fmt.Sprintf("/invoices/%d", invoiceID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByCode retrieves an invoice by its code
func (s *InvoiceService) GetByCode(code string) (*types.Invoice, error) {
	var result types.Invoice
	err := s.client.Get(fmt.Sprintf("/invoices/code/%s", code), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new invoice
func (s *InvoiceService) Create(params *types.InvoiceCreateParams) (*types.Invoice, error) {
	var result types.Invoice
	err := s.client.Post("/invoices", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing invoice
func (s *InvoiceService) Update(invoiceID int, params *types.InvoiceUpdateParams) (*types.Invoice, error) {
	params.ID = invoiceID

	var result types.Invoice
	err := s.client.Put(fmt.Sprintf("/invoices/%d", invoiceID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Cancel cancels an invoice
func (s *InvoiceService) Cancel(invoiceID int, reason string) (*types.Invoice, error) {
	params := &types.InvoiceUpdateParams{
		ID:          invoiceID,
		Status:      types.InvoiceStatusCancelled,
		Description: reason,
	}

	var result types.Invoice
	err := s.client.Put(fmt.Sprintf("/invoices/%d", invoiceID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes/voids an invoice
func (s *InvoiceService) Delete(invoiceID int, isVoidPayment bool) error {
	queryParams := map[string]string{
		"id": strconv.Itoa(invoiceID),
	}
	if isVoidPayment {
		queryParams["isVoidPayment"] = "true"
	}
	return s.client.Delete("/invoices", queryParams)
}

// GetByDateRange retrieves invoices within a date range
func (s *InvoiceService) GetByDateRange(fromDate, toDate string, params *types.InvoiceListParams) (*types.InvoiceListResponse, error) {
	if params == nil {
		params = &types.InvoiceListParams{}
	}
	params.FromPurchaseDate = fromDate
	params.ToPurchaseDate = toDate
	return s.List(params)
}

// GetByCustomer retrieves invoices by customer identifier (phone number or code)
func (s *InvoiceService) GetByCustomer(customerIdentifier string, params *types.InvoiceListParams) (*types.InvoiceListResponse, error) {
	if params == nil {
		params = &types.InvoiceListParams{}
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

// GetByOrder retrieves invoices by order ID
func (s *InvoiceService) GetByOrder(orderID int, params *types.InvoiceListParams) (*types.InvoiceListResponse, error) {
	if params == nil {
		params = &types.InvoiceListParams{}
	}
	params.OrderID = orderID
	return s.List(params)
}
