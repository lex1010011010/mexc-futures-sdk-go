# MEXC Futures SDK for Go

Go-библиотека для работы с MEXC Futures через публичные и приватные REST-эндпоинты (как в браузере). Логика и типы повторяют исходный TS-SDK **1:1**, включая заголовки, подпись тела и обработку ошибок.

> ⚠️ **ДИСКЛЕЙМЕР**  
> Этот SDK использует браузерный WEB-токен и реверс-инжиниринг веб-эндпоинтов. MEXC **официально не поддерживает** торговлю фьючерсами через публичный API. Используйте на свой страх и риск.

---

## Возможности

- ✅ **REST API**: размещение/отмена ордеров, получение позиций, баланса, историй сделок и пр.  
- ✅ **Совместимость с веб-клиентом**: те же заголовки и подпись (MD5 по WEB-токену и телу).  
- ✅ **Точность цены и объёма**: нормализация к `priceUnit/priceScale` и `volUnit/amountScale`.  
- ✅ **Удобные хелперы**: «лонг на ~$N» и «закрыть весь лонг по рынку» в одну функцию.  
- ✅ **Логирование**: уровни `SILENT|ERROR|WARN|INFO|DEBUG`.  
- ✅ **Мягкий JSON-декодер**: неизвестные поля игнорируются (как в TS).

> ℹ️ Поддержка WebSocket пока не реализована (в планах). Этот README описывает текущую **REST**-версію.

---

## Установка

```bash
go get github.com/lex1010011010/mexc-futures-sdk-go@latest
```

---

## Быстрый старт

### Инициализация клиента

```go
import (
  "context"
  "time"

  "github.com/lex1010011010/mexc-futures-sdk-go/mexc"
)

func exampleInit() *mexc.MexcFuturesSDK {
  cfg := mexc.MexcFuturesSDKConfig{
    AuthToken: "WEB_ВАШ_ТОКЕН_ИЗ_DEVTOOLS", // заголовок authorization из браузера
    LogLevel:  "INFO",
    // BaseURL и Timeout могут быть опущены (по умолчанию используются разумные значения)
  }
  return mexc.NewMexcFuturesSDK(cfg)
}
```

### Получить тикер

```go
sdk := exampleInit()
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

t, err := sdk.GetTicker(ctx, "BTC_USDT")
if err != nil {
  panic(err)
}
println("Last price:", t.Data.LastPrice)
```

### Разместить рыночный лонг примерно на **$5** по текущей цене

Хелпер сам подтянет `contract detail`, рассчитает объём и приведёт точность:

```go
resp, err := sdk.MarketLongByNotional(ctx, "PUMPFUN_USDT", 5.0, 1, 2)
//                                     └────── symbol        └notional └lev └openType: 1=isolated, 2=cross
if err != nil {
  panic(err)
}
if resp.Success && resp.Data != nil {
  println("OrderID:", *resp.Data)
}
```

### Разместить рыночный лонг фиксированным **объёмом**

Если инструмент допускает дробный объём (`volUnit < 1`), объём будет приведён к шагу; для инструментов со `volUnit = 1` объём — только целый.

```go
resp, err := sdk.MarketLongByVolume(ctx, "PUMPFUN_USDT", 200, 1, 2)
//                                                  └── vol (приведётся к volUnit/amountScale)
```

### Закрыть **всю** LONG-позицию по рынку

Хелпер найдёт открытую LONG-позицию по символу, возьмёт `holdVol`, приведёт точность и отправит `side=4, type=5`:

```go
closeResp, err := sdk.MarketCloseLongAll(ctx, "PUMPFUN_USDT")
if err != nil {
  panic(err)
}
if closeResp.Success && closeResp.Data != nil {
  println("Close OrderID:", *closeResp.Data)
}
```

---

## Конфигурация

```go
type MexcFuturesSDKConfig struct {
  AuthToken     string            // WEB-токен из заголовка authorization (начинается с "WEB...")
  BaseURL       string            // по умолчанию: https://futures.mexc.com/api/v1
  Timeout       time.Duration     // по умолчанию: 30s
  UserAgent     *string           // переопределение UA при необходимости
  CustomHeaders map[string]string // возможность добавить кастомные заголовки
  LogLevel      string            // SILENT|ERROR|WARN|INFO|DEBUG
}
```

---

## Ошибки

Все ошибки приводятся к типам из `utils` (аналоги TS-версии):

