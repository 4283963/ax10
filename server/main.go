package main

import (
	"fmt"
	"net/http"

	"ordering-system/config"
	"ordering-system/handler"
	"ordering-system/middleware"
	"ordering-system/model"
	"ordering-system/repository"
	"ordering-system/seed"
	"ordering-system/service"
	"ordering-system/ws"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logger, _ := zap.NewProduction()
	zap.ReplaceGlobals(logger)
	defer logger.Sync()

	config.Load()

	db, err := gorm.Open(mysql.Open(config.C.MySQL.DSN), &gorm.Config{})
	if err != nil {
		zap.L().Fatal("connect mysql failed", zap.Error(err))
	}

	db.AutoMigrate(
		&model.Table{},
		&model.DishCategory{},
		&model.Dish{},
		&model.Order{},
		&model.OrderItem{},
		&model.Payment{},
	)

	seed.Seed(db)

	rdb := redis.NewClient(&redis.Options{
		Addr:     config.C.Redis.Addr,
		Password: config.C.Redis.Password,
		DB:       config.C.Redis.DB,
	})

	hub := ws.NewHub(rdb)
	go hub.Run()

	tableRepo := repository.NewTableRepo(db)
	dishRepo := repository.NewDishRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)

	tableSvc := service.NewTableService(tableRepo)
	dishSvc := service.NewDishService(dishRepo)
	cartSvc := service.NewCartService(rdb, dishRepo)
	orderSvc := service.NewOrderService(orderRepo, tableRepo, cartSvc, rdb)
	paymentSvc := service.NewPaymentService(paymentRepo, orderRepo, hub, rdb)
	wsSvc := service.NewWebSocketService(hub, rdb)

	tableH := handler.NewTableHandler(tableSvc)
	dishH := handler.NewDishHandler(dishSvc)
	cartH := handler.NewCartHandler(cartSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	paymentH := handler.NewPaymentHandler(paymentSvc)
	wsH := handler.NewWebSocketHandler(wsSvc, hub)

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "success",
				"data":    gin.H{"status": "ok"},
			})
		})

		api.GET("/tables/:tableId", tableH.GetTable)
		api.GET("/categories", dishH.ListCategories)
		api.GET("/dishes", dishH.ListDishes)
		api.GET("/dishes/:id", dishH.GetDish)
		api.GET("/cart/:tableId", cartH.GetCart)
		api.POST("/cart/:tableId/add", cartH.AddItem)
		api.POST("/cart/:tableId/update", cartH.UpdateItem)
		api.POST("/cart/:tableId/remove", cartH.RemoveItem)
		api.POST("/cart/:tableId/clear", cartH.ClearCart)
		api.POST("/orders", orderH.SubmitOrder)
		api.GET("/orders/:orderId", orderH.GetOrder)

		api.POST("/payments/split/:tableId", paymentH.SplitBill)
		api.GET("/payments/:paymentId", paymentH.GetPayment)
		api.POST("/payments/:paymentId/pay", paymentH.ProcessPayment)
		api.GET("/payments/order/:orderId", paymentH.GetPaymentsByOrder)
	}

	r.GET("/ws/ordering/:tableId/:userId", wsH.HandleWebSocket)

	addr := fmt.Sprintf(":%d", config.C.Server.Port)
	zap.L().Info("server starting", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		zap.L().Fatal("server start failed", zap.Error(err))
	}
}
