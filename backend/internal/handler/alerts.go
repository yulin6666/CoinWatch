package handler

import (
	"net/http"

	"coinwatch/backend/internal/cache"
	"coinwatch/backend/internal/model"

	"github.com/gin-gonic/gin"
)

type AlertsHandler struct {
	rdb *cache.Redis
}

func NewAlertsHandler(rdb *cache.Redis) *AlertsHandler {
	return &AlertsHandler{rdb: rdb}
}

func (h *AlertsHandler) GetRecent(c *gin.Context) {
	alerts, err := h.rdb.GetAlerts(c.Request.Context(), 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if alerts == nil {
		alerts = []model.Alert{}
	}
	c.JSON(http.StatusOK, alerts)
}
