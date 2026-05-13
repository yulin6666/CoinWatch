package worker

import (
	"context"
	"log"
	"math"
	"time"

	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/model"
)

// RunStatsWorker runs a single goroutine that computes top gainer/loser every 10s
func RunStatsWorker(ctx context.Context, rdb *cache.Redis) {
	go statsWorker(ctx, rdb)
}

func statsWorker(ctx context.Context, rdb *cache.Redis) {
	log.Println("[statsWorker] started")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			computeAndPublishStats(ctx, rdb)
		}
	}
}

func computeAndPublishStats(ctx context.Context, rdb *cache.Redis) {
	prices, err := rdb.GetAllPrices(ctx, model.Symbols)
	if err != nil || len(prices) == 0 {
		return
	}

	var (
		topGainer    string
		topGainerPct float64 = math.Inf(-1)
		topLoser     string
		topLoserPct  float64 = math.Inf(1)
	)

	for _, p := range prices {
		if p.Change24h > topGainerPct {
			topGainerPct = p.Change24h
			topGainer = p.Symbol
		}
		if p.Change24h < topLoserPct {
			topLoserPct = p.Change24h
			topLoser = p.Symbol
		}
	}

	stats := model.MarketStats{
		TopGainer:    topGainer,
		TopGainerPct: math.Round(topGainerPct*100) / 100,
		TopLoser:     topLoser,
		TopLoserPct:  math.Round(topLoserPct*100) / 100,
		UpdatedAt:    time.Now(),
	}

	if err := rdb.SetStats(ctx, stats); err != nil {
		log.Printf("[statsWorker] set stats: %v", err)
		return
	}

	msg := model.WSMessage{Type: "stats", Data: stats}
	if err := rdb.Publish(ctx, "stats:updates", msg); err != nil {
		log.Printf("[statsWorker] publish stats: %v", err)
	}
}
