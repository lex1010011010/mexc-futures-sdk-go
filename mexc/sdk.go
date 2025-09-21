package mexc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type MexcFuturesSDKConfig struct {
	AuthToken     string
	BaseURL       string
	Timeout       time.Duration
	UserAgent     *string
	CustomHeaders map[string]string
	LogLevel      string // SILENT|ERROR|WARN|INFO|DEBUG
}

type MexcFuturesSDK struct {
	httpClient *http.Client
	baseURL    string
	cfg        MexcFuturesSDKConfig
	logger     *Logger
}

// Конструктор SDK
func NewMexcFuturesSDK(cfg MexcFuturesSDKConfig) *MexcFuturesSDK {
	base := cfg.BaseURL
	if strings.TrimSpace(base) == "" {
		base = APIBaseURL
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	logger := NewLogger(cfg.LogLevel)

	return &MexcFuturesSDK{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    strings.TrimRight(base, "/"),
		cfg:        cfg,
		logger:     logger,
	}
}

// ===== Вспомогательные методы =====

func (sdk *MexcFuturesSDK) buildURL(path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return sdk.baseURL + path
}

func (sdk *MexcFuturesSDK) debugReq(method, fullURL string, body any) {
	sdk.logger.Debug("🌐 ", strings.ToUpper(method), " ", fullURL)
	if body != nil {
		if b, err := json.MarshalIndent(body, "", "  "); err == nil {
			sdk.logger.Debug("📦 Request body: ", string(b))
		}
	}
}

func (sdk *MexcFuturesSDK) debugResp(resp *http.Response) {
	sdk.logger.Debug(fmt.Sprintf("✅ %d %s", resp.StatusCode, http.StatusText(resp.StatusCode)))
}

// includeAuth=true — добавить авторизацию для приватных GET
func (sdk *MexcFuturesSDK) doGET(ctx context.Context, endpoint string, q map[string]any, out any, includeAuth bool) error {
	fullURL := sdk.buildURL(endpoint)

	// query
	if len(q) > 0 {
		u, _ := url.Parse(fullURL)
		query := u.Query()
		for k, v := range q {
			switch vv := v.(type) {
			case string:
				if vv != "" {
					query.Set(k, vv)
				}
			case *string:
				if vv != nil && *vv != "" {
					query.Set(k, *vv)
				}
			case int, int64, float64:
				query.Set(k, fmt.Sprintf("%v", vv))
			case *int64:
				if vv != nil {
					query.Set(k, strconv.FormatInt(*vv, 10))
				}
			case *int:
				if vv != nil {
					query.Set(k, strconv.Itoa(*vv))
				}
			case nil:
				// skip
			default:
				b, _ := json.Marshal(vv)
				query.Set(k, string(b))
			}
		}
		u.RawQuery = query.Encode()
		fullURL = u.String()
	}

	// headers
	h := GenerateHeaders(SDKOptions{
		AuthToken:     sdk.cfg.AuthToken,
		UserAgent:     sdk.cfg.UserAgent,
		CustomHeaders: sdk.cfg.CustomHeaders,
	}, includeAuth, nil)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return err
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}

	if sdk.logger.IsDebugEnabled() {
		sdk.debugReq("GET", fullURL, nil)
	}

	resp, err := sdk.httpClient.Do(req)
	if err != nil {
		return NewMexcNetworkError(err.Error(), err)
	}
	defer resp.Body.Close()

	if sdk.logger.IsDebugEnabled() {
		sdk.debugResp(resp)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return sdk.parseHTTPError(resp, endpoint, http.MethodGet)
	}

	return decodeJSON(resp.Body, out)
}

func (sdk *MexcFuturesSDK) doPOST(ctx context.Context, endpoint string, body any, out any) error {
	fullURL := sdk.buildURL(endpoint)

	// headers с подписью (POST приватный в наших методах)
	h := GenerateHeaders(SDKOptions{
		AuthToken:     sdk.cfg.AuthToken,
		UserAgent:     sdk.cfg.UserAgent,
		CustomHeaders: sdk.cfg.CustomHeaders,
	}, true, body)

	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, rdr)
	if err != nil {
		return err
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}

	if sdk.logger.IsDebugEnabled() {
		sdk.debugReq("POST", fullURL, body)
	}

	resp, err := sdk.httpClient.Do(req)
	if err != nil {
		return NewMexcNetworkError(err.Error(), err)
	}
	defer resp.Body.Close()

	if sdk.logger.IsDebugEnabled() {
		sdk.debugResp(resp)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return sdk.parseHTTPError(resp, endpoint, http.MethodPost)
	}

	if out == nil {
		return nil
	}
	return decodeJSON(resp.Body, out)
}

func decodeJSON(r io.Reader, out any) error {
	if out == nil {
		return nil
	}
	// Пермишсивный декод: неизвестные поля игнорируются, как в TS
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, out)
}

