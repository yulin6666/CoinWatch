package handler

import (
	"net/http"
	"strings"

	"coinwatch/backend/internal/db"
	"coinwatch/backend/internal/model"

	"github.com/gin-gonic/gin"
)

type HistoryHandler struct {
	pg *db.Postgres
}

func NewHistoryHandler(pg *db.Postgres) *HistoryHandler {
	return &HistoryHandler{pg: pg}
}

func (h *HistoryHandler) GetBySymbol(c *gin.Context) {
	symbol := strings.ToUpper(c.Param("symbol"))
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}

	history, err := h.pg.GetHistory(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if history == nil {
		history = []model.PriceHistory{}
	}
	c.JSON(http.StatusOK, history)
}
