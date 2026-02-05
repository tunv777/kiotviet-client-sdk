package types

// SurchargeType represents the type of surcharge
type SurchargeType int

const (
	SurchargeTypeFixed      SurchargeType = 1
	SurchargeTypePercentage SurchargeType = 2
)

// Surcharge represents a KiotViet surcharge configuration
type Surcharge struct {
	ID           int           `json:"id"`
	Code         string        `json:"code,omitempty"`
	Name         string        `json:"name"`
	Type         SurchargeType `json:"type"`
	Value        float64       `json:"value"`
	IsActive     bool          `json:"isActive"`
	RetailerID   int           `json:"retailerId,omitempty"`
	CreatedDate  string        `json:"createdDate,omitempty"`
	ModifiedDate string        `json:"modifiedDate,omitempty"`
	Description  string        `json:"description,omitempty"`
}

// SurchargeListParams represents query parameters for listing surcharges
type SurchargeListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	IsActive         *bool  `url:"isActive,omitempty"`
	Name             string `url:"name,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
}

// SurchargeCreateParams represents parameters for creating a surcharge
type SurchargeCreateParams struct {
	Name        string        `json:"name"`
	Code        string        `json:"code,omitempty"`
	Type        SurchargeType `json:"type"`
	Value       float64       `json:"value"`
	IsActive    *bool         `json:"isActive,omitempty"`
	Description string        `json:"description,omitempty"`
}

// SurchargeUpdateParams represents parameters for updating a surcharge
type SurchargeUpdateParams struct {
	ID          int           `json:"id"`
	Name        string        `json:"name,omitempty"`
	Type        SurchargeType `json:"type,omitempty"`
	Value       float64       `json:"value,omitempty"`
	IsActive    *bool         `json:"isActive,omitempty"`
	Description string        `json:"description,omitempty"`
}
