package mexc

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// RiseFallRates
type RiseFallRates struct {
	Zone string  `json:"zone"`
	R    float64 `json:"r"`
	V    float64 `json:"v"`
	R7   float64 `json:"r7"`
	R30  float64 `json:"r30"`
	R90  float64 `json:"r90"`
	R180 float64 `json:"r180"`
	R365 float64 `json:"r365"`
}

// TickerData
type TickerData struct {
	ContractID            int64         `json:"contractId"`
	Symbol                string        `json:"symbol"`
	LastPrice             float64       `json:"lastPrice"`
	Bid1                  float64       `json:"bid1"`
	Ask1                  float64       `json:"ask1"`
	Volume24              float64       `json:"volume24"`
	Amount24              float64       `json:"amount24"`
	HoldVol               float64       `json:"holdVol"`
	Lower24Price          float64       `json:"lower24Price"`
	High24Price           float64       `json:"high24Price"`
	RiseFallRate          float64       `json:"riseFallRate"`
	RiseFallValue         float64       `json:"riseFallValue"`
	IndexPrice            float64       `json:"indexPrice"`
	FairPrice             float64       `json:"fairPrice"`
	FundingRate           float64       `json:"fundingRate"`
	MaxBidPrice           float64       `json:"maxBidPrice"`
	MinAskPrice           float64       `json:"minAskPrice"`
	Timestamp             int64         `json:"timestamp"`
	RiseFallRates         RiseFallRates `json:"riseFallRates"`
	RiseFallRatesTimezone []float64     `json:"riseFallRatesOfTimezone"`
}

// TickerResponse
type TickerResponse struct {
	Success bool       `json:"success"`
	Code    int        `json:"code"`
	Data    TickerData `json:"data"`
}

// ContractDetail
type ContractDetail struct {
	Symbol                     string   `json:"symbol"`
	DisplayName                string   `json:"displayName"`
	DisplayNameEn              string   `json:"displayNameEn"`
	PositionOpenType           int      `json:"positionOpenType"`
	BaseCoin                   string   `json:"baseCoin"`
	QuoteCoin                  string   `json:"quoteCoin"`
	SettleCoin                 string   `json:"settleCoin"`
	ContractSize               float64  `json:"contractSize"`
	MinLeverage                int      `json:"minLeverage"`
	MaxLeverage                int      `json:"maxLeverage"`
	PriceScale                 int      `json:"priceScale"`
	VolScale                   int      `json:"volScale"`
	AmountScale                int      `json:"amountScale"`
	PriceUnit                  float64  `json:"priceUnit"`
	VolUnit                    float64  `json:"volUnit"`
	MinVol                     float64  `json:"minVol"`
	MaxVol                     float64  `json:"maxVol"`
	BidLimitPriceRate          float64  `json:"bidLimitPriceRate"`
	AskLimitPriceRate          float64  `json:"askLimitPriceRate"`
	TakerFeeRate               float64  `json:"takerFeeRate"`
	MakerFeeRate               float64  `json:"makerFeeRate"`
	MaintenanceMarginRate      float64  `json:"maintenanceMarginRate"`
	InitialMarginRate          float64  `json:"initialMarginRate"`
	RiskBaseVol                float64  `json:"riskBaseVol"`
	RiskIncrVol                float64  `json:"riskIncrVol"`
	RiskIncrMmr                float64  `json:"riskIncrMmr"`
	RiskIncrImr                float64  `json:"riskIncrImr"`
	RiskLevelLimit             int      `json:"riskLevelLimit"`
	PriceCoefficientVariation  float64  `json:"priceCoefficientVariation"`
	IndexOrigin                []string `json:"indexOrigin"`
	State                      int      `json:"state"`
	IsNew                      bool     `json:"isNew"`
	IsHot                      bool     `json:"isHot"`
	IsHidden                   bool     `json:"isHidden"`
	ConceptPlate               []string `json:"conceptPlate"`
	RiskLimitType              string   `json:"riskLimitType"`
	MaxNumOrders               []int    `json:"maxNumOrders"`
	MarketOrderMaxLevel        int      `json:"marketOrderMaxLevel"`
	MarketOrderPriceLimitRate1 float64  `json:"marketOrderPriceLimitRate1"`
	MarketOrderPriceLimitRate2 float64  `json:"marketOrderPriceLimitRate2"`
	TriggerProtect             float64  `json:"triggerProtect"`
	Appraisal                  float64  `json:"appraisal"`
	ShowAppraisalCountdown     int      `json:"showAppraisalCountdown"`
	AutomaticDelivery          int      `json:"automaticDelivery"`
	APIAllowed                 bool     `json:"apiAllowed"`
}

