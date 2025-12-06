package handlers

import (
	"net/http"
	"strconv"

	"go-wallet-service/internal/service/ledger"
	"go-wallet-service/pkg/middleware"

	"github.com/gin-gonic/gin"
)

type LedgerHandler struct {
	ledgerSvc *ledger.Service
}

func NewLedgerHandler(ledgerSvc *ledger.Service) *LedgerHandler {
	return &LedgerHandler{ledgerSvc: ledgerSvc}
}

func (h *LedgerHandler) GetLedger(c *gin.Context) {
	userID := middleware.GetUserID(c)

	limit := 50
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	entries, err := h.ledgerSvc.GetUserLedger(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"entries": entries, "count": len(entries)})
}


