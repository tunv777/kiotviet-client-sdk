package types

// Branch represents a KiotViet branch/store location
type Branch struct {
	ID            int    `json:"id"`
	Name          string `json:"branchName"`
	Address       string `json:"address,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	RetailerID    int    `json:"retailerId"`
	ModifiedDate  string `json:"modifiedDate,omitempty"`
	CreatedDate   string `json:"createdDate"`
	IsDeleted     bool   `json:"isDeleted,omitempty"`
	LocationName  string `json:"locationName,omitempty"`
	WardName      string `json:"wardName,omitempty"`
}

// BranchCreateParams represents parameters for creating a branch
type BranchCreateParams struct {
	Name          string `json:"branchName"`
	Address       string `json:"address,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	LocationName  string `json:"locationName,omitempty"`
	WardName      string `json:"wardName,omitempty"`
}

// BranchUpdateParams represents parameters for updating a branch
type BranchUpdateParams struct {
	ID            int    `json:"id"`
	Name          string `json:"branchName,omitempty"`
	Address       string `json:"address,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	LocationName  string `json:"locationName,omitempty"`
	WardName      string `json:"wardName,omitempty"`
}

// BranchListParams represents query parameters for listing branches
type BranchListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
}
