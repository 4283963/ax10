package handler

import (
	"net/http"
	"ordering-system/model"
	"ordering-system/service"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

type SplitBillRequest struct {
	OrderID string `json:"orderId" binding:"required"`
	UserID  string `json:"userId" binding:"required"`
}

func (h *PaymentHandler) SplitBill(c *gin.Context) {
	tableID := c.Param("tableId")
	if tableID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "tableId is required",
			"data":    nil,
		})
		return
	}

	var req SplitBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
			"data":    nil,
		})
		return
	}

	result, err := h.paymentService.SplitBill(c.Request.Context(), req.OrderID, tableID, req.UserID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    result,
	})
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	paymentID := c.Param("paymentId")
	if paymentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "paymentId is required",
			"data":    nil,
		})
		return
	}

	payment, err := h.paymentService.GetPayment(c.Request.Context(), paymentID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    404,
			"message": "payment not found",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    payment,
	})
}

type ProcessPaymentRequest struct {
	PayMethod     string `json:"payMethod"`
	TransactionID string `json:"transactionId"`
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	paymentID := c.Param("paymentId")
	if paymentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "paymentId is required",
			"data":    nil,
		})
		return
	}

	var req ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
			"data":    nil,
		})
		return
	}

	payment, err := h.paymentService.ProcessPayment(c.Request.Context(), paymentID, req.PayMethod, req.TransactionID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    payment,
	})
}

func (h *PaymentHandler) GetPaymentsByOrder(c *gin.Context) {
	orderID := c.Param("orderId")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "orderId is required",
			"data":    nil,
		})
		return
	}

	payments, err := h.paymentService.GetPaymentsByOrder(c.Request.Context(), orderID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	paidCount := 0
	for _, p := range payments {
		if p.Status == model.PaymentStatusPaid {
			paidCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"payments":  payments,
			"total":     len(payments),
			"paidCount": paidCount,
			"allPaid":   paidCount == len(payments),
		},
	})
}
