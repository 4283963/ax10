package handler

import (
	"net/http"

	"ordering-system/service"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

type SubmitOrderReq struct {
	TableID       string `json:"tableId"`
	SubmittedBy   string `json:"submittedBy"`
	CustomerCount int    `json:"customerCount"`
	Remark        string `json:"remark"`
}

func (h *OrderHandler) SubmitOrder(c *gin.Context) {
	var req SubmitOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "invalid request",
			"data":    nil,
		})
		return
	}

	order, err := h.svc.SubmitOrder(c.Request.Context(), req.TableID, req.SubmittedBy, req.CustomerCount, req.Remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    order,
	})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderID := c.Param("orderId")
	order, err := h.svc.GetOrder(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1,
			"message": "order not found",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    order,
	})
}
