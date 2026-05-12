package billing

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Path is the GET endpoint for billing records.
const Path = "/openapi/v1/billing/bill/list"

// Doer is the minimum interface from the root package the service uses.
type Doer interface {
	Get(ctx context.Context, path string, query url.Values, out any) error
	Post(ctx context.Context, path string, body, out any) error
	PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error)
}

// CycleType is the granularity for bill aggregation.
type CycleType string

// Documented cycle types.
const (
	CycleHour  CycleType = "Hour"
	CycleDay   CycleType = "Day"
	CycleWeek  CycleType = "Week"
	CycleMonth CycleType = "Month"
)

// ProductCategory selects which product line to query.
type ProductCategory string

// Documented categories.
const (
	CategorySummary ProductCategory = "summary" // aggregated bill
	CategoryLLM     ProductCategory = "llm"     // large language model
)

// ListBillsOptions narrows a billing query.
type ListBillsOptions struct {
	CycleType       CycleType       // required by docs
	ProductCategory ProductCategory // required by docs
	ProductName     string          // optional; supports fuzzy match
	StartTime       int64           // unix seconds; 0 = unset
	EndTime         int64           // unix seconds; 0 = unset
	OwnerID         string          // optional instance ID
}

// Bill is a single billing record.
type Bill struct {
	UserID           string `json:"userId"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	BillingMethod    string `json:"billingMethod"`
	ProductName      string `json:"productName"`
	Category         string `json:"category"`
	OwnerID          string `json:"ownerID"`
	BillNum0         string `json:"billNum0"` // LLM: input tokens
	BillNum1         string `json:"billNum1"` // LLM: output tokens
	BasePrice0       string `json:"basePrice0"`
	BasePrice1       string `json:"basePrice1"`
	DiscountPrice0   string `json:"discountPrice0"` // LLM: input price/M
	DiscountPrice1   string `json:"discountPrice1"` // LLM: output price/M
	Amount           string `json:"amount"`
	VoucherAmount    string `json:"voucherAmount"`
	PayAmount        string `json:"payAmount"`
	PayAmountDisplay string `json:"payAmountDisplay"`
	PricePrecision   string `json:"pricePrecision"`
	ProductID        string `json:"productId"`
}

// BillList is the wrapper returned by GET /billing/bill/list.
type BillList struct {
	Bills []Bill `json:"bills"`
}

// Service is the billing API surface.
type Service struct{ doer Doer }

// New constructs a Service bound to the given client.
func New(d Doer) *Service { return &Service{doer: d} }

// List calls GET /openapi/v1/billing/bill/list.
func (s *Service) List(ctx context.Context, opts *ListBillsOptions) (*BillList, error) {
	q := url.Values{}
	if opts != nil {
		if opts.CycleType != "" {
			q.Set("cycleType", string(opts.CycleType))
		}
		if opts.ProductCategory != "" {
			q.Set("productCategory", string(opts.ProductCategory))
		}
		if opts.ProductName != "" {
			q.Set("productName", opts.ProductName)
		}
		if opts.StartTime > 0 {
			q.Set("startTime", strconv.FormatInt(opts.StartTime, 10))
		}
		if opts.EndTime > 0 {
			q.Set("endTime", strconv.FormatInt(opts.EndTime, 10))
		}
		if opts.OwnerID != "" {
			q.Set("ownerId", opts.OwnerID)
		}
	}
	var out BillList
	if err := s.doer.Get(ctx, Path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
