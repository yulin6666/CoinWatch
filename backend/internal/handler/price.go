package handler

import (
	"net/http"

	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/model"

	"github.com/gin-gonic/gin"
)

type PriceHandler struct {
	rdb *cache.Redis
}

func NewPriceHandler(rdb *cache.Redis) *PriceHandler {
	return &PriceHandler{rdb: rdb}
}

func (h *PriceHandler) GetAll(c *gin.Context) {
	prices, err := h.rdb.GetAllPrices(c.Request.Context(), model.Symbols)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, prices)
}
