package types

// ListResponse is a generic response structure for list endpoints
type ListResponse[T any] struct {
	Total       int    `json:"total"`
	PageSize    *int   `json:"pageSize,omitempty"`
	CurrentItem *int   `json:"currentItem,omitempty"`
	Data        []T    `json:"data"`
	Timestamp   string `json:"timestamp,omitempty"`
	RemovedIds  []int  `json:"removedIds,omitempty"`
}

// ErrorStatus represents the error status from KiotViet API
type ErrorStatus struct {
	ErrorCode string `json:"errorCode"`
	Message   string `json:"message"`
}

// ErrorResponse represents an error response from KiotViet API
type ErrorResponse struct {
	ResponseStatus ErrorStatus `json:"responseStatus"`
}

// ClientConfig holds the configuration for the KiotViet client
type ClientConfig struct {
	ClientID     string
	ClientSecret string
	RetailerName string
	BaseURL      string
	TokenURL     string
	APIVersion   string
	Timeout      int // in milliseconds
}

// TokenResponse represents the OAuth token response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // seconds
	TokenType   string `json:"token_type"`
}

// ListParams represents common pagination parameters
type ListParams struct {
	PageSize    int    `url:"pageSize,omitempty"`
	CurrentItem int    `url:"currentItem,omitempty"`
	OrderBy     string `url:"orderBy,omitempty"`
	OrderDir    string `url:"orderDirection,omitempty"`
}
