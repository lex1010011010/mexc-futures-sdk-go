package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/lex1010011010/mexc-futures-sdk-go/mexc"
)

func main() {
	authToken := "WEB...xxxxxxxxxxxxxxxxxxxxxxxxxxxx" // Ваш токен доступа

	symbol := "PUMPFUN_USDT"
	targetNotionalUSD := 5.0
	leverage := 1
	openType := 1
	timeout := 30 * time.Second
	logLevel := "INFO"

	cfg := mexc.MexcFuturesSDKConfig{
		AuthToken: authToken,
		LogLevel:  logLevel,
	}
	sdk := mexc.NewMexcFuturesSDK(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	tick, err := sdk.GetTicker(ctx, symbol)
	if err != nil {
		log.Fatalf("Не удалось получить цену %s: %v", symbol, err)
	}
	price := tick.Data.LastPrice
	if price <= 0 {
		log.Fatalf("Некорректная цена: %.10f", price)
	}

	cd, err := sdk.GetContractDetail(ctx, &symbol)
	if err != nil {
		log.Fatalf("Не удалось получить параметры контракта: %v", err)
	}
	if len(cd.Data) == 0 {
		log.Fatalf("Пустые contract detail для %s", symbol)
	}
	c := cd.Data[0]

	contractSize := c.ContractSize
	if contractSize <= 0 {
		contractSize = 1
	}

	// vol из нотации: notional ≈ price * contractSize * vol
	rawVol := targetNotionalUSD / (price * contractSize)

	vol := floorToStep(rawVol, c.VolUnit)
	vol = roundToScale(vol, c.AmountScale)
	if c.MinVol > 0 && vol < c.MinVol {
		vol = roundToScale(ceilToStep(c.MinVol, c.VolUnit), c.AmountScale)
	}

	nPrice := roundToScale(floorToStep(price, c.PriceUnit), c.PriceScale)

	req := mexc.SubmitOrderRequest{
		Symbol:   symbol,
		Price:    nPrice,
		Vol:      vol,
		Leverage: intPtr(leverage),
		Side:     1,
		Type:     5,
		OpenType: openType,
	}

	fmt.Printf("Отправляем MARKET LONG: %s  vol=%.*f  price≈%.*f  lev=%d  (~$%.6f)\n",
		symbol, c.AmountScale, vol, c.PriceScale, nPrice, leverage, nPrice*contractSize*vol)

	resp, err := sdk.SubmitOrder(ctx, req)
	if err != nil {
		log.Fatalf("Ошибка отправки ордера: %v", err)
	}

	if resp.Success && resp.Data != nil {
		fmt.Printf("✅ Ордер размещён, ID: %d\n", *resp.Data)
	} else {
		msg := ""
		if resp.Message != nil {
			msg = *resp.Message
		}
		fmt.Printf("⚠️ Ответ биржи: success=%v code=%d message=%s\n", resp.Success, resp.Code, msg)
	}
}

func intPtr(v int) *int { return &v }

func floorToStep(v, step float64) float64 {
	if step <= 0 {
		return v
	}
	return math.Floor(v/step) * step
}

func ceilToStep(v, step float64) float64 {
	if step <= 0 {
		return v
	}
	return math.Ceil(v/step) * step
}

func roundToScale(v float64, scale int) float64 {
	p := math.Pow(10, float64(scale))
	return math.Round(v*p) / p
}
