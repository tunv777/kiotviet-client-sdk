package types

// CustomerGroupDetail represents customer group membership
type CustomerGroupDetail struct {
	ID         int `json:"id"`
	CustomerID int `json:"customerId"`
	GroupID    int `json:"groupId"`
}

// Customer represents a KiotViet customer
type Customer struct {
	ID                   int                   `json:"id"`
	Code                 string                `json:"code"`
	Name                 string                `json:"name"`
	Type                 int                   `json:"type,omitempty"`           // 0: Personal, 1: Company
	Gender               *bool                 `json:"gender,omitempty"`         // true: male, false: female
	BirthDate            string                `json:"birthDate,omitempty"`
	ContactNumber        string                `json:"contactNumber,omitempty"`
	Address              string                `json:"address,omitempty"`
	LocationName         string                `json:"locationName,omitempty"`
	WardName             string                `json:"wardName,omitempty"`
	Email                string                `json:"email,omitempty"`
	Organization         string                `json:"organization,omitempty"`
	Comments             string                `json:"comments,omitempty"`
	TaxCode              string                `json:"taxCode,omitempty"`
	Debt                 float64               `json:"debt"`
	TotalInvoiced        float64               `json:"totalInvoiced,omitempty"`
	TotalPoint           float64               `json:"totalPoint,omitempty"`
	TotalRevenue         float64               `json:"totalRevenue,omitempty"`
	RetailerID           int                   `json:"retailerId"`
	ModifiedDate         string                `json:"modifiedDate,omitempty"`
	CreatedDate          string                `json:"createdDate"`
	RewardPoint          float64               `json:"rewardPoint,omitempty"`
	PsidFacebook         int64                 `json:"psidFacebook,omitempty"`
	Groups               string                `json:"groups,omitempty"`
	BranchID             int                   `json:"branchId,omitempty"`
	CreatedBy            string                `json:"createdBy,omitempty"`
	IsActive             *bool                 `json:"isActive,omitempty"`
	CustomerGroupDetails []CustomerGroupDetail `json:"customerGroupDetails,omitempty"`
}

// CustomerCreateParams represents parameters for creating a customer
type CustomerCreateParams struct {
	Code          string `json:"code,omitempty"`
	Name          string `json:"name"`
	Gender        *bool  `json:"gender,omitempty"`
	BirthDate     string `json:"birthDate,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	Address       string `json:"address,omitempty"`
	LocationName  string `json:"locationName,omitempty"`
	WardName      string `json:"wardName,omitempty"`
	Email         string `json:"email,omitempty"`
	Comments      string `json:"comments,omitempty"`
	Organization  string `json:"organization,omitempty"`
	TaxCode       string `json:"taxCode,omitempty"`
	GroupIDs      []int  `json:"groupIds,omitempty"`
	BranchID      int    `json:"branchId,omitempty"`
}

// CustomerUpdateParams represents parameters for updating a customer
type CustomerUpdateParams struct {
	ID int `json:"id"`
	CustomerCreateParams
}

// CustomerListParams represents query parameters for listing customers
type CustomerListParams struct {
	Code                 string `url:"code,omitempty"`
	Name                 string `url:"name,omitempty"`
	ContactNumber        string `url:"contactNumber,omitempty"`
	LastModifiedFrom     string `url:"lastModifiedFrom,omitempty"`
	PageSize             int    `url:"pageSize,omitempty"`
	CurrentItem          int    `url:"currentItem,omitempty"`
	OrderBy              string `url:"orderBy,omitempty"`
	OrderDirection       string `url:"orderDirection,omitempty"`
	IncludeRemoveIds     bool   `url:"includeRemoveIds,omitempty"`
	IncludeTotal         bool   `url:"includeTotal,omitempty"`
	IncludeCustomerGroup bool   `url:"includeCustomerGroup,omitempty"`
	BirthDate            string `url:"birthDate,omitempty"`
	GroupID              int    `url:"groupId,omitempty"`
	IncludeCustomerSocial bool  `url:"includeCustomerSocial,omitempty"`
	Keyword              string `url:"keyword,omitempty"`
}
