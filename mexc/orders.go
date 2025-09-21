package mexc

import "encoding/json"

// ---- Order history ----

type OrderHistoryParams struct {
	Category int    `json:"category"`
	PageNum  int    `json:"page_num"`
	PageSize int    `json:"page_size"`
	States   int    `json:"states"`
	Symbol   string `json:"symbol"`
}

type Order struct {
	ID         string  `json:"id"`
	Symbol     string  `json:"symbol"`
	Side       int     `json:"side"`
	Type       string  `json:"type"`
	Vol        float64 `json:"vol"`
	Price      string  `json:"price"` // TS: string
	Leverage   float64 `json:"leverage"`
	Status     string  `json:"status"`
	CreateTime int64   `json:"createTime"`
	UpdateTime int64   `json:"updateTime"`
}

type OrderHistoryResponse struct {
	Success bool `json:"success"`
	Code    int  `json:"code"`
	Data    struct {
		Orders []Order `json:"orders"`
		Total  int     `json:"total"`
	} `json:"data"`
}

// ---- Order deals ----

type OrderDealsParams struct {
	Symbol    string `json:"symbol"`
	StartTime *int64 `json:"start_time,omitempty"` // optional (ms)
	EndTime   *int64 `json:"end_time,omitempty"`   // optional (ms)
	PageNum   int    `json:"page_num"`
	PageSize  int    `json:"page_size"`
}

type OrderDeal struct {
	ID          int64  `json:"id"`
	Symbol      string `json:"symbol"`
	Side        int    `json:"side"` // 1 open long, 2 close short, 3 open short, 4 close long
	Vol         string `json:"vol"`  // TS: string
	Price       string `json:"price"`
	Fee         string `json:"fee"`
	FeeCurrency string `json:"feeCurrency"`
	Profit      string `json:"profit"`
	IsTaker     bool   `json:"isTaker"`
	Category    int    `json:"category"` // 1 limit, 2 system take-over, 3 close, 4 ADL
	OrderID     int64  `json:"orderId"`
	Timestamp   int64  `json:"timestamp"` // ms
}

type OrderDealsResponse struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Data    []OrderDeal `json:"data"`
}

// ---- Cancel orders ----

type CancelOrderResult struct {
	OrderID   int64  `json:"orderId"`
	ErrorCode int    `json:"errorCode"` // 0 = success
	ErrorMsg  string `json:"errorMsg"`
}

type CancelOrderResponse struct {
	Success bool                `json:"success"`
	Code    int                 `json:"code"`
	Data    []CancelOrderResult `json:"data"`
}

type CancelOrderByExternalIdRequest struct {
	Symbol      string `json:"symbol"`
	ExternalOID string `json:"externalOid"`
}

type CancelOrderByExternalIdResponse struct {
	Success bool `json:"success"`
	Code    int  `json:"code"`
	Data    *struct {
		Symbol      string `json:"symbol"`
		ExternalOID string `json:"externalOid"`
	} `json:"data,omitempty"`
}

type CancelAllOrdersRequest struct {
	Symbol *string `json:"symbol,omitempty"` // optional
}

type CancelAllOrdersResponse struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"` // TS: any
}

// ---- Submit order (/api/v1/private/order/submit) ----

type SubmitOrderRequest struct {
	Symbol          string   `json:"symbol"`                    // mandatory
	Price           float64  `json:"price"`                     // mandatory
	Vol             float64  `json:"vol"`                       // mandatory
	Leverage        *int     `json:"leverage,omitempty"`        // optional (isolated)
	Side            int      `json:"side"`                      // 1,2,3,4
	Type            int      `json:"type"`                      // 1..6
	OpenType        int      `json:"openType"`                  // 1=isolated, 2=cross
	PositionID      *int64   `json:"positionId,omitempty"`      // optional
	ExternalOID     *string  `json:"externalOid,omitempty"`     // optional
	StopLossPrice   *float64 `json:"stopLossPrice,omitempty"`   // optional
	TakeProfitPrice *float64 `json:"takeProfitPrice,omitempty"` // optional
	PositionMode    *int     `json:"positionMode,omitempty"`    // optional (1 hedge, 2 one-way)
	ReduceOnly      *bool    `json:"reduceOnly,omitempty"`      // optional
}

type SubmitOrderResponse struct {
	Success bool    `json:"success"`
	Code    int     `json:"code"`
	Message *string `json:"message,omitempty"`
	Data    *int64  `json:"data,omitempty"` // Order ID as number

	// Биржа может присылать служебное поле `_extend`, которого нет в TS-типе.
	// Добавляем его, чтобы не падать на декодировании.
	Extend json.RawMessage `json:"_extend,omitempty"`
}

// ---- Get order by ID ----

type GetOrderResponse struct {
	Success bool `json:"success"`
	Code    int  `json:"code"`
	Data    struct {
		OrderID      string  `json:"orderId"`
		Symbol       string  `json:"symbol"`
		PositionID   int64   `json:"positionId"`
		Price        float64 `json:"price"`
		Vol          float64 `json:"vol"`
		Leverage     float64 `json:"leverage"`
		Side         int     `json:"side"`      // 1,2,3,4
		Category     int     `json:"category"`  // 1..4
		OrderType    int     `json:"orderType"` // 1..6
		DealAvgPrice float64 `json:"dealAvgPrice"`
		DealVol      float64 `json:"dealVol"`
		OrderMargin  float64 `json:"orderMargin"`
		TakerFee     float64 `json:"takerFee"`
		MakerFee     float64 `json:"makerFee"`
		Profit       float64 `json:"profit"`
		FeeCurrency  string  `json:"feeCurrency"`
		OpenType     int     `json:"openType"` // 1 isolated, 2 cross
		State        int     `json:"state"`    // 1..5
		ExternalOID  string  `json:"externalOid"`
		ErrorCode    int     `json:"errorCode"`
		UsedMargin   float64 `json:"usedMargin"`
		CreateTime   int64   `json:"createTime"`
		UpdateTime   int64   `json:"updateTime"`
	} `json:"data"`
}
