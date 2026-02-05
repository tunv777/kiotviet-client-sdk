package types

// InvoiceStatus represents invoice status enum
type InvoiceStatus int

const (
	InvoiceStatusDraft      InvoiceStatus = 1
	InvoiceStatusProcessing InvoiceStatus = 2
	InvoiceStatusCompleted  InvoiceStatus = 3
	InvoiceStatusCancelled  InvoiceStatus = 4
)

// PaymentMethod represents payment method enum
type PaymentMethod int

const (
	PaymentMethodCash          PaymentMethod = 1
	PaymentMethodCard          PaymentMethod = 2
	PaymentMethodBankTransfer  PaymentMethod = 3
	PaymentMethodMobilePayment PaymentMethod = 4
	PaymentMethodMixed         PaymentMethod = 5
)

// InvoicePayment represents a payment for an invoice
type InvoicePayment struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
	Status      int     `json:"status,omitempty"`
	StatusValue string  `json:"statusValue,omitempty"`
	TransDate   string  `json:"transDate"`
	BankAccount string  `json:"bankAccount,omitempty"`
	AccountID   int     `json:"accountId,omitempty"`
	Description string  `json:"description,omitempty"`
}

// InvoiceDetail represents a product in an invoice
type InvoiceDetail struct {
	ProductID          int                        `json:"productId"`
	ProductCode        string                     `json:"productCode"`
	ProductName        string                     `json:"productName"`
	Quantity           float64                    `json:"quantity"`
	Price              float64                    `json:"price"`
	Discount           float64                    `json:"discount,omitempty"`
	DiscountRatio      float64                    `json:"discountRatio,omitempty"`
	Note               string                     `json:"note,omitempty"`
	SerialNumbers      string                     `json:"serialNumbers,omitempty"`
	ProductBatchExpire *InvoiceProductBatchExpire `json:"productBatchExpire,omitempty"`
}

// InvoiceProductBatchExpire represents batch expiration info in invoice
type InvoiceProductBatchExpire struct {
	ID              int    `json:"id"`
	ProductID       int    `json:"productId"`
	BatchName       string `json:"batchName"`
	FullNameVirgule string `json:"fullNameVirgule"`
	CreatedDate     string `json:"createdDate"`
	ExpireDate      string `json:"expireDate"`
}

// InvoiceSurcharge represents a surcharge in an invoice
type InvoiceSurcharge struct {
	ID            int     `json:"id"`
	InvoiceID     int     `json:"invoiceId,omitempty"`
	SurchargeID   int     `json:"surchargeId,omitempty"`
	SurchargeName string  `json:"surchargeName"`
	SurValue      float64 `json:"surValue,omitempty"`
	Price         float64 `json:"price,omitempty"`
	CreatedDate   string  `json:"createdDate"`
}

// InvoiceDelivery represents delivery information for an invoice
type InvoiceDelivery struct {
	DeliveryCode      string           `json:"deliveryCode"`
	Type              int              `json:"type,omitempty"`
	Status            int              `json:"status"`
	StatusValue       string           `json:"statusValue"`
	Price             float64          `json:"price,omitempty"`
	Receiver          string           `json:"receiver"`
	ContactNumber     string           `json:"contactNumber"`
	Address           string           `json:"address"`
	LocationID        int              `json:"locationId,omitempty"`
	LocationName      string           `json:"locationName,omitempty"`
	UsingPriceCod     bool             `json:"usingPriceCod"`
	PriceCodPayment   float64          `json:"priceCodPayment"`
	Weight            float64          `json:"weight,omitempty"`
	Length            float64          `json:"length,omitempty"`
	Width             float64          `json:"width,omitempty"`
	Height            float64          `json:"height,omitempty"`
	PartnerDeliveryID int              `json:"partnerDeliveryId,omitempty"`
	PartnerDelivery   *PartnerDelivery `json:"partnerDelivery,omitempty"`
}

