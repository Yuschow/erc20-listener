package job

import (
	"context"
	"erc20-listener/env"
	"erc20-listener/logger"
	"erc20-listener/models"
	"fmt"
	"math/big"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 每次运行：对每条链，将 BalanceChange/UserBalance 从投影游标推进到该链 cursor_confirmed
func ProjectBalancesUpToConfirmed(ctx context.Context, db *gorm.DB) error {
	// 找出启用链及其 confirmed 游标
	var chains []models.Chain
	if err := db.WithContext(ctx).Where("enabled = ?", true).Find(&chains).Error; err != nil {
		return err
	}
	logger.Log.Infof("projecting balances for %d chains", len(chains))
	for _, ch := range chains {
		logger.Log.Infof("projecting balances for chain %s(%d) confirmed=%d", ch.Key, ch.ChainID, ch.CursorConfirmed)
		// 合约地址 → TokenID（此处用 Contract.ID 充当；如有 Token 表请替换）
		var contracts []models.Contract
		if err := db.WithContext(ctx).
			Where("enabled = ? AND chain_id = ?", true, ch.ChainID).
			Find(&contracts).Error; err != nil {
			return err
		}

		tokenIDByAddr := make(map[string]uint, len(contracts))
		for _, c := range contracts {
			tokenIDByAddr[strings.ToLower(c.Address)] = uint(c.ID)
		}
		// 读取/初始化投影游标
		var cur models.BalanceProjectionCursor
		if err := db.WithContext(ctx).
			Where("chain_id = ?", ch.ChainID).
			First(&cur).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				cur = models.BalanceProjectionCursor{ChainID: ch.ChainID, LastBlock: 0}
				if err := db.WithContext(ctx).Create(&cur).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
		from := cur.LastBlock + 1
		to := ch.CursorConfirmed
		if to == 0 || to < from {
			continue
		}

		// 批处理事件，按区块递增推进
		const batch = 200
		for f := from; f <= to; f += batch {
			// logger.Log.Infof("projecting balances for chain %s(%d) blocks [%d,%d]", ch.Key, ch.ChainID, f, min(f+batch-1, to))
			// 提前响应取消
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			t := min(f+batch-1, to)

			// 取本链 [f,t] 的 TransferEvent
			var evs []models.TransferEvent
			if err := db.WithContext(ctx).
				Where("chain_id = ? AND block_number BETWEEN ? AND ?", ch.ChainID, f, t).
				Order("block_number ASC, log_index ASC").
				Find(&evs).Error; err != nil {
				return err
			}
			if len(evs) == 0 {
				// 推进投影游标
				if err := db.WithContext(ctx).Model(&models.BalanceProjectionCursor{}).
					Where("chain_id = ?", ch.ChainID).
					Update("last_block", t).Error; err != nil {
					return err
				}
				continue
			}

			// 准备地址 → 用户映射
			addrSet := make(map[string]struct{})
			for _, ev := range evs {
				if ev.From != "" {
					addrSet[strings.ToLower(ev.From)] = struct{}{}
				}
				if ev.To != "" {
					addrSet[strings.ToLower(ev.To)] = struct{}{}
				}
			}
			addrList := make([]string, 0, len(addrSet))
			for a := range addrSet {
				if a == "" {
					continue
				}
				addrList = append(addrList, a)
			}
			userMap := make(map[string]uint, len(addrList))
			if len(addrList) > 0 {
				var uas []models.UserAddress
				if err := db.WithContext(ctx).
					Where("chain_id = ? AND lower(address) IN ?", ch.ChainID, addrList).
					Find(&uas).Error; err != nil {
					return err
				}
				for _, ua := range uas {
					userMap[strings.ToLower(ua.Address)] = ua.UserID
				}
			}

			// 事务：删除旧变更 → 写新变更 → 计算净变更更新 UserBalance → 推进投影游标
			if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				// 汇总将被替换的旧变更（净撤销）
				oldSum := make(map[[2]uint]*big.Int)
				var oldRows []models.BalanceChange
				if err := tx.
					Where("chain_id = ? AND block_number BETWEEN ? AND ?", ch.ChainID, f, t).
					Find(&oldRows).Error; err != nil {
					return err
				}
				for _, r := range oldRows {
					k := [2]uint{r.UserID, r.TokenID}
					if oldSum[k] == nil {
						oldSum[k] = new(big.Int)
					}
					if z, ok := new(big.Int).SetString(r.Delta, 10); ok {
						oldSum[k].Add(oldSum[k], z)
					}
				}
				if err := tx.
					Where("chain_id = ? AND block_number BETWEEN ? AND ?", ch.ChainID, f, t).
					Delete(&models.BalanceChange{}).Error; err != nil {
					return err
				}

				// 生成新的 BalanceChange
				bcs := make([]models.BalanceChange, 0, len(evs)*2)
				for _, ev := range evs {
					if ev.Removed {
						continue
					}
					contractLower := strings.ToLower(ev.Contract)
					tokenID, ok := tokenIDByAddr[contractLower]
					if !ok {
						logger.Log.Warnf("unknown contract %s on chain %d", ev.Contract, ch.ChainID)
						continue
					}
					val := new(big.Int)
					if _, ok := val.SetString(ev.Value, 10); !ok {
						return fmt.Errorf("invalid value '%s' in event tx=%s", ev.Value, ev.TxHash)
					}

					// from（非零地址）
					fromAddr := strings.ToLower(ev.From)
					toAddr := strings.ToLower(ev.To)
					zero := "0x0000000000000000000000000000000000000000"

					if fromAddr != "" && fromAddr != zero {
						if uid, ok := userMap[fromAddr]; ok {
							reason := "transfer_out"
							if toAddr == zero {
								reason = "burn"
							}
							bcs = append(bcs, models.BalanceChange{
								ChainID:     ch.ChainID,
								UserID:      uid,
								TokenID:     tokenID,
								Delta:       new(big.Int).Neg(val).String(),
								BlockNumber: ev.BlockNumber,
								TxHash:      ev.TxHash,
								LogIndex:    ev.LogIndex,
								Reason:      reason,
							})
						}
					}
					if toAddr != "" && toAddr != zero {
						if uid, ok := userMap[toAddr]; ok {
							reason := "transfer_in"
							if fromAddr == zero {
								reason = "mint"
							}
							bcs = append(bcs, models.BalanceChange{
								ChainID:     ch.ChainID,
								UserID:      uid,
								TokenID:     tokenID,
								Delta:       val.String(),
								BlockNumber: ev.BlockNumber,
								TxHash:      ev.TxHash,
								LogIndex:    ev.LogIndex,
								Reason:      reason,
							})
						}
					}
				}
				if len(bcs) == 0 {
					logger.Log.Debugf("no matched user addresses chain=%d range=[%d,%d]", ch.ChainID, f, t)
				}
				if len(bcs) > 0 {
					if err := tx.Clauses(clause.OnConflict{
						DoNothing: true,
					}).Create(&bcs).Error; err != nil {
						return err
					}
				}

				// 计算新批次合计并做净变更更新 UserBalance
				newSum := make(map[[2]uint]*big.Int)
				for _, r := range bcs {
					k := [2]uint{r.UserID, r.TokenID}
					if newSum[k] == nil {
						newSum[k] = new(big.Int)
					}
					if z, ok := new(big.Int).SetString(r.Delta, 10); ok {
						newSum[k].Add(newSum[k], z)
					}
				}
				seen := make(map[[2]uint]struct{})
				for k := range oldSum {
					seen[k] = struct{}{}
				}
				for k := range newSum {
					seen[k] = struct{}{}
				}
				for k := range seen {
					net := new(big.Int)
					if v := newSum[k]; v != nil {
						net.Add(net, v)
					}
					if v := oldSum[k]; v != nil {
						net.Sub(net, v)
					}
					if net.Sign() == 0 {
						continue
					}
					uid, tid := k[0], k[1]
					var ub models.UserBalance
					err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
						Where("user_id = ? AND token_id = ? AND chain_id = ?", uid, tid, ch.ChainID).
						First(&ub).Error
					switch err {
					case nil:
						cur := new(big.Int)
						if ub.Balance != "" {
							if z, ok := new(big.Int).SetString(ub.Balance, 10); ok {
								cur = z
							}
						}
						cur.Add(cur, net)
						// 防护：余额不能为负（通常是回放不完整导致）
						if cur.Sign() < 0 {
							logger.Log.Warnf("user balance would go negative; clamp to 0 chain=%d user=%d token=%d", ch.ChainID, uid, tid)
							cur.SetInt64(0)
						}
						ub.Balance = cur.String()
						if err := tx.Save(&ub).Error; err != nil {
							return err
						}
					case gorm.ErrRecordNotFound:
						// 新建时也保护负数
						if net.Sign() < 0 {
							logger.Log.Warnf("user balance negative on create; clamp to 0 chain=%d user=%d token=%d", ch.ChainID, uid, tid)
							net.SetInt64(0)
						}
						ub = models.UserBalance{ChainID: ch.ChainID, UserID: uid, TokenID: tid, Balance: net.String()}
						if err := tx.Create(&ub).Error; err != nil {
							return err
						}
					default:
						return err
					}
				}

				// 推进投影游标
				return tx.Model(&models.BalanceProjectionCursor{}).
					Where("chain_id = ?", ch.ChainID).
					Update("last_block", t).Error
			}); err != nil {
				return err
			}

			logger.Log.Infof("projected balances chain=%s(%d) blocks [%d,%d], events=%d",
				ch.Key, ch.ChainID, f, t, len(evs))
		}
	}
	return nil
}

