package handler

import (
	"net/http"

	"ordering-system/service"

	"github.com/gin-gonic/gin"
)

type TableHandler struct {
	svc *service.TableService
}

func NewTableHandler(svc *service.TableService) *TableHandler {
	return &TableHandler{svc: svc}
}

func (h *TableHandler) GetTable(c *gin.Context) {
	tableID := c.Param("tableId")
	table, err := h.svc.GetTable(tableID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1,
			"message": "table not found",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    table,
	})
}
