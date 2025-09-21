package mexc

// API base URL
const APIBaseURL = "https://futures.mexc.com/api/v1"

// Endpoints map (TS: ENDPOINTS as const)
var Endpoints = struct {
	SubmitOrder           string
	CancelOrder           string
	CancelOrderByExternal string
	CancelAllOrders       string
	OrderHistory          string
	OrderDeals            string
	GetOrder              string
	GetOrderByExternalID  string
	RiskLimit             string
	FeeRate               string
	AccountAsset          string
	OpenPositions         string
	PositionHistory       string
	Ticker                string
	ContractDetail        string
	ContractDepth         string
}{
	SubmitOrder:           "/private/order/submit",
	CancelOrder:           "/private/order/cancel",
	CancelOrderByExternal: "/private/order/cancel_with_external",
	CancelAllOrders:       "/private/order/cancel_all",
	OrderHistory:          "/private/order/list/history_orders",
	OrderDeals:            "/private/order/list/order_deals",
	GetOrder:              "/private/order/get",
	GetOrderByExternalID:  "/private/order/external",
	RiskLimit:             "/private/account/risk_limit",
	FeeRate:               "/private/account/contract/fee_rate",
	AccountAsset:          "/private/account/asset",
	OpenPositions:         "/private/position/open_positions",
	PositionHistory:       "/private/position/list/history_positions",
	Ticker:                "/contract/ticker",
	ContractDetail:        "/contract/detail",
	ContractDepth:         "/contract/depth",
}

// DefaultHeaders (TS: DEFAULT_HEADERS as const)
var DefaultHeaders = map[string]string{
	"accept":             "*/*",
	"accept-language":    "en-US,en;q=0.9,ru;q=0.8,it;q=0.7,la;q=0.6,vi;q=0.5,lb;q=0.4",
	"cache-control":      "no-cache",
	"content-type":       "application/json",
	"dnt":                "1",
	"language":           "English",
	"origin":             "https://www.mexc.com",
	"pragma":             "no-cache",
	"priority":           "u=1, i",
	"referer":            "https://www.mexc.com/",
	"sec-ch-ua":          `"Chromium";v="136", "Google Chrome";v="136", "Not.A/Brand";v="99"`,
	"sec-ch-ua-mobile":   "?0",
	"sec-ch-ua-platform": `"macOS"`,
	"sec-fetch-dest":     "empty",
	"sec-fetch-mode":     "cors",
	"sec-fetch-site":     "same-site",
	"user-agent":         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36",
	"x-language":         "en-US",
}
