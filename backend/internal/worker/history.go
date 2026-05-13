package worker

import (
	"context"
	"log"
	"time"

	"coinwatch/backend/internal/db"
	"coinwatch/backend/internal/model"
)

const (
	historyBatchSize = 100
	historyFlushInterval = 5 * time.Second
)

// RunHistoryWorkers starts n goroutines that batch-insert price history into PostgreSQL
func RunHistoryWorkers(ctx context.Context, n int, historyChan <-chan model.PriceUpdate, pg *db.Postgres) {
	for i := 0; i < n; i++ {
		go historyWorker(ctx, i, historyChan, pg)
	}
}

func historyWorker(ctx context.Context, id int, historyChan <-chan model.PriceUpdate, pg *db.Postgres) {
	log.Printf("[historyWorker %d] started", id)
	batch := make([]model.PriceHistory, 0, historyBatchSize)
	ticker := time.NewTicker(historyFlushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := pg.BulkInsertHistory(ctx, batch); err != nil {
			log.Printf("[historyWorker %d] bulk insert: %v", id, err)
		}
		batch = batch[:0]
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case <-ticker.C:
			flush()
		case p := <-historyChan:
			batch = append(batch, model.PriceHistory{
				Symbol:     p.Symbol,
				Price:      p.Price,
				Change24h:  p.Change24h,
				RecordedAt: p.UpdatedAt,
			})
			if len(batch) >= historyBatchSize {
				flush()
			}
		}
	}
}
