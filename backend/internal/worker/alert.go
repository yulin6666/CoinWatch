package worker

import (
	"context"
	"log"
	"math"
	"sync/atomic"
	"time"

	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/model"
)

var alertIDCounter int64

// RunAlertWorkers starts n goroutines that check for >5% price moves
func RunAlertWorkers(ctx context.Context, n int, alertChan <-chan model.PriceUpdate, rdb *cache.Redis) {
	for i := 0; i < n; i++ {
		go alertWorker(ctx, i, alertChan, rdb)
	}
}

func alertWorker(ctx context.Context, id int, alertChan <-chan model.PriceUpdate, rdb *cache.Redis) {
	log.Printf("[alertWorker %d] started", id)
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-alertChan:
			old, err := rdb.GetOldPrice(ctx, p.Symbol)
			if err != nil {
				// No old price yet — skip
				continue
			}
			if old.Price == 0 {
				continue
			}
			changePct := (p.Price - old.Price) / old.Price * 100
			if math.Abs(changePct) < 5.0 {
				continue
			}

			alert := model.Alert{
				ID:        atomic.AddInt64(&alertIDCounter, 1),
				Symbol:    p.Symbol,
				OldPrice:  old.Price,
				NewPrice:  p.Price,
				Change:    math.Round(changePct*100) / 100,
				CreatedAt: time.Now(),
			}

			if err := rdb.PushAlert(ctx, alert); err != nil {
				log.Printf("[alertWorker %d] push alert: %v", id, err)
				continue
			}
			msg := model.WSMessage{Type: "alert", Data: alert}
			if err := rdb.Publish(ctx, "alerts", msg); err != nil {
				log.Printf("[alertWorker %d] publish alert: %v", id, err)
			}
		}
	}
}