// Аналог parseAxiosError
func (sdk *MexcFuturesSDK) parseHTTPError(resp *http.Response, endpoint, method string) error {
	body, _ := io.ReadAll(resp.Body)
	var payload map[string]any
	_ = json.Unmarshal(body, &payload)

	status := resp.StatusCode
	message := strings.TrimSpace(string(body))
	if v, ok := payload["message"].(string); ok && v != "" {
		message = v
	}
	var code any = status
	if c, ok := payload["code"]; ok {
		code = c
	}

	switch status {
	case 401:
		err := NewMexcAuthenticationError(message, string(body))
		sdk.logError(err)
		return err
	case 429:
		var retryAfter *int
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if n, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil {
				retryAfter = &n
			}
		}
		err := NewMexcRateLimitError(message, retryAfter, string(body))
		sdk.logError(err)
		return err
	default:
		ml := strings.ToLower(message)
		if equals602(code) || strings.Contains(ml, "signature") {
			err := NewMexcSignatureError(message, string(body))
			sdk.logError(err)
			return err
		}
		err := NewMexcApiError(message, code, status, endpoint, method, payload, string(body))
		sdk.logError(err)
		return err
	}
}

func (sdk *MexcFuturesSDK) logError(err MexcError) {
	sdk.logger.Error(err.GetUserFriendlyMessage())
	if sdk.logger.IsDebugEnabled() {
		sdk.logger.Debug("Detailed error info: ", FormatErrorForLogging(err))
	}
}

func equals602(code any) bool {
	switch v := code.(type) {
	case float64:
		return int(v) == 602
	case int:
		return v == 602
	case string:
		return v == "602"
	default:
		return false
	}
}

// ===== Методы SDK =====

func (sdk *MexcFuturesSDK) SubmitOrder(ctx context.Context, params SubmitOrderRequest) (SubmitOrderResponse, error) {
	sdk.logger.Info("🚀 Submitting order using /submit endpoint")
	sdk.logger.Debug("📦 Order parameters: ", toPretty(params))

	var out SubmitOrderResponse
	if err := sdk.doPOST(ctx, Endpoints.SubmitOrder, params, &out); err != nil {
		return SubmitOrderResponse{}, err
	}
	sdk.logger.Debug("🔍 Order response: ", toPretty(out))
	return out, nil
}

func (sdk *MexcFuturesSDK) CancelOrder(ctx context.Context, orderIDs []int64) (CancelOrderResponse, error) {
	if len(orderIDs) == 0 {
		return CancelOrderResponse{}, NewMexcValidationError("Order IDs array cannot be empty", strPtr("orderIds"))
	}
	if len(orderIDs) > 50 {
		return CancelOrderResponse{}, NewMexcValidationError("Cannot cancel more than 50 orders at once", strPtr("orderIds"))
	}
	var out CancelOrderResponse
	if err := sdk.doPOST(ctx, Endpoints.CancelOrder, orderIDs, &out); err != nil {
		return CancelOrderResponse{}, err
	}
	sdk.logger.Debug("🔍 Cancel order response: ", toPretty(out))
	return out, nil
}

func (sdk *MexcFuturesSDK) CancelOrderByExternalID(ctx context.Context, p CancelOrderByExternalIdRequest) (CancelOrderByExternalIdResponse, error) {
	var out CancelOrderByExternalIdResponse
	if err := sdk.doPOST(ctx, Endpoints.CancelOrderByExternal, p, &out); err != nil {
		return CancelOrderByExternalIdResponse{}, err
	}
	sdk.logger.Debug("🔍 Cancel order by external ID response: ", toPretty(out))
	return out, nil
}

