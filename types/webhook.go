package types

// WebhookType represents the type of webhook event
type WebhookType string

const (
	WebhookTypeProductUpdate   WebhookType = "product.update"
	WebhookTypeProductDelete   WebhookType = "product.delete"
	WebhookTypeCustomerUpdate  WebhookType = "customer.update"
	WebhookTypeCustomerDelete  WebhookType = "customer.delete"
	WebhookTypeOrderUpdate     WebhookType = "order.update"
	WebhookTypeInvoiceUpdate   WebhookType = "invoice.update"
	WebhookTypeStockUpdate     WebhookType = "stock.update"
	WebhookTypePriceBookUpdate WebhookType = "pricebook.update"
)

// Webhook represents a KiotViet webhook configuration
type Webhook struct {
	ID           int         `json:"id"`
	Type         WebhookType `json:"type"`
	URL          string      `json:"url"`
	IsActive     bool        `json:"isActive"`
	RetailerID   int         `json:"retailerId,omitempty"`
	CreatedDate  string      `json:"createdDate,omitempty"`
	ModifiedDate string      `json:"modifiedDate,omitempty"`
	Description  string      `json:"description,omitempty"`
	Secret       string      `json:"secret,omitempty"`
}

// WebhookCreateParams represents parameters for creating/registering a webhook
type WebhookCreateParams struct {
	Type        WebhookType `json:"type"`
	URL         string      `json:"url"`
	IsActive    *bool       `json:"isActive,omitempty"`
	Description string      `json:"description,omitempty"`
	Secret      string      `json:"secret,omitempty"`
}

// WebhookUpdateParams represents parameters for updating a webhook
type WebhookUpdateParams struct {
	ID          int         `json:"id"`
	Type        WebhookType `json:"type,omitempty"`
	URL         string      `json:"url,omitempty"`
	IsActive    *bool       `json:"isActive,omitempty"`
	Description string      `json:"description,omitempty"`
}

// WebhookDeleteParams represents parameters for deleting a webhook
type WebhookDeleteParams struct {
	Type WebhookType `json:"type"`
}

// WebhookListParams represents query parameters for listing webhooks
type WebhookListParams struct {
	PageSize    int         `url:"pageSize,omitempty"`
	CurrentItem int         `url:"currentItem,omitempty"`
	Type        WebhookType `url:"type,omitempty"`
	IsActive    *bool       `url:"isActive,omitempty"`
}
