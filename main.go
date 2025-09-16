package main

import (
	"context"
	"erc20-listener/db"
	"erc20-listener/env"
	"erc20-listener/job"
	"erc20-listener/logger"
	"erc20-listener/models"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Overload(".env", ".env.local")
	logger.InitLogger()
	logger.Log.Info("starting server...")
	// 根 context，用于优雅退出
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- 初始化数据库（GORM） ---
	dbcfg := db.LoadConfigFromEnv()
	logger.Log.Infof("DB config: %+v", dbcfg)
	gdb, err := db.Open(context.Background(), dbcfg)
	if err != nil {
		logger.Log.Fatalf("failed to open database: %v", err)
	}
	// 关闭底层连接
	if sqlDB, err2 := gdb.DB(); err2 == nil {
		defer sqlDB.Close()
	}
	// 迁移（创建/更新表结构）
	if err := models.AutoMigrate(gdb); err != nil {
		logger.Log.Fatalf("auto migrate failed: %v", err)
	}
	logger.Log.Infof("database connected: driver=%s host=%s db=%s", dbcfg.Driver, dbcfg.Host, dbcfg.Name)
	// --- 启动链监听 ---
	// ctx := context.Background()
	// lis, store, err := chain.BootstrapChainListener(ctx)
	// if err != nil {
	// 	logger.Log.Fatalf("failed to start chain listener: %v", err)
	// }
	// _ = lis
	// _ = store

	// 路由与 HTTP Server
	r := SetRouter(gdb)
	port := env.GetEnv("PORT", "8080")
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}
	// --- 启动链同步定时任务 ---
	job.StartEventScanner(ctx, gdb)
	job.StartPointsAccrual(ctx, gdb)

	// 启动 HTTP 服务（放到 goroutine，避免阻塞）
	go func() {
		logger.Log.Infof("listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("http server error: %v", err)
		}
	}()

	// 捕获退出信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 阻塞直到收到信号
	sig := <-sigCh
	logger.Log.Infof("received signal: %s, shutting down...", sig)

	// 触发取消，通知内部 goroutine 退出
	cancel()

	// 优雅关闭 HTTP 服务（带超时）
	grace, _ := time.ParseDuration(env.GetEnv("SHUTDOWN_GRACE_PERIOD", "5s"))
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), grace)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Errorf("server shutdown error: %v", err)
	}

	logger.Log.Info("shutdown complete")
}
