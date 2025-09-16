package chain

import "math/big"

// TransferEvent 代表一个解析后的 ERC20 Transfer 事件
type TransferEvent struct {
	BlockNumber uint64
	TxHash      string
	LogIndex    uint
	Contract    string
	From        string
	To          string
	Value       *big.Int
}

// FilterConfig 供监听器使用的过滤配置
type FilterConfig struct {
	StartBlock        uint64
	ContractAddresses []string
}
