package domain

type Item struct {
	ID           int     `json:"id"`
	ClientName   string  `json:"clientName"`
	SupplierName *string `json:"supplierName"`
	SupplierSKU  *string `json:"supplierSku"`
	Quantity     int     `json:"quantity"`
	Unit         string  `json:"unit"`
	UnitPrice    *int64  `json:"unitPriceKopecks"`
	LineTotal    *int64  `json:"lineTotalKopecks"`
	ShippingETA  *string `json:"shippingEta"`
	Status       string  `json:"status"`
}

type Payer struct {
	Name    string `json:"name"`
	INN     string `json:"inn"`
	KPP     string `json:"kpp"`
	Address string `json:"address"`
	Email   string `json:"email"`
}

type Invoice struct {
	Number string `json:"number"`
}

type Order struct {
	Number        string  `json:"number"`
	PaymentStatus string  `json:"paymentStatus"`
	Payer         Payer   `json:"payer"`
	Invoice       Invoice `json:"invoice"`
	Items         []Item  `json:"items"`
}

type Summary struct {
	Matched      int
	TotalKopecks int64
}

// Summarize excludes lines without a supplier price.
func Summarize(items []Item) Summary {
	var result Summary
	for _, item := range items {
		if item.Status == "matched" && item.LineTotal != nil {
			result.Matched++
			result.TotalKopecks += *item.LineTotal
		}
	}
	return result
}
