package resources

import (
	"context"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// WebhookService handles webhook-related API calls
type WebhookService struct {
	client *client.KiotVietClient
}

// NewWebhookService creates a new WebhookService instance
func NewWebhookService(c *client.KiotVietClient) *WebhookService {
	return &WebhookService{client: c}
}

// List retrieves a list of registered webhooks
func (s *WebhookService) List(params *types.WebhookListParams) (*types.ListResponse[types.Webhook], error) {
	return s.ListContext(context.Background(), params)
}

// ListContext retrieves a list of registered webhooks with context
func (s *WebhookService) ListContext(ctx context.Context, params *types.WebhookListParams) (*types.ListResponse[types.Webhook], error) {
	queryParams := make(map[string]string)
	if params != nil {
		if params.PageSize > 0 {
			queryParams["pageSize"] = strconv.Itoa(params.PageSize)
		}
		if params.CurrentItem > 0 {
			queryParams["currentItem"] = strconv.Itoa(params.CurrentItem)
		}
		if params.Type != "" {
			queryParams["type"] = string(params.Type)
		}
		if params.IsActive != nil {
			queryParams["isActive"] = strconv.FormatBool(*params.IsActive)
		}
	}

	var result types.ListResponse[types.Webhook]
	err := s.client.GetContext(ctx, "/webhooks", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Register registers a new webhook
func (s *WebhookService) Register(params *types.WebhookCreateParams) (*types.Webhook, error) {
	return s.RegisterContext(context.Background(), params)
}

// RegisterContext registers a new webhook with context
func (s *WebhookService) RegisterContext(ctx context.Context, params *types.WebhookCreateParams) (*types.Webhook, error) {
	var result types.Webhook
	err := s.client.PostContext(ctx, "/webhooks", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing webhook
func (s *WebhookService) Update(params *types.WebhookUpdateParams) (*types.Webhook, error) {
	return s.UpdateContext(context.Background(), params)
}

// UpdateContext updates an existing webhook with context
func (s *WebhookService) UpdateContext(ctx context.Context, params *types.WebhookUpdateParams) (*types.Webhook, error) {
	var result types.Webhook
	err := s.client.PutContext(ctx, "/webhooks", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes a webhook by type
func (s *WebhookService) Delete(webhookType types.WebhookType) error {
	return s.DeleteContext(context.Background(), webhookType)
}

// DeleteContext removes a webhook by type with context
func (s *WebhookService) DeleteContext(ctx context.Context, webhookType types.WebhookType) error {
	queryParams := map[string]string{
		"type": string(webhookType),
	}
	return s.client.DeleteContext(ctx, "/webhooks", queryParams)
}

// RegisterProductUpdate registers a webhook for product updates
func (s *WebhookService) RegisterProductUpdate(url string) (*types.Webhook, error) {
	return s.Register(&types.WebhookCreateParams{
		Type: types.WebhookTypeProductUpdate,
		URL:  url,
	})
}

// RegisterCustomerUpdate registers a webhook for customer updates
func (s *WebhookService) RegisterCustomerUpdate(url string) (*types.Webhook, error) {
	return s.Register(&types.WebhookCreateParams{
		Type: types.WebhookTypeCustomerUpdate,
		URL:  url,
	})
}

// RegisterOrderUpdate registers a webhook for order updates
func (s *WebhookService) RegisterOrderUpdate(url string) (*types.Webhook, error) {
	return s.Register(&types.WebhookCreateParams{
		Type: types.WebhookTypeOrderUpdate,
		URL:  url,
	})
}

// RegisterInvoiceUpdate registers a webhook for invoice updates
func (s *WebhookService) RegisterInvoiceUpdate(url string) (*types.Webhook, error) {
	return s.Register(&types.WebhookCreateParams{
		Type: types.WebhookTypeInvoiceUpdate,
		URL:  url,
	})
}

// RegisterStockUpdate registers a webhook for stock/inventory updates
func (s *WebhookService) RegisterStockUpdate(url string) (*types.Webhook, error) {
	return s.Register(&types.WebhookCreateParams{
		Type: types.WebhookTypeStockUpdate,
		URL:  url,
	})
}
