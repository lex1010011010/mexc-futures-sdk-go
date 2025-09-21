package mexc

// RiskLimit represents risk limit information
type RiskLimit struct {
	Symbol          string  `json:"symbol"`
	Level           int     `json:"level"`
	MaxLeverage     int     `json:"maxLeverage"`
	RiskLimit       float64 `json:"riskLimit"`
	MaintMarginRate float64 `json:"maintMarginRate"`
}

// FeeRate represents fee rate information
type FeeRate struct {
	Symbol       string  `json:"symbol"`
	TakerFeeRate float64 `json:"takerFeeRate"`
	MakerFeeRate float64 `json:"makerFeeRate"`
}

// AccountResponse is a generic response wrapper
type AccountResponse[T any] struct {
	Success bool `json:"success"`
	Code    int  `json:"code"`
	Data    T    `json:"data"`
}

// AccountAsset represents account balances and margins
type AccountAsset struct {
	Currency         string  `json:"currency"`
	PositionMargin   float64 `json:"positionMargin"`
	AvailableBalance float64 `json:"availableBalance"`
	CashBalance      float64 `json:"cashBalance"`
	FrozenBalance    float64 `json:"frozenBalance"`
	Equity           float64 `json:"equity"`
	Unrealized       float64 `json:"unrealized"`
	Bonus            float64 `json:"bonus"`
}

// AccountAssetResponse represents account asset API response
type AccountAssetResponse struct {
	Success bool         `json:"success"`
	Code    int          `json:"code"`
	Data    AccountAsset `json:"data"`
}

// Position represents a trading position
type Position struct {
	PositionID     int64   `json:"positionId"`
	Symbol         string  `json:"symbol"`
	PositionType   int     `json:"positionType"` // 1 = long, 2 = short
	OpenType       int     `json:"openType"`     // 1 = isolated, 2 = cross
	State          int     `json:"state"`        // 1 = holding, 2 = system auto-holding, 3 = closed
	HoldVol        float64 `json:"holdVol"`
	FrozenVol      float64 `json:"frozenVol"`
	CloseVol       float64 `json:"closeVol"`
	HoldAvgPrice   float64 `json:"holdAvgPrice"`
	OpenAvgPrice   float64 `json:"openAvgPrice"`
	CloseAvgPrice  float64 `json:"closeAvgPrice"`
	LiquidatePrice float64 `json:"liquidatePrice"`
	OIM            float64 `json:"oim"` // original initial margin
	ADLLevel       *int    `json:"adlLevel,omitempty"`
	IM             float64 `json:"im"` // initial margin
	HoldFee        float64 `json:"holdFee"`
	Realised       float64 `json:"realised"`
	Leverage       float64 `json:"leverage"`
	CreateTime     int64   `json:"createTime"`
	UpdateTime     int64   `json:"updateTime"`
	AutoAddIM      *bool   `json:"autoAddIm,omitempty"`
}

// OpenPositionsResponse represents open positions response
type OpenPositionsResponse struct {
	Success bool       `json:"success"`
	Code    int        `json:"code"`
	Data    []Position `json:"data"`
}

// PositionHistoryParams represents request params for position history
type PositionHistoryParams struct {
	Symbol   *string `json:"symbol,omitempty"`
	Type     *int    `json:"type,omitempty"` // 1 = long, 2 = short
	PageNum  int     `json:"page_num"`
	PageSize int     `json:"page_size"`
}

// PositionHistoryResponse represents response for position history
type PositionHistoryResponse struct {
	Success bool       `json:"success"`
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    []Position `json:"data"`
}