func StartPointsAccrual(ctx context.Context, db *gorm.DB) {
	// 每小时一次
	intervalStr := env.GetEnv("SCAN_POINTS_INTERVAL", "1h")
	interval, err := time.ParseDuration(intervalStr)
	if err != nil || interval <= 0 {
		interval = time.Hour
	}
	logger.Log.Infof("Event points will run every %s", interval.String())
	gate := make(chan struct{}, 1)

	run := func(trigger string) {
		select {
		case gate <- struct{}{}:
			go func() {
				defer func() { <-gate }()
				if err := accrueOnce(ctx, db); err != nil {
					logger.Log.WithError(err).Errorf("points accrual (%s) failed", trigger)
				}
			}()
		default:
			logger.Log.Warn("points accrual already running, skip")
		}
	}

	run("initial")
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				logger.Log.Info("points accrual stopped")
				return
			case <-ticker.C:
				run("periodic")
			}
		}
	}()
}

func accrueOnce(ctx context.Context, db *gorm.DB) error {
	// 先确保余额投影最新
	if err := ProjectBalancesUpToConfirmed(ctx, db); err != nil {
		return err
	}
	// 配置
	rateStr := env.GetEnv("POINTS_RATE", "0.05")
	scale := uint(18)
	if v := env.GetEnv("POINTS_DECIMALS", ""); v != "" {
		if n, ok := new(big.Int).SetString(v, 10); ok && n.Sign() >= 0 {
			scale = uint(n.Uint64())
		}
	}
	rate := new(big.Rat)
	if _, ok := rate.SetString(rateStr); !ok {
		rate.SetFloat64(0.05)
	}
	now := time.Now().UTC()
	hourStart := now.Truncate(time.Hour).Add(-time.Hour)

	// 按链循环
	var chains []models.Chain
	if err := db.WithContext(ctx).Where("enabled = ?", true).Find(&chains).Error; err != nil {
		return err
	}
	for _, ch := range chains {
		// 1) 聚合该链用户总余额
		const page = 1000
		userSum := make(map[uint]*big.Int) // userID -> sum(balance)
		for offset := 0; ; offset += page {
			var rows []models.UserBalance
			if err := db.WithContext(ctx).
				Where("chain_id = ?", ch.ChainID).
				Order("id asc").Limit(page).Offset(offset).
				Find(&rows).Error; err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}
			for _, r := range rows {
				bi := new(big.Int)
				if r.Balance != "" {
					if z, ok := new(big.Int).SetString(r.Balance, 10); ok {
						bi = z
					}
				}
				// 只统计正余额（≤0 的忽略）
				if bi.Sign() <= 0 {
					continue
				}
				sum := userSum[r.UserID]
				if sum == nil {
					sum = new(big.Int)
					userSum[r.UserID] = sum
				}
				sum.Add(sum, bi)
			}
		}

		// 2) 计算本小时积分 items（该链）
		tenPow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
		type item struct {
			userID uint
			amtStr string
		}
		items := make([]item, 0, len(userSum))
		for uid, bal := range userSum {
			r := new(big.Rat).Mul(new(big.Rat).SetInt(bal), rate)
			r.Mul(r, new(big.Rat).SetInt(tenPow)) // 放大
			i := new(big.Int)
			i.Div(r.Num(), r.Denom())         // 向下取整
			amt := formatFixed(i, int(scale)) // 定点字符串
			items = append(items, item{userID: uid, amtStr: amt})
		}

		// 3) 事务：净变更更新该链的积分明细与聚合
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// 读取该链“本小时”所有旧记录（不筛 user），以便对掉到 0 的用户写 0 覆盖
			old := make(map[uint]string)
			var olds []models.PointsAccrual
			if err := tx.
				Where("chain_id = ? AND hour_start = ?", ch.ChainID, hourStart).
				Find(&olds).Error; err != nil {
				return err
			}
			for _, o := range olds {
				old[o.UserID] = o.Amount
			}

			// items 里加入“本次没命中但之前有旧值”的用户，金额写 0（用于回滚旧值）
			zeroAmt := formatFixed(new(big.Int), int(scale)) // "0.000...（scale位）"
			userIDsSet := make(map[uint]struct{}, len(items)+len(old))
			for _, it := range items {
				userIDsSet[it.userID] = struct{}{}
			}
			for uid := range old {
				if _, ok := userIDsSet[uid]; !ok {
					items = append(items, item{userID: uid, amtStr: zeroAmt})
					userIDsSet[uid] = struct{}{}
				}
			}
			// 构建 IN 集
			userIDs := make([]uint, 0, len(userIDsSet))
			for uid := range userIDsSet {
				userIDs = append(userIDs, uid)
			}

			// 先删后写（仅针对本次涉及到的 user 集）
			if len(userIDs) > 0 {
				if err := tx.
					Where("chain_id = ? AND hour_start = ? AND user_id IN ?", ch.ChainID, hourStart, userIDs).
					Delete(&models.PointsAccrual{}).Error; err != nil {
					return err
				}
			}

			// 写入新的本小时明细（覆盖写）
			if len(items) > 0 {
				rows := make([]models.PointsAccrual, 0, len(items))
				for _, it := range items {
					rows = append(rows, models.PointsAccrual{
						ChainID:   ch.ChainID,
						UserID:    it.userID,
						HourStart: hourStart,
						Amount:    it.amtStr,
						Rate:      rateStr,
						Decimals:  scale,
					})
				}
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "chain_id"}, {Name: "user_id"}, {Name: "hour_start"}},
					DoUpdates: clause.AssignmentColumns([]string{"amount", "rate", "decimals", "updated_at"}),
				}).Create(&rows).Error; err != nil {
					return err
				}
			}

			// 聚合：total += (new - old)，并确保不为负
			for _, it := range items {
				net := subDecimal(it.amtStr, old[it.userID])
				if net == "0" {
					continue
				}
				var up models.UserPoints
				err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("chain_id = ? AND user_id = ?", ch.ChainID, it.userID).
					First(&up).Error
				switch err {
				case nil:
					up.Total = addDecimal(up.Total, net)
					if strings.HasPrefix(up.Total, "-") {
						logger.Log.Warnf("user points would go negative; clamp to 0 chain=%d user=%d", ch.ChainID, it.userID)
						up.Total = zeroAmt
					}
					if err := tx.Save(&up).Error; err != nil {
						return err
					}
				case gorm.ErrRecordNotFound:
					// 新建时也保护负数
					if strings.HasPrefix(net, "-") {
						net = zeroAmt
					}
					up = models.UserPoints{ChainID: ch.ChainID, UserID: it.userID, Total: net}
					if err := tx.Create(&up).Error; err != nil {
						return err
					}
				default:
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}

	return nil
}

