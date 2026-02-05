package types

// BankAccount represents a KiotViet bank account
type BankAccount struct {
	ID              int     `json:"id"`
	BankName        string  `json:"bankName"`
	AccountNumber   string  `json:"accountNumber"`
	AccountHolder   string  `json:"accountHolder,omitempty"`
	BranchID        int     `json:"branchId,omitempty"`
	BranchName      string  `json:"branchName,omitempty"`
	Balance         float64 `json:"balance,omitempty"`
	Type            int     `json:"type,omitempty"`
	TypeName        string  `json:"typeName,omitempty"`
	IsActive        bool    `json:"isActive"`
	RetailerID      int     `json:"retailerId,omitempty"`
	CreatedDate     string  `json:"createdDate,omitempty"`
	ModifiedDate    string  `json:"modifiedDate,omitempty"`
	Description     string  `json:"description,omitempty"`
	BankAccountCode string  `json:"bankAccountCode,omitempty"`
}

// BankAccountListParams represents query parameters for listing bank accounts
type BankAccountListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	IsActive         *bool  `url:"isActive,omitempty"`
	BranchID         int    `url:"branchId,omitempty"`
	Type             int    `url:"type,omitempty"`
}
