package types

// ProductInventory represents inventory information for a product at a branch
type ProductInventory struct {
	BranchID    int     `json:"branchId"`
	BranchName  string  `json:"branchName"`
	OnHand      float64 `json:"onHand"`
	Reserved    float64 `json:"reserved"`
	Available   float64 `json:"available"`
	OnOrder     float64 `json:"onOrder,omitempty"`
	MinQuantity float64 `json:"minQuantity,omitempty"`
	MaxQuantity float64 `json:"maxQuantity,omitempty"`
	Cost        float64 `json:"cost,omitempty"`
}

// ProductAttribute represents a product attribute
type ProductAttribute struct {
	ProductID      int    `json:"productId"`
	AttributeName  string `json:"attributeName"`
	AttributeValue string `json:"attributeValue"`
}

// ProductSerial represents a serial number for a product
type ProductSerial struct {
	ProductID    int    `json:"productId"`
	SerialNumber string `json:"serialNumber"`
	Status       int    `json:"status"`
	BranchID     int    `json:"branchId"`
	Quantity     int    `json:"quantity,omitempty"`
	CreatedDate  string `json:"createdDate"`
	ModifiedDate string `json:"modifiedDate,omitempty"`
}

// ProductBatchExpire represents batch expiration information
type ProductBatchExpire struct {
	ProductID       int     `json:"productId"`
	OnHand          float64 `json:"onHand"`
	BatchName       string  `json:"batchName"`
	ExpireDate      string  `json:"expireDate"`
	FullNameVirgule string  `json:"fullNameVirgule"`
	BranchID        int     `json:"branchId"`
}

// ProductWarranty represents warranty information
type ProductWarranty struct {
	ID           int    `json:"id"`
	Description  string `json:"description"`
	NumberTime   int    `json:"numberTime"`
	TimeType     int    `json:"timeType"`
	WarrantyType int    `json:"warrantyType"`
	ProductID    int    `json:"productId"`
	RetailerID   int    `json:"retailerId"`
	CreatedBy    int    `json:"createdBy,omitempty"`
	CreatedDate  string `json:"createdDate,omitempty"`
	ModifiedDate string `json:"modifiedDate,omitempty"`
}

// ProductPriceBook represents price book information for a product
type ProductPriceBook struct {
	PriceBookID   int     `json:"priceBookId"`
	PriceBookName string  `json:"priceBookName"`
	ProductID     int     `json:"productId"`
	IsActive      bool    `json:"isActive"`
	StartDate     string  `json:"startDate,omitempty"`
	EndDate       string  `json:"endDate,omitempty"`
	Price         float64 `json:"price"`
}

// ProductFormula represents formula/material information
type ProductFormula struct {
	MaterialID       int     `json:"materialId"`
	MaterialCode     string  `json:"materialCode"`
	MaterialName     string  `json:"materialName"`
	MaterialFullName string  `json:"materialFullName"`
	Quantity         float64 `json:"quantity"`
	BasePrice        float64 `json:"basePrice"`
	ProductID        int     `json:"productId,omitempty"`
}

