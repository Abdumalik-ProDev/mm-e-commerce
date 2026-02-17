package http

import (
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"

	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/interfaces/http/handler"
	"go-commerce/internal/interfaces/http/middleware"
)

type Handlers struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	User      *handler.UserHandler
	Product   *handler.ProductHandler
	Inventory *handler.InventoryHandler
	Cart      *handler.CartHandler
	Order     *handler.OrderHandler
	Payment   *handler.PaymentHandler
}

func NewRouter(tokenMgr ports.TokenManager, handlers Handlers, logMw gin.HandlerFunc, recoveryMw gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestID(), logMw, recoveryMw)

	r.GET("/health/live", handlers.Health.Live)
	r.GET("/health/ready", handlers.Health.Ready)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", handlers.Auth.Register)
		auth.POST("/login", handlers.Auth.Login)
		auth.POST("/refresh", handlers.Auth.Refresh)
		auth.POST("/logout", handlers.Auth.Logout)

		v1.GET("/products", handlers.Product.List)
		v1.GET("/products/:id", handlers.Product.GetByID)
		v1.GET("/inventory/:productID", handlers.Inventory.Get)
	}

	secured := v1.Group("/")
	secured.Use(middleware.Auth(tokenMgr))
	{
		secured.GET("/users/me", handlers.User.GetMe)
		secured.PATCH("/users/me", handlers.User.UpdateMe)

		admin := secured.Group("/admin")
		admin.Use(middleware.RequireRoles(common.RoleAdmin))
		admin.GET("/users", handlers.User.ListUsers)
		admin.POST("/users/sellers", handlers.User.CreateSeller)

		sellerAdmin := secured.Group("/")
		sellerAdmin.Use(middleware.RequireRoles(common.RoleAdmin, common.RoleSeller))
		sellerAdmin.POST("/products", handlers.Product.Create)
		sellerAdmin.PATCH("/products/:id", handlers.Product.Update)
		sellerAdmin.DELETE("/products/:id", handlers.Product.Delete)
		sellerAdmin.PUT("/inventory/:productID", handlers.Inventory.Update)

		customer := secured.Group("/")
		customer.Use(middleware.RequireRoles(common.RoleCustomer))
		customer.GET("/cart", handlers.Cart.Get)
		customer.POST("/cart/items", handlers.Cart.AddItem)
		customer.PATCH("/cart/items/:itemID", handlers.Cart.UpdateItem)
		customer.DELETE("/cart/items/:itemID", handlers.Cart.DeleteItem)
		customer.DELETE("/cart", handlers.Cart.Clear)
		customer.POST("/orders/checkout", handlers.Order.Checkout)

		secured.GET("/orders", handlers.Order.List)
		secured.GET("/orders/:id", handlers.Order.GetByID)
		secured.POST("/payments/:orderID/pay", handlers.Payment.Pay)
	}

	return r
}
