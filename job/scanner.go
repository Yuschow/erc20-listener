package job

import (
	"context"
	"erc20-listener/chain"
	"erc20-listener/env"
	"erc20-listener/logger"
	"erc20-listener/models"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func StartEventScanner(ctx context.Context, db *gorm.DB) {
	intervalStr := env.GetEnv("SCAN_INTERVAL", "1h")
	interval, err := time.ParseDuration(intervalStr)
	if err != nil || interval <= 0 {
		interval = time.Hour
	}
	logger.Log.Infof("Event scanner will run every %s", interval.String())
	// 防重入：同一时间只允许运行一次全量扫描
	gate := make(chan struct{}, 1)
	run := func(trigger string) {
		select {
		case gate <- struct{}{}:
			go func() {
				defer func() { <-gate }()
				if err := ScanEnabledChainsOnce(ctx, db); err != nil {
					logger.Log.WithError(err).Errorf("%s scan failed", trigger)
				}
			}()
		case <-ctx.Done():
			// 退出时直接返回，避免阻塞
			return
		default:
			// 正在扫描时跳过当前触发，避免阻塞 ticker
			logger.Log.Warnf("scan already running, skip (%s)", trigger)
		}
	}
	// 启动先跑一次
	run("initial")

	// 周期执行
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				logger.Log.Info("event scanner stopped")
				return
			case <-ticker.C:
				run("periodic")
			}
		}
	}()
}

func ScanEnabledChainsOnce(ctx context.Context, db *gorm.DB) error {
	// 查询所有启用的链
	var chains []models.Chain
	if err := db.WithContext(ctx).Where("enabled = ?", true).Find(&chains).Error; err != nil {
		logger.Log.Errorf("failed to query enabled chains: %v", err)
		return err
	}
	if len(chains) == 0 {
		logger.Log.Info("no enabled chains found")
		return nil
	}

	// 并发上限（默认 4，可用 SCAN_CONCURRENCY=8 调整）
	limitStr := env.GetEnv("SCAN_CONCURRENCY", "4")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 4
	}

	grp, gctx := errgroup.WithContext(ctx)
	grp.SetLimit(limit)

	for _, ch := range chains {
		ch := ch
		grp.Go(func() error {
			if err := scanChainOnce(gctx, db, ch); err != nil {
				logger.Log.WithError(err).Errorf("scan chain failed key=%s id=%d", ch.Key, ch.ChainID)
				return err
			}
			return nil
		})
	}
	return grp.Wait()
}