func (sdk *MexcFuturesSDK) CancelAllOrders(ctx context.Context, p *CancelAllOrdersRequest) (CancelAllOrdersResponse, error) {
	payload := any(nil)
	if p != nil {
		payload = *p
	}
	var out CancelAllOrdersResponse
	if err := sdk.doPOST(ctx, Endpoints.CancelAllOrders, payload, &out); err != nil {
		return CancelAllOrdersResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetOrderHistory(ctx context.Context, params OrderHistoryParams) (OrderHistoryResponse, error) {
	q := map[string]any{
		"category":  params.Category,
		"page_num":  params.PageNum,
		"page_size": params.PageSize,
		"states":    params.States,
		"symbol":    params.Symbol,
	}
	var out OrderHistoryResponse
	if err := sdk.doGET(ctx, Endpoints.OrderHistory, q, &out, true); err != nil {
		return OrderHistoryResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetOrderDeals(ctx context.Context, params OrderDealsParams) (OrderDealsResponse, error) {
	q := map[string]any{
		"symbol":    params.Symbol,
		"page_num":  params.PageNum,
		"page_size": params.PageSize,
	}
	if params.StartTime != nil {
		q["start_time"] = *params.StartTime
	}
	if params.EndTime != nil {
		q["end_time"] = *params.EndTime
	}
	var out OrderDealsResponse
	if err := sdk.doGET(ctx, Endpoints.OrderDeals, q, &out, true); err != nil {
		return OrderDealsResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetOrder(ctx context.Context, orderID any) (GetOrderResponse, error) {
	idStr := fmt.Sprintf("%v", orderID)
	path := fmt.Sprintf("%s/%s", Endpoints.GetOrder, url.PathEscape(idStr))
	var out GetOrderResponse
	if err := sdk.doGET(ctx, path, nil, &out, true); err != nil {
		return GetOrderResponse{}, err
	}
	sdk.logger.Debug("🔍 Order response: ", toPretty(out))
	return out, nil
}

func (sdk *MexcFuturesSDK) GetOrderByExternalID(ctx context.Context, symbol, externalOid string) (GetOrderResponse, error) {
	path := fmt.Sprintf("%s/%s/%s", Endpoints.GetOrderByExternalID, url.PathEscape(symbol), url.PathEscape(externalOid))
	var out GetOrderResponse
	if err := sdk.doGET(ctx, path, nil, &out, true); err != nil {
		return GetOrderResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetRiskLimit(ctx context.Context) (AccountResponse[[]RiskLimit], error) {
	var out AccountResponse[[]RiskLimit]
	if err := sdk.doGET(ctx, Endpoints.RiskLimit, nil, &out, true); err != nil {
		return AccountResponse[[]RiskLimit]{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetFeeRate(ctx context.Context) (AccountResponse[[]FeeRate], error) {
	var out AccountResponse[[]FeeRate]
	if err := sdk.doGET(ctx, Endpoints.FeeRate, nil, &out, true); err != nil {
		return AccountResponse[[]FeeRate]{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetAccountAsset(ctx context.Context, currency string) (AccountAssetResponse, error) {
	path := fmt.Sprintf("%s/%s", Endpoints.AccountAsset, url.PathEscape(currency))
	var out AccountAssetResponse
	if err := sdk.doGET(ctx, path, nil, &out, true); err != nil {
		return AccountAssetResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetOpenPositions(ctx context.Context, symbol *string) (OpenPositionsResponse, error) {
	q := map[string]any{}
	if symbol != nil && *symbol != "" {
		q["symbol"] = *symbol
	}
	var out OpenPositionsResponse
	if err := sdk.doGET(ctx, Endpoints.OpenPositions, q, &out, true); err != nil {
		return OpenPositionsResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetPositionHistory(ctx context.Context, p PositionHistoryParams) (PositionHistoryResponse, error) {
	q := map[string]any{
		"page_num":  p.PageNum,
		"page_size": p.PageSize,
	}
	if p.Symbol != nil && *p.Symbol != "" {
		q["symbol"] = *p.Symbol
	}
	if p.Type != nil {
		q["type"] = *p.Type
	}
	var out PositionHistoryResponse
	if err := sdk.doGET(ctx, Endpoints.PositionHistory, q, &out, true); err != nil {
		return PositionHistoryResponse{}, err
	}
	return out, nil
}

// публичные

func (sdk *MexcFuturesSDK) GetTicker(ctx context.Context, symbol string) (TickerResponse, error) {
	q := map[string]any{"symbol": symbol}
	var out TickerResponse
	if err := sdk.doGET(ctx, Endpoints.Ticker, q, &out, false); err != nil {
		return TickerResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetContractDetail(ctx context.Context, symbol *string) (ContractDetailResponse, error) {
	q := map[string]any{}
	if symbol != nil && *symbol != "" {
		q["symbol"] = *symbol
	}
	var out ContractDetailResponse
	if err := sdk.doGET(ctx, Endpoints.ContractDetail, q, &out, false); err != nil {
		return ContractDetailResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) GetContractDepth(ctx context.Context, symbol string, limit *int) (ContractDepthResponse, error) {
	path := fmt.Sprintf("%s/%s", Endpoints.ContractDepth, url.PathEscape(symbol))
	q := map[string]any{}
	if limit != nil && *limit > 0 {
		q["limit"] = *limit
	}
	var out ContractDepthResponse
	if err := sdk.doGET(ctx, path, q, &out, false); err != nil {
		return ContractDepthResponse{}, err
	}
	return out, nil
}

func (sdk *MexcFuturesSDK) TestConnection(ctx context.Context) bool {
	if _, err := sdk.GetTicker(ctx, "BTC_USDT"); err != nil {
		return false
	}
	return true
}

// ===== утилиты =====

func strPtr(s string) *string { return &s }

func toPretty(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
