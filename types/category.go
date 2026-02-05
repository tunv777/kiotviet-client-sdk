package types

// Category represents a KiotViet product category
type Category struct {
	ID           int        `json:"categoryId"`
	Name         string     `json:"categoryName"`
	ParentID     int        `json:"parentId,omitempty"`
	RetailerID   int        `json:"retailerId"`
	ModifiedDate string     `json:"modifiedDate,omitempty"`
	CreatedDate  string     `json:"createdDate"`
	IsDeleted    bool       `json:"isDeleted,omitempty"`
	Children     []Category `json:"children,omitempty"`
}

// CategoryCreateParams represents parameters for creating a category
type CategoryCreateParams struct {
	Name     string `json:"categoryName"`
	ParentID int    `json:"parentId,omitempty"`
}

// CategoryUpdateParams represents parameters for updating a category
type CategoryUpdateParams struct {
	ID       int    `json:"categoryId"`
	Name     string `json:"categoryName,omitempty"`
	ParentID int    `json:"parentId,omitempty"`
}

// CategoryListParams represents query parameters for listing categories
type CategoryListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	HierarchicalData bool   `url:"hierarchicalData,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
}