func scanChainOnce(ctx context.Context, db *gorm.DB, ch models.Chain) error {
	rpc := firstNonEmpty(ch.RPCHTTP, ch.RPCWS)
	if rpc == "" {
		return nil // 无端点，跳过
	}
	cli, err := chain.NewEthClient(ctx, rpc)
	if err != nil {
		return err
	}
	if nid, err := chain.ChainIDByRPC(ctx, rpc); err == nil {
		logger.Log.Infof("rpc=%s chainID_rpc=%s chainID_cfg=%d", rpc, nid.String(), ch.ChainID)
	}
	defer cli.Close()

	// 获取头部高度
	head, err := cli.BlockNumber(ctx)
	if err != nil {
		return err
	}
	logger.Log.Infof("chain=%s(%d) head=%d", ch.Key, ch.ChainID, head)

	// 计算扫描区间：考虑回滚窗口与确认深度
	from := ch.StartBlock
	if ch.CursorLatest > 0 {
		rollbackFrom := uint64(0)
		if ch.CursorLatest > uint64(ch.ReorgDepth) {
			rollbackFrom = ch.CursorLatest - uint64(ch.ReorgDepth)
		}
		if rollbackFrom > from {
			from = rollbackFrom
		}
	}
	to := head
	if ch.Finality > 0 && head > uint64(ch.Finality) {
		to = head - uint64(ch.Finality)
	}
	if to < from {
		return nil // 无需扫描
	}

	// 从 DB 读取该链启用的合约
	var contracts []models.Contract
	if err := db.WithContext(ctx).
		Where("enabled = ? AND chain_id = ?", true, ch.ChainID).
		Find(&contracts).Error; err != nil {
		logger.Log.Warnf("no contracts configured for chain=%s(%d), skip", ch.Key, ch.ChainID)
	}
	if len(contracts) == 0 {
		// 无合约时跳过扫描，且不推进游标，避免将来新增合约错过历史
		logger.Log.Warnf("no enabled contracts for chain=%s(%d), skip scanning", ch.Key, ch.ChainID)
		return nil
	}
	contractAddresses := make([]common.Address, 0, len(contracts))
	for _, c := range contracts {
		addr := strings.ToLower(strings.TrimSpace(c.Address))
		if addr == "" {
			continue
		}
		contractAddresses = append(contractAddresses, common.HexToAddress(addr))
	}
	logger.Log.Infof("scan cfg chain=%s(%d) addrs=%d", ch.Key, ch.ChainID, len(contractAddresses))
	for _, a := range contractAddresses {
		ok, err := chain.HasCode(ctx, rpc, a)
		if err != nil {
			logger.Log.WithError(err).Warnf("CodeAt error addr=%s", a.Hex())
		} else if !ok {
			logger.Log.Warnf("no code at addr=%s on chain=%d", a.Hex(), ch.ChainID)
		}
	}

	transferTopic := chain.ERC20TransferTopic
	// 批大小（可通过环境变量配置）
	batch := uint64(100)
	if v := env.GetEnv("SCAN_BLOCK_BATCH", ""); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil && n > 0 {
			batch = n
		}
	}
	for f := from; f <= to; f += batch {
		// 提前响应优雅退出
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		// 溢出保护
		t := min(f+batch-1, to)
		q := ethereum.FilterQuery{
			FromBlock: big.NewInt(int64(f)),
			ToBlock:   big.NewInt(int64(t)),
			Addresses: contractAddresses,
			Topics:    [][]common.Hash{{transferTopic}},
		}

		logs, err := cli.FilterLogs(ctx, q)
		if err != nil {
			logger.Log.WithError(err).WithField("query", q).Error("ScanOne error")
			return err
		}

		// 解析 logs → models.TransferEvent（注意地址/哈希小写）并批量 upsert
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// 清理该链在 [from, to] 区间的旧事件
			if err := tx.Where("chain_id = ? AND block_number BETWEEN ? AND ?", ch.ChainID, f, t).
				Delete(&models.TransferEvent{}).Error; err != nil {
				return err
			}

			// 批量写入新事件
			events := make([]models.TransferEvent, 0, len(logs))
			for _, l := range logs {
				// 安全检查，避免越界
				if len(l.Topics) < 3 {
					continue
				}
				ev := models.TransferEvent{
					ChainID:     ch.ChainID,
					BlockNumber: l.BlockNumber,
					BlockHash:   l.BlockHash.Hex(),
					TxHash:      l.TxHash.Hex(),
					LogIndex:    l.Index,
					Contract:    strings.ToLower(l.Address.Hex()),
					From:        strings.ToLower(common.BytesToAddress(l.Topics[1].Bytes()).Hex()),
					To:          strings.ToLower(common.BytesToAddress(l.Topics[2].Bytes()).Hex()),
					Value:       new(big.Int).SetBytes(l.Data).String(),
					Removed:     l.Removed,
				}
				events = append(events, ev)
			}
			if len(events) > 0 {
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "chain_id"}, {Name: "tx_hash"}, {Name: "log_index"}},
					DoNothing: true, // SQLite -> INSERT OR IGNORE
				}).Create(&events).Error; err != nil {
					return err
				}
			}
			// 更新游标到当前批次末尾（即使没有日志也推进）
			now := time.Now()
			if err := tx.Model(&models.Chain{}).
				Where("id = ?", ch.ID).
				Updates(map[string]any{
					"cursor_latest":    t,
					"cursor_confirmed": t,
					"last_indexed_at":  now,
					"last_error":       "",
				}).Error; err != nil {
				return err
			}
			return nil
		}); err != nil {
			return err
		}
		logger.Log.Infof("scanned chain=%s(%d) blocks [%d, %d], logs=%d", ch.Key, ch.ChainID, f, t, len(logs))
	}

	return nil
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
