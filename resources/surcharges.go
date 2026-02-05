package resources

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tunv777/kiotviet-client-sdk/client"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

// SurchargeService handles surcharge-related API calls
type SurchargeService struct {
	client *client.KiotVietClient
}

// NewSurchargeService creates a new SurchargeService instance
func NewSurchargeService(c *client.KiotVietClient) *SurchargeService {
	return &SurchargeService{client: c}
}

// List retrieves a list of surcharges with optional filtering
func (s *SurchargeService) List(params *types.SurchargeListParams) (*types.ListResponse[types.Surcharge], error) {
	return s.ListContext(context.Background(), params)
}

// ListContext retrieves a list of surcharges with context
func (s *SurchargeService) ListContext(ctx context.Context, params *types.SurchargeListParams) (*types.ListResponse[types.Surcharge], error) {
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

	var result types.ListResponse[types.Surcharge]
	err := s.client.GetContext(ctx, "/surcharges", &result, queryParams)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetByID retrieves a surcharge by its ID
func (s *SurchargeService) GetByID(surchargeID int) (*types.Surcharge, error) {
	return s.GetByIDContext(context.Background(), surchargeID)
}

// GetByIDContext retrieves a surcharge by its ID with context
func (s *SurchargeService) GetByIDContext(ctx context.Context, surchargeID int) (*types.Surcharge, error) {
	var result types.Surcharge
	err := s.client.GetContext(ctx, fmt.Sprintf("/surcharges/%d", surchargeID), &result, nil)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Create creates a new surcharge
func (s *SurchargeService) Create(params *types.SurchargeCreateParams) (*types.Surcharge, error) {
	return s.CreateContext(context.Background(), params)
}

// CreateContext creates a new surcharge with context
func (s *SurchargeService) CreateContext(ctx context.Context, params *types.SurchargeCreateParams) (*types.Surcharge, error) {
	var result types.Surcharge
	err := s.client.PostContext(ctx, "/surcharges", params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update updates an existing surcharge
func (s *SurchargeService) Update(surchargeID int, params *types.SurchargeUpdateParams) (*types.Surcharge, error) {
	return s.UpdateContext(context.Background(), surchargeID, params)
}

// UpdateContext updates an existing surcharge with context
func (s *SurchargeService) UpdateContext(ctx context.Context, surchargeID int, params *types.SurchargeUpdateParams) (*types.Surcharge, error) {
	params.ID = surchargeID

	var result types.Surcharge
	err := s.client.PutContext(ctx, fmt.Sprintf("/surcharges/%d", surchargeID), params, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete deletes a surcharge
func (s *SurchargeService) Delete(surchargeID int) error {
	return s.DeleteContext(context.Background(), surchargeID)
}

// DeleteContext deletes a surcharge with context
func (s *SurchargeService) DeleteContext(ctx context.Context, surchargeID int) error {
	return s.client.DeleteContext(ctx, fmt.Sprintf("/surcharges/%d", surchargeID), nil)
}
