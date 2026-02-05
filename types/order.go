package types

// OrderStatus represents order status enum
type OrderStatus int

const (
	OrderStatusDraft      OrderStatus = 1
	OrderStatusProcessing OrderStatus = 2
	OrderStatusCompleted  OrderStatus = 3
	OrderStatusCancelled  OrderStatus = 4
)

// OrderProduct represents a product in an order
type OrderProduct struct {
	ProductID     int     `json:"productId"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	Quantity      float64 `json:"quantity"`
	Price         float64 `json:"price"`
	Discount      float64 `json:"discount,omitempty"`
	DiscountRatio float64 `json:"discountRatio,omitempty"`
	Note          string  `json:"note,omitempty"`
	IsMaster      bool    `json:"isMaster"`
}

// PartnerDelivery represents delivery partner information
type PartnerDelivery struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Address       string `json:"address"`
	ContactNumber string `json:"contactNumber"`
	Email         string `json:"email"`
}

// OrderDelivery represents delivery information for an order
type OrderDelivery struct {
	DeliveryCode      string           `json:"deliveryCode"`
	Type              int              `json:"type,omitempty"`
	Price             float64          `json:"price,omitempty"`
	Receiver          string           `json:"receiver"`
	ContactNumber     string           `json:"contactNumber"`
	Address           string           `json:"address"`
	LocationID        int              `json:"locationId,omitempty"`
	LocationName      string           `json:"locationName,omitempty"`
	WardName          string           `json:"wardName,omitempty"`
	Weight            float64          `json:"weight,omitempty"`
	Length            float64          `json:"length,omitempty"`
	Width             float64          `json:"width,omitempty"`
	Height            float64          `json:"height,omitempty"`
	PartnerDeliveryID int              `json:"partnerDeliveryId,omitempty"`
	ExpectedDelivery  string           `json:"expectedDelivery,omitempty"`
	PartnerDelivery   *PartnerDelivery `json:"partnerDelivery,omitempty"`
}

// OrderPayment represents a payment for an order
type OrderPayment struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
	Status      int     `json:"status,omitempty"`
	StatusValue string  `json:"statusValue,omitempty"`
	TransDate   string  `json:"transDate"`
	BankAccount string  `json:"bankAccount,omitempty"`
	AccountID   int     `json:"accountId,omitempty"`
}

// Order represents a KiotViet order
type Order struct {
	ID            int            `json:"id"`
	Code          string         `json:"code"`
	PurchaseDate  string         `json:"purchaseDate"`
	BranchID      int            `json:"branchId"`
	BranchName    string         `json:"branchName"`
	CustomerID    int            `json:"customerId,omitempty"`
	CustomerCode  string         `json:"customerCode,omitempty"`
	CustomerName  string         `json:"customerName,omitempty"`
	Total         float64        `json:"total"`
	TotalPayment  float64        `json:"totalPayment"`
	Discount      float64        `json:"discount,omitempty"`
	DiscountRatio float64        `json:"discountRatio,omitempty"`
	Description   string         `json:"description,omitempty"`
	Status        int            `json:"status"`
	StatusValue   string         `json:"statusValue"`
	UsingCod      bool           `json:"usingCod"`
	OrderDetails  []OrderProduct `json:"orderDetails"`
	RetailerID    int            `json:"retailerId"`
	SoldByID      int            `json:"soldById,omitempty"`
	SoldByName    string         `json:"soldByName,omitempty"`
	SaleChannelID int            `json:"saleChannelId,omitempty"`
	OrderDelivery *OrderDelivery `json:"orderDelivery,omitempty"`
	Payments      []OrderPayment `json:"payments,omitempty"`
	ModifiedDate  string         `json:"modifiedDate,omitempty"`
	CreatedDate   string         `json:"createdDate"`
}

// OrderCreateProduct represents a product when creating an order
type OrderCreateProduct struct {
	ProductID     int     `json:"productId"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	IsMaster      bool    `json:"isMaster"`
	Quantity      float64 `json:"quantity"`
	Price         float64 `json:"price"`
	Discount      float64 `json:"discount,omitempty"`
	DiscountRatio float64 `json:"discountRatio,omitempty"`
	Note          string  `json:"note,omitempty"`
}

// OrderCreateDelivery represents delivery info when creating an order
type OrderCreateDelivery struct {
	Type              int              `json:"type,omitempty"`
	Price             float64          `json:"price,omitempty"`
	Receiver          string           `json:"receiver"`
	ContactNumber     string           `json:"contactNumber"`
	Address           string           `json:"address"`
	LocationID        int              `json:"locationId,omitempty"`
	LocationName      string           `json:"locationName,omitempty"`
	WardName          string           `json:"wardName,omitempty"`
	Weight            float64          `json:"weight,omitempty"`
	Length            float64          `json:"length,omitempty"`
	Width             float64          `json:"width,omitempty"`
	Height            float64          `json:"height,omitempty"`
	PartnerDeliveryID int              `json:"partnerDeliveryId,omitempty"`
	ExpectedDelivery  string           `json:"expectedDelivery,omitempty"`
	PartnerDelivery   *PartnerDelivery `json:"partnerDelivery,omitempty"`
}

