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
	timeout := 30 * time.Second
	logLevel := "INFO"

	cfg := mexc.MexcFuturesSDKConfig{
		AuthToken: authToken,
		LogLevel:  logLevel,
	}
	sdk := mexc.NewMexcFuturesSDK(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Цена для валидации precision (market требует корректную точность price)
	tick, err := sdk.GetTicker(ctx, symbol)
	if err != nil {
		log.Fatalf("Не удалось получить цену %s: %v", symbol, err)
	}
	price := tick.Data.LastPrice
	if price <= 0 {
		log.Fatalf("Некорректная цена: %.10f", price)
	}

	// Параметры контракта для precision
	cd, err := sdk.GetContractDetail(ctx, &symbol)
	if err != nil {
		log.Fatalf("Не удалось получить параметры контракта: %v", err)
	}
	if len(cd.Data) == 0 {
		log.Fatalf("Пустые contract detail для %s", symbol)
	}
	c := cd.Data[0]

	// Ищем открытую LONG-позицию по символу
	ops, err := sdk.GetOpenPositions(ctx, &symbol)
	if err != nil {
		log.Fatalf("Не удалось получить открытые позиции: %v", err)
	}
	var (
		posFound bool
		posID    int64
		openType int
		holdVol  float64
	)
	for _, p := range ops.Data {
		// LONG = positionType 1, state 1 или 2 (держим/системно держим)
		if p.Symbol == symbol && p.PositionType == 1 && (p.State == 1 || p.State == 2) && p.HoldVol > 0 {
			posFound = true
			posID = int64(p.PositionID)
			openType = int(p.OpenType)
			holdVol = p.HoldVol
			break
		}
	}
	if !posFound {
		log.Fatalf("Нет открытой LONG-позиции по %s для закрытия", symbol)
	}

	// Нормализация точности
	nPrice := roundToScale(floorToStep(price, c.PriceUnit), c.PriceScale)
	nVol := roundToScale(floorToStep(holdVol, c.VolUnit), c.AmountScale)
	if nVol <= 0 {
		log.Fatalf("Некорректный объём позиции для закрытия: %.8f", nVol)
	}

	// Готовим MARKET close long (side=4), openType берём из позиции, указываем positionId
	req := mexc.SubmitOrderRequest{
		Symbol:     symbol,
		Price:      nPrice,
		Vol:        nVol,
		Side:       4,        // close long
		Type:       5,        // market
		OpenType:   openType, // как у позиции
		PositionID: &posID,   // рекомендовано при закрытии
	}

	fmt.Printf("Закрываем LONG по рынку: %s  vol=%.*f  price≈%.*f  openType=%d  positionId=%d\n",
		symbol, c.AmountScale, nVol, c.PriceScale, nPrice, openType, posID)

	resp, err := sdk.SubmitOrder(ctx, req)
	if err != nil {
		log.Fatalf("Ошибка отправки ордера на закрытие: %v", err)
	}

	if resp.Success && resp.Data != nil {
		fmt.Printf("✅ Ордер на закрытие размещён, ID: %d\n", *resp.Data)
	} else {
		msg := ""
		if resp.Message != nil {
			msg = *resp.Message
		}
		fmt.Printf("⚠️ Ответ биржи: success=%v code=%d message=%s\n", resp.Success, resp.Code, msg)
	}
}

func floorToStep(v, step float64) float64 {
	if step <= 0 {
		return v
	}
	return math.Floor(v/step) * step
}

func roundToScale(v float64, scale int) float64 {
	p := math.Pow(10, float64(scale))
	return math.Round(v*p) / p
}
