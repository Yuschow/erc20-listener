package chain

import (
	"context"
	"strings"
	"time"

	"erc20-listener/logger"
)

// Listener 负责订阅或轮询事件
type Listener struct {
	cfg    FilterConfig
	client *EthClient
	store  *EventStore
	ctx    context.Context
	cancel context.CancelFunc
}

// NewListener 创建监听器
func NewListener(parent context.Context, client *EthClient, cfg FilterConfig, store *EventStore) *Listener {
	ctx, cancel := context.WithCancel(parent)
	return &Listener{
		cfg:    cfg,
		client: client,
		store:  store,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start 启动监听（当前放一个 goroutine 框架 + TODO）
func (l *Listener) Start() {
	go l.loop()
}

func (l *Listener) loop() {
	logger.Log.Info("listener loop started")
	defer logger.Log.Info("listener loop exited")
	// TODO:
	// 1. 构建 FilterQuery (包含地址 & Transfer 事件 topic)
	// 2. 订阅 logs (client.raw.SubscribeFilterLogs) 或 定时轮询
	// 3. 解析日志 -> TransferEvent -> l.store.Add
	// 4. 处理重连、指数退避
	// 暂时用一个心跳占位
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-l.ctx.Done():
			return
		case <-ticker.C:
			logger.Log.Debug("listener heartbeat (TODO implement subscription)")
		}
	}
}

func (l *Listener) Stop() {
	l.cancel()
}

// ParseAddresses 工具：从逗号分隔字符串解析合约地址（外部可用）
func ParseAddresses(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
