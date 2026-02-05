package types

// PriceBook represents a KiotViet price book
type PriceBook struct {
	ID           int     `json:"id"`
	Code         string  `json:"code,omitempty"`
	Name         string  `json:"name"`
	IsActive     bool    `json:"isActive"`
	IsGlobal     bool    `json:"isGlobal,omitempty"`
	StartDate    string  `json:"startDate,omitempty"`
	EndDate      string  `json:"endDate,omitempty"`
	RetailerID   int     `json:"retailerId,omitempty"`
	CreatedDate  string  `json:"createdDate,omitempty"`
	ModifiedDate string  `json:"modifiedDate,omitempty"`
	Description  string  `json:"description,omitempty"`
	BranchIDs    []int   `json:"branchIds,omitempty"`
	Priority     int     `json:"priority,omitempty"`
}

// PriceBookDetail represents a product price in a price book
type PriceBookDetail struct {
	PriceBookID   int     `json:"priceBookId"`
	PriceBookName string  `json:"priceBookName,omitempty"`
	ProductID     int     `json:"productId"`
	ProductCode   string  `json:"productCode,omitempty"`
	ProductName   string  `json:"productName,omitempty"`
	Price         float64 `json:"price"`
	IsActive      bool    `json:"isActive"`
	StartDate     string  `json:"startDate,omitempty"`
	EndDate       string  `json:"endDate,omitempty"`
}

// PriceBookListParams represents query parameters for listing price books
type PriceBookListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	IsActive         *bool  `url:"isActive,omitempty"`
	Name             string `url:"name,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
}

// PriceBookDetailListParams represents query parameters for listing price book details
type PriceBookDetailListParams struct {
	PageSize    int    `url:"pageSize,omitempty"`
	CurrentItem int    `url:"currentItem,omitempty"`
	PriceBookID int    `url:"priceBookId,omitempty"`
	ProductID   int    `url:"productId,omitempty"`
	ProductCode string `url:"productCode,omitempty"`
}

// PriceBookCreateParams represents parameters for creating a price book
type PriceBookCreateParams struct {
	Name        string `json:"name"`
	Code        string `json:"code,omitempty"`
	IsActive    *bool  `json:"isActive,omitempty"`
	StartDate   string `json:"startDate,omitempty"`
	EndDate     string `json:"endDate,omitempty"`
	Description string `json:"description,omitempty"`
	BranchIDs   []int  `json:"branchIds,omitempty"`
	Priority    int    `json:"priority,omitempty"`
}

// PriceBookUpdateParams represents parameters for updating a price book
type PriceBookUpdateParams struct {
	ID          int    `json:"id"`
	Name        string `json:"name,omitempty"`
	IsActive    *bool  `json:"isActive,omitempty"`
	StartDate   string `json:"startDate,omitempty"`
	EndDate     string `json:"endDate,omitempty"`
	Description string `json:"description,omitempty"`
	BranchIDs   []int  `json:"branchIds,omitempty"`
	Priority    int    `json:"priority,omitempty"`
}

// PriceBookDetailCreateParams represents parameters for adding product to price book
type PriceBookDetailCreateParams struct {
	PriceBookID int     `json:"priceBookId"`
	ProductID   int     `json:"productId"`
	Price       float64 `json:"price"`
	StartDate   string  `json:"startDate,omitempty"`
	EndDate     string  `json:"endDate,omitempty"`
}