// Invoice represents a KiotViet invoice
type Invoice struct {
	ID                     int                `json:"id"`
	Code                   string             `json:"code"`
	OrderCode              string             `json:"orderCode,omitempty"`
	PurchaseDate           string             `json:"purchaseDate"`
	BranchID               int                `json:"branchId"`
	BranchName             string             `json:"branchName"`
	CustomerID             int                `json:"customerId,omitempty"`
	CustomerCode           string             `json:"customerCode,omitempty"`
	CustomerName           string             `json:"customerName,omitempty"`
	Total                  float64            `json:"total"`
	TotalPayment           float64            `json:"totalPayment"`
	Discount               float64            `json:"discount,omitempty"`
	DiscountRatio          float64            `json:"discountRatio,omitempty"`
	Description            string             `json:"description,omitempty"`
	Status                 int                `json:"status"`
	StatusValue            string             `json:"statusValue"`
	UsingCod               bool               `json:"usingCod"`
	InvoiceDetails         []InvoiceDetail    `json:"invoiceDetails"`
	InvoiceOrderSurcharges []InvoiceSurcharge `json:"invoiceOrderSurcharges,omitempty"`
	InvoiceDelivery        *InvoiceDelivery   `json:"invoiceDelivery,omitempty"`
	Payments               []InvoicePayment   `json:"payments"`
	RetailerID             int                `json:"retailerId"`
	SoldByID               int                `json:"soldById,omitempty"`
	SoldByName             string             `json:"soldByName,omitempty"`
	SaleChannelID          int                `json:"saleChannelId,omitempty"`
	ModifiedDate           string             `json:"modifiedDate,omitempty"`
	CreatedDate            string             `json:"createdDate"`
	OrderID                int                `json:"orderId,omitempty"`
}

