package types

// User represents a KiotViet user/employee
type User struct {
	ID              int    `json:"id"`
	UserName        string `json:"userName"`
	GivenName       string `json:"givenName"`
	MobilePhone     string `json:"mobilePhone,omitempty"`
	Email           string `json:"email,omitempty"`
	IsActive        bool   `json:"isActive"`
	IsAdmin         bool   `json:"isAdmin"`
	RetailerID      int    `json:"retailerId"`
	CreatedDate     string `json:"createdDate,omitempty"`
	ModifiedDate    string `json:"modifiedDate,omitempty"`
	BranchID        int    `json:"branchId,omitempty"`
	BranchName      string `json:"branchName,omitempty"`
	Department      string `json:"department,omitempty"`
	DepartmentID    int    `json:"departmentId,omitempty"`
	IdentityCard    string `json:"identityCard,omitempty"`
	Address         string `json:"address,omitempty"`
	Gender          *bool  `json:"gender,omitempty"`
	BirthDate       string `json:"birthDate,omitempty"`
	PermissionLevel int    `json:"permissionLevel,omitempty"`
}

// UserListParams represents query parameters for listing users
type UserListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
	BranchID         int    `url:"branchId,omitempty"`
	IsActive         *bool  `url:"isActive,omitempty"`
}
