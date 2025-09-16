package main

import (
	"erc20-listener/handlers"
	"erc20-listener/logger"
	"erc20-listener/middleware"
	"erc20-listener/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// 接入自定义访问日志
	r.Use(middleware.NewAccessLogger(
		middleware.BuildAccessLoggerConfig(logger.Log),
	))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	// --- API 路由 ---
	api := r.Group("/api/v1")
	// 链相关
	// 链路由注册到 /api/v1/chains
	chainSvc := service.NewChainService(db)
	chainH := handlers.NewChainHandler(chainSvc)
	chainGroup := api.Group("/chains")
	chainH.Register(chainGroup)
	// 用户相关
	userSvc := service.NewUserService(db)
	userH := handlers.NewUserHandler(userSvc)
	userGroup := api.Group("/users")
	userH.Register(userGroup)
	// 账户相关
	userAddressSvc := service.NewUserAddressService(db)
	userAddressH := handlers.NewUserAddressHandler(userAddressSvc)
	userBalanceSvc := service.NewUserBalanceService(db)
	userBalanceH := handlers.NewUserBalanceHandler(userBalanceSvc)
	balanceChangeSvc := service.NewBalanceChangeService(db)
	balanceChangeH := handlers.NewBalanceChangeHandler(balanceChangeSvc)
	accountGroup := api.Group("/accounts")
	userAddressH.Register(accountGroup)
	userBalanceH.Register(accountGroup)
	balanceChangeH.Register(accountGroup)
	// 合约相关
	contractSvc := service.NewContractService(db)
	contractH := handlers.NewContractHandlers(contractSvc)
	contractGroup := api.Group("/contract")
	contractH.Register(contractGroup)
	return r
}