- `MexcAuthenticationError` (401)
- `MexcApiError` (прочие 4xx/5xx)
- `MexcNetworkError` (таймауты/сеть)
- `MexcSignatureError` (код/сообщение о подписи)
- `MexcRateLimitError` (429)
- `MexcValidationError` (клиентская валидация)
- базовый `MexcFuturesError`

Удобно логировать через `FormatErrorForLogging`.

---

## Особенности точности

- **Шаг цены**: `priceUnit`  
- **Точность цены**: `priceScale` (количество знаков после запятой)  
- **Шаг объёма**: `volUnit`  
- **Точность объёма**: `amountScale`

Все параметры берутся из `GetContractDetail` (публичный эндпоинт).  
Даже для **рыночных** ордеров сервер валидирует точность `price/vol`, поэтому библиотека их нормализует.

Пример: если у инструмента `volUnit = 1`, дробный объём недопустим — объём округляется к кратному 1.

---

## Обзор REST-методов

- **Ордеры**
  - `SubmitOrder` (рыночные/лимитные; side: 1=open long, 2=close short, 3=open short, 4=close long)
  - `CancelOrder`, `CancelOrderByExternalID`, `CancelAllOrders`
  - `GetOrder`, `GetOrderByExternalID`
- **Счёт/позиции**
  - `GetAccountAsset`, `GetOpenPositions`, `GetPositionHistory`
  - `GetRiskLimit`, `GetFeeRate`
- **Маркет-данные**
  - `GetTicker`, `GetContractDetail`, `GetContractDepth`

Плюс **хелперы** в `mexc/helpers.go`:
- `MarketLongByNotional(ctx, symbol, usd, leverage, openType)`
- `MarketLongByVolume(ctx, symbol, volume, leverage, openType)`
- `MarketCloseLongAll(ctx, symbol)`

---

## Как получить WEB-токен

1. Откройте терминал фьючерсов MEXC в браузере.  
2. DevTools → **Network** → любой запрос к `https://futures.mexc.com` → **Request Headers**.  
3. Скопируйте значение заголовка **`authorization`** (начинается с `WEB…`) и используйте как `AuthToken`.

> Токен — **секретный**. Не коммитьте его в репозиторий.

---

## Примеры

Смотрите каталог `examples/` (в проекте уже есть примеры на получение баланса, рыночный лонг по ~$5, закрытие лонга).

---

## Roadmap

- [ ] WebSocket: подписки на тикеры, стакан, сделки.
- [ ] WebSocket Private: ордера, сделки, позиции, баланс; авто‑логин и авто‑переподключение.
- [ ] Доп. хелперы: `MarketShortByNotional`, `MarketCloseShortAll`, частичное закрытие объёма.
- [ ] Режим «строго $N»: авто‑подбор плеча/объёма с учётом available и комиссий.
- [ ] Рейт‑лимиты: троттлинг и ретраи с backoff.
- [ ] Примеры: dockerized‑демо и snippets для популярных фреймворков.

---

## FAQ

**Q: Почему получаю `2015 Price or amount precision error!`?**  
A: Цена/объём должны быть кратны шагам `priceUnit/volUnit` и соответствовать `priceScale/amountScale`. Используйте хелперы или нормализуйте вручную:
`price = round(floor(price, priceUnit), priceScale)`, `vol = round(floor(vol, volUnit), amountScale)`.

**Q: Почему `2005 Insufficient balance!`, хотя я торгую «на ~$5»?**  
A: Требуются средства на **маржу** (`notional/leverage`) + **такер‑комиссию** (`notional*takerFee`). Если доступный баланс меньше суммы — ордер отклоняется. Увеличьте плечо, уменьшите объём/нотацию или пополните баланс.

**Q: Как сделать дробный объём?**  
A: Только если у контракта `volUnit < 1`. Для инструментов с `volUnit = 1` разрешены лишь целые значения объёма.

**Q: Что такое `WEB`‑токен и где его взять?**  
A: Это значение заголовка `authorization` из браузера на сайте MEXC Futures (DevTools → Network). Токен привязан к вашей сессии, может истекать и не должен попадать в репозиторий.

**Q: Планируется ли WebSocket?**  
A: Да, см. Roadmap. В приоритете маркет‑данные и приватные обновления по аккаунту с авто‑переподключением.

---

## Лицензия

MIT
