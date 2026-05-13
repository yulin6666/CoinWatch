package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"coinwatch/backend/internal/binance"
	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/config"
	"coinwatch/backend/internal/db"
	"coinwatch/backend/internal/handler"
	"coinwatch/backend/internal/hub"
	"coinwatch/backend/internal/worker"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// --- Infrastructure ---
	rdb, err := cache.New(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	log.Println("[main] Redis connected")

	pg, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pg.Close()
	log.Println("[main] PostgreSQL connected and migrated")

	// --- Context for graceful shutdown ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- Hub + Dispatcher ---
	h := hub.New()
	go h.RunDispatcher(ctx)

	// --- Workers ---
	worker.RunPriceWorkers(ctx, 10, h.PriceChan, rdb)
	worker.RunAlertWorkers(ctx, 5, h.AlertChan, rdb)
	worker.RunHistoryWorkers(ctx, 3, h.HistoryChan, pg)
	worker.RunStatsWorker(ctx, rdb)

	// --- Binance WS client ---
	binanceClient := binance.New(h.IngestChan)
	go binanceClient.Run(ctx)

	// --- HTTP server ---
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// Handlers
	wsHandler := handler.NewWSHandler(rdb)
	wsHandler.StartSubscriber(ctx)

	priceHandler := handler.NewPriceHandler(rdb)
	historyHandler := handler.NewHistoryHandler(pg)
	alertsHandler := handler.NewAlertsHandler(rdb)
	statsHandler := handler.NewStatsHandler(rdb)

	// Routes
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/ws", wsHandler.Handle)

	api := router.Group("/api")
	{
		api.GET("/prices", priceHandler.GetAll)
		api.GET("/history/:symbol", historyHandler.GetBySymbol)
		api.GET("/alerts", alertsHandler.GetRecent)
		api.GET("/stats", statsHandler.GetStats)
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server
	go func() {
		log.Printf("[main] server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[main] shutting down...")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[main] server shutdown: %v", err)
	}
	log.Println("[main] done")
}
