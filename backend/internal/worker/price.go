package worker

import (
	"context"
	"log"

	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/model"

	"github.com/redis/go-redis/v9"
)

// RunPriceWorkers starts n goroutines that consume from priceChan,
// write to Redis, and publish price updates.
func RunPriceWorkers(ctx context.Context, n int, priceChan <-chan model.PriceUpdate, rdb *cache.Redis) {
	for i := 0; i < n; i++ {
		go priceWorker(ctx, i, priceChan, rdb)
	}
}

func priceWorker(ctx context.Context, id int, priceChan <-chan model.PriceUpdate, rdb *cache.Redis) {
	log.Printf("[priceWorker %d] started", id)
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-priceChan:
			if err := rdb.SetPrice(ctx, p); err != nil {
				// RENAME "no such key" is expected on first write — not an error
				if err != redis.Nil {
					log.Printf("[priceWorker %d] SetPrice %s: %v", id, p.Symbol, err)
				}
			}
			msg := model.WSMessage{Type: "price", Data: p}
			if err := rdb.Publish(ctx, "price:updates", msg); err != nil {
				log.Printf("[priceWorker %d] publish %s: %v", id, p.Symbol, err)
			}
		}
	}
}