// 将放大后的整数（带 scale）格式化为十进制字符串，如 i=1234500000000000000, scale=18 → "1.2345"
func formatFixed(i *big.Int, scale int) string {
	if scale == 0 {
		return i.String()
	}
	s := i.String()
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	if len(s) <= scale {
		s = strings.Repeat("0", scale-len(s)+1) + s
	}
	intPart := s[:len(s)-scale]
	fracPart := s[len(s)-scale:]
	if neg {
		return "-" + intPart + "." + fracPart
	}
	return intPart + "." + fracPart
}

// 简单定点加减（同小数位，直接用 big.Rat 解析十进制字符串）
func addDecimal(a, b string) string {
	ra, ok := new(big.Rat).SetString(a)
	if !ok {
		ra = new(big.Rat)
	}
	rb, ok := new(big.Rat).SetString(b)
	if !ok {
		rb = new(big.Rat)
	}
	rc := new(big.Rat).Add(ra, rb)
	return rc.FloatString(18) // 输出 18 位；与你的 POINTS_DECIMALS 一致时更严谨
}

func subDecimal(a, b string) string {
	ra, ok := new(big.Rat).SetString(a)
	if !ok {
		ra = new(big.Rat)
	}
	rb, ok := new(big.Rat).SetString(b)
	if !ok {
		rb = new(big.Rat)
	}
	rc := new(big.Rat).Sub(ra, rb)
	return rc.FloatString(18)
}
