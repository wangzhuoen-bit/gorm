package routes

import (
	"github.com/gin-gonic/gin"

	"gin-gorm-demo/controller"
	"gin-gorm-demo/middleware"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine) {
	// 全局中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 用户路由
		userController := controller.NewUserController()
		users := v1.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)
			users.GET("", userController.GetUserList)
			users.GET("/search", userController.SearchUsers)
			users.GET("/statistics", userController.GetUserStatistics)
			users.GET("/:id", userController.GetUser)
			users.GET("/:id/details", userController.GetUserWithDetails)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
		}

		// 产品路由
		productController := controller.NewProductController()
		products := v1.Group("/products")
		{
			products.POST("", productController.CreateProduct)
			products.GET("", productController.GetProductList)
			products.GET("/search", productController.SearchProducts)
			products.GET("/category", productController.GetProductsByCategory)
			products.GET("/in-stock", productController.GetInStockProducts)
			products.GET("/price-range", productController.GetProductsByPriceRange)
			products.GET("/popular", productController.GetPopularProducts)
			products.GET("/sku/:sku", productController.GetProductBySKU)
			products.GET("/:id", productController.GetProduct)
			products.PUT("/:id", productController.UpdateProduct)
			products.PUT("/:id/stock", productController.UpdateProductStock)
			products.DELETE("/:id", productController.DeleteProduct)
		}

		// 订单路由
		orderController := controller.NewOrderController()
		orders := v1.Group("/orders")
		{
			orders.POST("", orderController.CreateOrder)
			orders.GET("/statistics", orderController.GetOrderStatistics)
			orders.GET("/status", orderController.GetOrdersByStatus)
			orders.GET("/user/:user_id", orderController.GetUserOrders)
			orders.GET("/:id", orderController.GetOrder)
			orders.GET("/:id/details", orderController.GetOrderDetails)
			orders.PUT("/:id/pay", orderController.PayOrder)
			orders.PUT("/:id/ship", orderController.ShipOrder)
			orders.PUT("/:id/complete", orderController.CompleteOrder)
			orders.PUT("/:id/cancel", orderController.CancelOrder)
		}
	}
}
