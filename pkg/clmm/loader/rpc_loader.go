package loader

import (
	"context"
	"fmt"

	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/types"
	"golang-clmm/pkg/clmm/utils"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// RPCFetcher implements the Fetcher interface using a solana-go RPC client.
type RPCFetcher struct {
	Client *rpc.Client
}

func NewRPCFetcher(client *rpc.Client) *RPCFetcher {
	return &RPCFetcher{Client: client}
}

func (f *RPCFetcher) LoadPoolState(ctx context.Context, poolID solana.PublicKey) (*types.PoolState, error) {
	if f.Client == nil {
		return nil, fmt.Errorf("rpc client not configured")
	}

	account, err := f.Client.GetAccountInfo(ctx, poolID)

	if err != nil {
		return nil, fmt.Errorf("get pool account: %w", err)
	}
	if account == nil || account.Value == nil {
		return nil, fmt.Errorf("pool account %s not found", poolID)
	}

	poolState := &layout.PoolState{}

	if err := poolState.Decode(account.Value.Data.GetBinary()); err != nil {
		return nil, fmt.Errorf("decode pool account: %w", err)
	}

	ammInfo, err := f.Client.GetAccountInfo(ctx, poolState.AmmConfig)
	if err != nil {
		return nil, fmt.Errorf("get amm config: %w", err)
	}
	if ammInfo == nil || ammInfo.Value == nil {
		return nil, fmt.Errorf("amm config %s missing", poolState.AmmConfig)
	}

	ammConfig := &layout.AmmConfig{}

	if err := ammConfig.Decode(ammInfo.Value.Data.GetBinary()); err != nil {
		return nil, fmt.Errorf("decode amm config: %w", err)
	}

	feeRate := ammConfig.TradeFeeRate

	// Wrap into business-layer model
	biz := &types.PoolState{
		PoolState: poolState,
		PoolID:    poolID,
		FeeRate:   feeRate,
	}
	return biz, nil
}

func (f *RPCFetcher) LoadTickArray(ctx context.Context, addresses []solana.PublicKey) (map[int64]*layout.TickArray, error) {
	if f.Client == nil {
		return nil, fmt.Errorf("rpc client not configured")
	}
	if len(addresses) == 0 {
		return map[int64]*layout.TickArray{}, nil
	}

	result, err := f.Client.GetMultipleAccountsWithOpts(ctx, addresses, nil)
	if err != nil {
		return nil, fmt.Errorf("get tick arrays: %w", err)
	}

	data := make(map[int64]*layout.TickArray)
	for idx, keyed := range result.Value {
		if keyed == nil {
			continue
		}
		tickArray := &layout.TickArray{}
		if err := tickArray.Decode(keyed.Data.GetBinary()); err != nil {
			return nil, fmt.Errorf("decode tick array %s: %w", addresses[idx], err)
		}
		data[int64(tickArray.StartTickIndex)] = tickArray
	}

	return data, nil
}

func (f *RPCFetcher) LoadTickArrayBitmapExtension(ctx context.Context, poolID solana.PublicKey) (*layout.TickArrayBitmapExtension, error) {
	if f.Client == nil {
		return nil, fmt.Errorf("rpc client not configured")
	}

	address, err := utils.GetExBitmapAddress(poolID)
	if err != nil {
		return nil, err
	}

	account, err := f.Client.GetAccountInfo(ctx, address)

	if err != nil {
		return nil, fmt.Errorf("get extension account: %w", err)
	}

	if account == nil || account.Value == nil {
		return nil, fmt.Errorf("extension account %s missing", address)
	}

	extension := &layout.TickArrayBitmapExtension{}
	if err := extension.Decode(account.Value.Data.GetBinary()); err != nil {
		return nil, fmt.Errorf("decode extension account: %w", err)
	}

	return extension, nil
}