// OrderCustomer represents customer info when creating an order
type OrderCustomer struct {
	ID            int    `json:"id,omitempty"`
	Code          string `json:"code,omitempty"`
	Name          string `json:"name"`
	Gender        *bool  `json:"gender,omitempty"`
	BirthDate     string `json:"birthDate,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	Address       string `json:"address,omitempty"`
	WardName      string `json:"wardName,omitempty"`
	Email         string `json:"email,omitempty"`
	Comments      string `json:"comments,omitempty"`
}

// OrderCreateParams represents parameters for creating an order
type OrderCreateParams struct {
	PurchaseDate   string               `json:"purchaseDate,omitempty"`
	BranchID       int                  `json:"branchId"`
	CustomerID     int                  `json:"customerId,omitempty"`
	Discount       float64              `json:"discount,omitempty"`
	Description    string               `json:"description,omitempty"`
	Method         string               `json:"method,omitempty"`
	TotalPayment   float64              `json:"totalPayment,omitempty"`
	AccountID      int                  `json:"accountId,omitempty"`
	MakeInvoice    bool                 `json:"makeInvoice,omitempty"`
	SaleChannelID  int                  `json:"saleChannelId,omitempty"`
	IsApplyVoucher bool                 `json:"isApplyVoucher,omitempty"`
	OrderDetails   []OrderCreateProduct `json:"orderDetails"`
	OrderDelivery  *OrderCreateDelivery `json:"orderDelivery,omitempty"`
	Customer       *OrderCustomer       `json:"customer,omitempty"`
}

// OrderUpdateParams represents parameters for updating an order
type OrderUpdateParams struct {
	ID             int                  `json:"id"`
	PurchaseDate   string               `json:"purchaseDate,omitempty"`
	BranchID       int                  `json:"branchId,omitempty"`
	CustomerID     int                  `json:"customerId,omitempty"`
	Discount       float64              `json:"discount,omitempty"`
	Description    string               `json:"description,omitempty"`
	Method         string               `json:"method,omitempty"`
	TotalPayment   float64              `json:"totalPayment,omitempty"`
	AccountID      int                  `json:"accountId,omitempty"`
	SaleChannelID  int                  `json:"saleChannelId,omitempty"`
	IsApplyVoucher bool                 `json:"isApplyVoucher,omitempty"`
	Status         OrderStatus          `json:"status,omitempty"`
	OrderDetails   []OrderCreateProduct `json:"orderDetails,omitempty"`
	OrderDelivery  *OrderCreateDelivery `json:"orderDelivery,omitempty"`
	Customer       *OrderCustomer       `json:"customer,omitempty"`
}

// OrderListParams represents query parameters for listing orders
type OrderListParams struct {
	BranchIDs            []int  `url:"branchIds,omitempty"`
	CustomerIDs          []int  `url:"customerIds,omitempty"`
	CustomerCode         string `url:"customerCode,omitempty"`
	CustomerPhone        string `url:"customerPhone,omitempty"`
	Status               []int  `url:"status,omitempty"`
	IncludePayment       bool   `url:"includePayment,omitempty"`
	IncludeOrderDelivery bool   `url:"includeOrderDelivery,omitempty"`
	LastModifiedFrom     string `url:"lastModifiedFrom,omitempty"`
	PageSize             int    `url:"pageSize,omitempty"`
	CurrentItem          int    `url:"currentItem,omitempty"`
	ToDate               string `url:"toDate,omitempty"`
	FromPurchaseDate     string `url:"fromPurchaseDate,omitempty"`
	ToPurchaseDate       string `url:"toPurchaseDate,omitempty"`
	OrderBy              string `url:"orderBy,omitempty"`
	OrderDirection       string `url:"orderDirection,omitempty"`
	CreatedDate          string `url:"createdDate,omitempty"`
	SaleChannelID        int    `url:"saleChannelId,omitempty"`
}

// OrderStatusCount represents order count by status
type OrderStatusCount struct {
	Status      int    `json:"status"`
	StatusValue string `json:"statusValue"`
	Count       int    `json:"count"`
}

// OrderListResponse represents the response for listing orders
type OrderListResponse struct {
	Total       int                `json:"total"`
	PageSize    *int               `json:"pageSize,omitempty"`
	CurrentItem *int               `json:"currentItem,omitempty"`
	Data        []Order            `json:"data"`
	Timestamp   string             `json:"timestamp,omitempty"`
	RemovedIds  []int              `json:"removedIds,omitempty"`
	StatusCount []OrderStatusCount `json:"statusCount,omitempty"`
}
