package hub

import (
	"coinwatch/backend/internal/model"
)

// Hub holds the channels that connect the Binance ingest to downstream workers
type Hub struct {
	IngestChan  chan model.PriceUpdate // Binance → Dispatcher
	PriceChan   chan model.PriceUpdate // Dispatcher → priceWorkers
	AlertChan   chan model.PriceUpdate // Dispatcher → alertWorkers
	HistoryChan chan model.PriceUpdate // Dispatcher → historyWorkers
}

func New() *Hub {
	return &Hub{
		IngestChan:  make(chan model.PriceUpdate, 10000),
		PriceChan:   make(chan model.PriceUpdate, 5000),
		AlertChan:   make(chan model.PriceUpdate, 5000),
		HistoryChan: make(chan model.PriceUpdate, 5000),
	}
}
