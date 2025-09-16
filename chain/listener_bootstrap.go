package chain

import (
	"context"

	"erc20-listener/env"
	"erc20-listener/logger"
)

func BootstrapChainListener(ctx context.Context) (*Listener, *EventStore, error) {
	rpcURL := env.GetEnv("RPC_WS_URL", "")
	if rpcURL == "" {
		logger.Log.Warn("RPC_WS_URL not set, skip starting listener")
		return nil, nil, nil
	}

	client, err := NewEthClient(ctx, rpcURL)
	if err != nil {
		return nil, nil, err
	}

	addrs := ParseAddresses(env.GetEnv("CONTRACT_ADDRESSES", ""))
	startBlock := uint64(env.GetEnvAsUint("START_BLOCK", 0))
	store := NewEventStore(500)

	lis := NewListener(ctx, client, FilterConfig{
		StartBlock:        startBlock,
		ContractAddresses: addrs,
	}, store)
	lis.Start()
	return lis, store, nil
}