// ContractDetailResponse
// В TS data: ContractDetail | ContractDetail[]
// В Go нормализуем к срезу и принимаем оба формата.
type ContractDetailResponse struct {
	Success bool             `json:"success"`
	Code    int              `json:"code"`
	Data    []ContractDetail `json:"data"`
}

func (r *ContractDetailResponse) UnmarshalJSON(b []byte) error {
	type alias ContractDetailResponse
	var tmp struct {
		Success bool            `json:"success"`
		Code    int             `json:"code"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	r.Success = tmp.Success
	r.Code = tmp.Code

	// Пытаемся как массив
	var many []ContractDetail
	if len(tmp.Data) > 0 && tmp.Data[0] == '[' {
		if err := json.Unmarshal(tmp.Data, &many); err != nil {
			return err
		}
		r.Data = many
		return nil
	}

	// Пытаемся как одиночный объект
	var one ContractDetail
	if err := json.Unmarshal(tmp.Data, &one); err != nil {
		return err
	}
	r.Data = []ContractDetail{one}
	return nil
}

// DepthEntry как массив [price, volume, (orderCount?)]
type DepthEntry struct {
	Price      float64
	Volume     float64
	OrderCount *float64
}

func (d *DepthEntry) UnmarshalJSON(b []byte) error {
	var arr []float64
	if err := json.Unmarshal(b, &arr); err != nil {
		return fmt.Errorf("DepthEntry must be array: %w", err)
	}
	if len(arr) < 2 {
		return fmt.Errorf("DepthEntry length < 2")
	}
	d.Price = arr[0]
	d.Volume = arr[1]
	if len(arr) >= 3 {
		oc := arr[2]
		d.OrderCount = &oc
	}
	return nil
}

func (d DepthEntry) MarshalJSON() ([]byte, error) {
	if d.OrderCount != nil {
		return json.Marshal([]float64{d.Price, d.Volume, *d.OrderCount})
	}
	return json.Marshal([]float64{d.Price, d.Volume})
}

// ContractDepthData
type ContractDepthData struct {
	Asks    []DepthEntry `json:"asks"`
	Bids    []DepthEntry `json:"bids"`
	Version int64        `json:"version"`
	Ts      int64        `json:"timestamp"`
}

// ContractDepthResponse
// Эндпоинт может вернуть либо объект с полем data, либо поля asks/bids на верхнем уровне.
type ContractDepthResponse struct {
	Success *bool              `json:"success,omitempty"`
	Code    *int               `json:"code,omitempty"`
	Data    *ContractDepthData `json:"data,omitempty"`

	// Поддержка "плоского" формата
	Asks    []DepthEntry `json:"asks,omitempty"`
	Bids    []DepthEntry `json:"bids,omitempty"`
	Version *int64       `json:"version,omitempty"`
	Ts      *int64       `json:"timestamp,omitempty"`
}

func (r *ContractDepthResponse) UnmarshalJSON(b []byte) error {
	type flat ContractDepthResponse
	var f flat
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	*r = ContractDepthResponse(f)

	// Если уже есть Data — ничего не делаем
	if r.Data != nil {
		return nil
	}

	// Если на верхнем уровне есть asks/bids — нормализуем в Data
	if len(r.Asks) > 0 || len(r.Bids) > 0 || r.Version != nil || r.Ts != nil {
		r.Data = &ContractDepthData{
			Asks:    r.Asks,
			Bids:    r.Bids,
			Version: valOrZero64(r.Version),
			Ts:      valOrZero64(r.Ts),
		}
		// очистим плоские поля, чтобы не было дублирования при маршалинге
		r.Asks, r.Bids, r.Version, r.Ts = nil, nil, nil, nil
		return nil
	}

	// Возможно, ответ завернут: {"success":..., "code":..., "data":{...}}
	// Уже разобрано выше; если Data была nil — значит формат не распознан, но это допустимо.
	return nil
}

func (r ContractDepthResponse) MarshalJSON() ([]byte, error) {
	type alias ContractDepthResponse
	if r.Data != nil && r.Success == nil && r.Code == nil {
		// Если требуется "плоский" формат при маршалинге, можно раскомментировать ниже:
		// flat := struct {
		// 	Asks     []DepthEntry `json:"asks,omitempty"`
		// 	Bids     []DepthEntry `json:"bids,omitempty"`
		// 	Version  int64        `json:"version,omitempty"`
		// 	Ts       int64        `json:"timestamp,omitempty"`
		// }{
		// 	Asks:    r.Data.Asks,
		// 	Bids:    r.Data.Bids,
		// 	Version: r.Data.Version,
		// 	Ts:      r.Data.Ts,
		// }
		// return json.Marshal(flat)
	}
	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(alias(r)); err != nil {
		return nil, err
	}
	out := bytes.TrimRight(buf.Bytes(), "\n")
	return out, nil
}

func valOrZero64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