// Product represents a KiotViet product
type Product struct {
	ID                   int                  `json:"id"`
	Code                 string               `json:"code"`
	Name                 string               `json:"name"`
	FullName             string               `json:"fullName"`
	Description          string               `json:"description,omitempty"`
	BasePrice            float64              `json:"basePrice"`
	RetailPrice          float64              `json:"retailPrice,omitempty"`
	CategoryName         string               `json:"categoryName,omitempty"`
	CategoryID           int                  `json:"categoryId,omitempty"`
	AllowsSale           bool                 `json:"allowsSale"`
	Unit                 string               `json:"unit,omitempty"`
	ConversionValue      float64              `json:"conversionValue,omitempty"`
	Type                 int                  `json:"type,omitempty"`
	OrderTemplate        string               `json:"orderTemplate,omitempty"`
	IsDeleted            bool                 `json:"isDeleted,omitempty"`
	RetailerID           int                  `json:"retailerId,omitempty"`
	IsProductFormula     bool                 `json:"isProductFormula,omitempty"`
	IsLotSerialControl   bool                 `json:"isLotSerialControl,omitempty"`
	IsBatchExpireControl bool                 `json:"isBatchExpireControl,omitempty"`
	Inventories          []ProductInventory   `json:"inventories,omitempty"`
	Attributes           []ProductAttribute   `json:"attributes,omitempty"`
	ProductSerials       []ProductSerial      `json:"productSerials,omitempty"`
	ProductBatchExpires  []ProductBatchExpire `json:"productBatchExpires,omitempty"`
	ProductWarranties    []ProductWarranty    `json:"productWarranties,omitempty"`
	PriceBooks           []ProductPriceBook   `json:"priceBooks,omitempty"`
	ProductFormulas      []ProductFormula     `json:"productFormulas,omitempty"`
	ModifiedDate         string               `json:"modifiedDate"`
	CreatedDate          string               `json:"createdDate"`
	HasVariants          bool                 `json:"hasVariants"`
	IsActive             bool                 `json:"isActive"`
	IsRewardPoint        bool                 `json:"isRewardPoint"`
	Weight               float64              `json:"weight,omitempty"`
	MasterProductID      int                  `json:"masterProductId,omitempty"`
	MasterCode           string               `json:"masterCode,omitempty"`
	MasterName           string               `json:"masterName,omitempty"`
	BrandID              int                  `json:"brandId,omitempty"`
	BrandName            string               `json:"brandName,omitempty"`
	Images               []string             `json:"images,omitempty"`
	Barcode              string               `json:"barcode,omitempty"`
	Status               int                  `json:"status,omitempty"`
}

// ProductCreateParams represents parameters for creating a product
type ProductCreateParams struct {
	Code             string `json:"code,omitempty"`
	Name             string `json:"name"`
	FullName         string `json:"fullName,omitempty"`
	CategoryID       int    `json:"categoryId,omitempty"`
	Type             int    `json:"type,omitempty"`
	IsProductFormula bool   `json:"isProductFormula,omitempty"`
	BasePrice        float64 `json:"basePrice"`
	Unit             string `json:"unit,omitempty"`
	AllowsSale       *bool  `json:"allowsSale,omitempty"`
	Description      string `json:"description,omitempty"`
	HasVariants      bool   `json:"hasVariants,omitempty"`
	IsActive         *bool  `json:"isActive,omitempty"`
	Attributes       []struct {
		AttributeName  string `json:"attributeName"`
		AttributeValue string `json:"attributeValue"`
	} `json:"attributes,omitempty"`
	Barcode         string  `json:"barcode,omitempty"`
	BrandID         int     `json:"brandId,omitempty"`
	Weight          float64 `json:"weight,omitempty"`
	IsRewardPoint   bool    `json:"isRewardPoint,omitempty"`
	IsProductSerial bool    `json:"isProductSerial,omitempty"`
	MasterUnitID    int     `json:"masterUnitId,omitempty"`
	ConversionValue float64 `json:"conversionValue,omitempty"`
	Inventories     []struct {
		BranchID   int     `json:"branchId"`
		BranchName string  `json:"branchName,omitempty"`
		OnHand     float64 `json:"onHand,omitempty"`
		Cost       float64 `json:"cost,omitempty"`
	} `json:"inventories,omitempty"`
	Images []string `json:"images,omitempty"`
}

// ProductUpdateParams represents parameters for updating a product
type ProductUpdateParams struct {
	ID int `json:"id"`
	ProductCreateParams
}

// ProductListParams represents query parameters for listing products
type ProductListParams struct {
	PageSize         int    `url:"pageSize,omitempty"`
	CurrentItem      int    `url:"currentItem,omitempty"`
	Code             string `url:"code,omitempty"`
	Name             string `url:"name,omitempty"`
	CategoryID       int    `url:"categoryId,omitempty"`
	LastModifiedFrom string `url:"lastModifiedFrom,omitempty"`
	OrderBy          string `url:"orderBy,omitempty"`
	OrderDirection   string `url:"orderDirection,omitempty"`
	IncludeRemoveIds bool   `url:"includeRemoveIds,omitempty"`
	IncludeInventory bool   `url:"includeInventory,omitempty"`
	IncludePriceBook bool   `url:"includePriceBook,omitempty"`
	BranchID         int    `url:"branchId,omitempty"`
	Barcode          string `url:"barcode,omitempty"`
}
