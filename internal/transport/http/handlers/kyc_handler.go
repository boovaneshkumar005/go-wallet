package handlers

import (
	"net/http"

	"go-wallet-service/internal/service/kyc"
	"go-wallet-service/pkg/middleware"

	"github.com/gin-gonic/gin"
)

type KYCHandler struct {
	kycSvc *kyc.Service
}

func NewKYCHandler(kycSvc *kyc.Service) *KYCHandler {
	return &KYCHandler{kycSvc: kycSvc}
}

func (h *KYCHandler) GetKYCStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	kyc, err := h.kycSvc.GetKYCStatus(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "KYC record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"kyc": kyc})
}

func (h *KYCHandler) UpgradeToMinimal(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req kyc.UpgradeKYCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	kyc, err := h.kycSvc.UpgradeToMinimal(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"kyc": kyc})
}

func (h *KYCHandler) UpgradeToFull(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req kyc.UpgradeKYCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	kyc, err := h.kycSvc.UpgradeToFull(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"kyc": kyc})
}


