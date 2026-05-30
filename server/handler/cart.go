package handler

import (
	"net/http"

	"ordering-system/service"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	svc *service.CartService
}

func NewCartHandler(svc *service.CartService) *CartHandler {
	return &CartHandler{svc: svc}
}

type AddItemReq struct {
	DishID   uint   `json:"dishId"`
	Quantity int    `json:"quantity"`
	UserID   string `json:"userId"`
	UserName string `json:"userName"`
}

type UpdateItemReq struct {
	DishID   uint   `json:"dishId"`
	Quantity int    `json:"quantity"`
	UserID   string `json:"userId"`
}

type RemoveItemReq struct {
	DishID uint   `json:"dishId"`
	UserID string `json:"userId"`
}

type ClearCartReq struct {
	UserID string `json:"userId"`
}

func (h *CartHandler) GetCart(c *gin.Context) {
	tableID := c.Param("tableId")
	cart, err := h.svc.GetCart(c.Request.Context(), tableID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "failed to get cart",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    cart,
	})
}

func (h *CartHandler) AddItem(c *gin.Context) {
	tableID := c.Param("tableId")
	var req AddItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "invalid request",
			"data":    nil,
		})
		return
	}

	if err := h.svc.AddItem(c.Request.Context(), tableID, req.DishID, req.Quantity, req.UserID, req.UserName); err != nil {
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
		"data":    nil,
	})
}

func (h *CartHandler) UpdateItem(c *gin.Context) {
	tableID := c.Param("tableId")
	var req UpdateItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "invalid request",
			"data":    nil,
		})
		return
	}

	if err := h.svc.UpdateItem(c.Request.Context(), tableID, req.DishID, req.Quantity, req.UserID); err != nil {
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
		"data":    nil,
	})
}

func (h *CartHandler) RemoveItem(c *gin.Context) {
	tableID := c.Param("tableId")
	var req RemoveItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "invalid request",
			"data":    nil,
		})
		return
	}

	if err := h.svc.RemoveItem(c.Request.Context(), tableID, req.DishID, req.UserID); err != nil {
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
		"data":    nil,
	})
}

func (h *CartHandler) ClearCart(c *gin.Context) {
	tableID := c.Param("tableId")
	var req ClearCartReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "invalid request",
			"data":    nil,
		})
		return
	}

	if err := h.svc.ClearCart(c.Request.Context(), tableID, req.UserID); err != nil {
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
		"data":    nil,
	})
}
