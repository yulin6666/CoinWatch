package hub

import (
	"context"
	"log"
)

// RunDispatcher fans out messages from IngestChan to downstream channels.
// Uses select/default (non-blocking) so a slow downstream never blocks ingest.
func (h *Hub) RunDispatcher(ctx context.Context) {
	log.Println("[dispatcher] started")
	for {
		select {
		case <-ctx.Done():
			log.Println("[dispatcher] stopped")
			return
		case msg := <-h.IngestChan:
			// Fan-out — non-blocking: drop if downstream is full
			select {
			case h.PriceChan <- msg:
			default:
				log.Printf("[dispatcher] priceChan full, dropping %s", msg.Symbol)
			}

			select {
			case h.AlertChan <- msg:
			default:
				log.Printf("[dispatcher] alertChan full, dropping %s", msg.Symbol)
			}

			select {
			case h.HistoryChan <- msg:
			default:
				log.Printf("[dispatcher] historyChan full, dropping %s", msg.Symbol)
			}
		}
	}
}
