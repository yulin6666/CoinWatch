package handler

import (
	"net/http"

	"coinwatch/backend/internal/cache"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type StatsHandler struct {
	rdb *cache.Redis
}

func NewStatsHandler(rdb *cache.Redis) *StatsHandler {
	return &StatsHandler{rdb: rdb}
}

func (h *StatsHandler) GetStats(c *gin.Context) {
	stats, err := h.rdb.GetStats(c.Request.Context())
	if err == redis.Nil {
		c.JSON(http.StatusOK, gin.H{"message": "stats not yet available"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}
