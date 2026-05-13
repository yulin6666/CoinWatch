package model

import "time"

// Coins tracked
var Symbols = []string{
	"BTCUSDT", "ETHUSDT", "BNBUSDT", "SOLUSDT", "XRPUSDT",
	"ADAUSDT", "DOGEUSDT", "AVAXUSDT", "DOTUSDT", "MATICUSDT",
}

// BinanceTicker is the raw message from Binance combined stream
type BinanceTicker struct {
	Stream string `json:"stream"`
	Data   struct {
		EventType string  `json:"e"`
		EventTime int64   `json:"E"`
		Symbol    string  `json:"s"`
		Price     float64 `json:"c"`
		Change    float64 `json:"P"` // percent change 24h
		High      float64 `json:"h"`
		Low       float64 `json:"l"`
		Volume    float64 `json:"v"`
		QuoteVol  float64 `json:"q"`
	} `json:"data"`
}

// PriceUpdate is the normalized price event passed through channels
type PriceUpdate struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Change24h float64   `json:"change24h"`
	High24h   float64   `json:"high24h"`
	Low24h    float64   `json:"low24h"`
	Volume    float64   `json:"volume"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Alert is generated when price moves >5% in a short window
type Alert struct {
	ID        int64     `json:"id"`
	Symbol    string    `json:"symbol"`
	OldPrice  float64   `json:"oldPrice"`
	NewPrice  float64   `json:"newPrice"`
	Change    float64   `json:"change"`
	CreatedAt time.Time `json:"createdAt"`
}

// MarketStats holds top gainer/loser
type MarketStats struct {
	TopGainer    string  `json:"topGainer"`
	TopGainerPct float64 `json:"topGainerPct"`
	TopLoser     string  `json:"topLoser"`
	TopLoserPct  float64 `json:"topLoserPct"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// WSMessage is the envelope sent to browser clients
type WSMessage struct {
	Type string      `json:"type"` // "price" | "alert" | "stats"
	Data interface{} `json:"data"`
}

// PriceHistory is a row in the price_history table
type PriceHistory struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Change24h float64   `json:"change24h"`
	RecordedAt time.Time `json:"recordedAt"`
}