// InvoiceCreateDetail represents a product when creating an invoice
type InvoiceCreateDetail struct {
	ProductID     int     `json:"productId"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	Quantity      float64 `json:"quantity"`
	Price         float64 `json:"price"`
	Discount      float64 `json:"discount,omitempty"`
	DiscountRatio float64 `json:"discountRatio,omitempty"`
	Note          string  `json:"note,omitempty"`
	SerialNumbers string  `json:"serialNumbers,omitempty"`
}

// InvoiceCreateDelivery represents delivery info when creating an invoice
type InvoiceCreateDelivery struct {
	Type              int              `json:"type,omitempty"`
	Status            int              `json:"status"`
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

// InvoiceCustomer represents customer info when creating an invoice
type InvoiceCustomer struct {
	ID            int    `json:"id,omitempty"`
	Code          string `json:"code,omitempty"`
	Name          string `json:"name"`
	Gender        *bool  `json:"gender,omitempty"`
	BirthDate     string `json:"birthDate,omitempty"`
	ContactNumber string `json:"contactNumber,omitempty"`
	Address       string `json:"address,omitempty"`
	Email         string `json:"email,omitempty"`
	Comment       string `json:"comment,omitempty"`
}

// InvoiceCreateSurcharge represents a surcharge when creating an invoice
type InvoiceCreateSurcharge struct {
	ID    int     `json:"id"`
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}

// InvoiceCreateParams represents parameters for creating an invoice
type InvoiceCreateParams struct {
	BranchID       int                      `json:"branchId"`
	PurchaseDate   string                   `json:"purchaseDate,omitempty"`
	CustomerID     int                      `json:"customerId,omitempty"`
	Discount       float64                  `json:"discount,omitempty"`
	TotalPayment   float64                  `json:"totalPayment"`
	Method         string                   `json:"method,omitempty"`
	AccountID      int                      `json:"accountId,omitempty"`
	UsingCod       bool                     `json:"usingCod,omitempty"`
	SoldByID       int                      `json:"soldById,omitempty"`
	OrderID        int                      `json:"orderId,omitempty"`
	SaleChannelID  int                      `json:"saleChannelId,omitempty"`
	IsApplyVoucher bool                     `json:"isApplyVoucher,omitempty"`
	InvoiceDetails []InvoiceCreateDetail    `json:"invoiceDetails"`
	DeliveryDetail *InvoiceCreateDelivery   `json:"deliveryDetail,omitempty"`
	Customer       *InvoiceCustomer         `json:"customer,omitempty"`
	Surcharges     []InvoiceCreateSurcharge `json:"surchages,omitempty"`
}

// InvoiceUpdateParams represents parameters for updating an invoice
type InvoiceUpdateParams struct {
	ID             int                      `json:"id"`
	BranchID       int                      `json:"branchId,omitempty"`
	PurchaseDate   string                   `json:"purchaseDate,omitempty"`
	CustomerID     int                      `json:"customerId,omitempty"`
	Discount       float64                  `json:"discount,omitempty"`
	TotalPayment   float64                  `json:"totalPayment,omitempty"`
	Method         string                   `json:"method,omitempty"`
	AccountID      int                      `json:"accountId,omitempty"`
	UsingCod       bool                     `json:"usingCod,omitempty"`
	SoldByID       int                      `json:"soldById,omitempty"`
	SaleChannelID  int                      `json:"saleChannelId,omitempty"`
	IsApplyVoucher bool                     `json:"isApplyVoucher,omitempty"`
	Status         InvoiceStatus            `json:"status,omitempty"`
	Description    string                   `json:"description,omitempty"`
	InvoiceDetails []InvoiceCreateDetail    `json:"invoiceDetails,omitempty"`
	DeliveryDetail *InvoiceCreateDelivery   `json:"deliveryDetail,omitempty"`
	Customer       *InvoiceCustomer         `json:"customer,omitempty"`
	Surcharges     []InvoiceCreateSurcharge `json:"surchages,omitempty"`
}

// InvoiceListParams represents query parameters for listing invoices
type InvoiceListParams struct {
	BranchIDs              []int  `url:"branchIds,omitempty"`
	CustomerIDs            []int  `url:"customerIds,omitempty"`
	CustomerCode           string `url:"customerCode,omitempty"`
	CustomerPhone          string `url:"customerPhone,omitempty"`
	Status                 []int  `url:"status,omitempty"`
	IncludePayment         bool   `url:"includePayment,omitempty"`
	IncludeInvoiceDelivery bool   `url:"includeInvoiceDelivery,omitempty"`
	LastModifiedFrom       string `url:"lastModifiedFrom,omitempty"`
	PageSize               int    `url:"pageSize,omitempty"`
	CurrentItem            int    `url:"currentItem,omitempty"`
	ToDate                 string `url:"toDate,omitempty"`
	FromPurchaseDate       string `url:"fromPurchaseDate,omitempty"`
	ToPurchaseDate         string `url:"toPurchaseDate,omitempty"`
	OrderBy                string `url:"orderBy,omitempty"`
	OrderDirection         string `url:"orderDirection,omitempty"`
	OrderID                int    `url:"orderId,omitempty"`
	CreatedDate            string `url:"createdDate,omitempty"`
}

// InvoiceStatusCount represents invoice count by status
type InvoiceStatusCount struct {
	Status      int    `json:"status"`
	StatusValue string `json:"statusValue"`
	Count       int    `json:"count"`
}

// InvoiceListResponse represents the response for listing invoices
type InvoiceListResponse struct {
	Total       int                  `json:"total"`
	PageSize    *int                 `json:"pageSize,omitempty"`
	CurrentItem *int                 `json:"currentItem,omitempty"`
	Data        []Invoice            `json:"data"`
	Timestamp   string               `json:"timestamp,omitempty"`
	RemovedIds  []int                `json:"removedIds,omitempty"`
	StatusCount []InvoiceStatusCount `json:"statusCount,omitempty"`
}
