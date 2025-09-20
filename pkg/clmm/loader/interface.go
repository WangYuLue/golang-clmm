package loader

import (
	"context"

	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/types"

	"github.com/gagliardetto/solana-go"
)

// PoolStateLoader fetches Raydium CLMM pool state from an external source.
type PoolStateLoader interface {
	LoadPoolState(ctx context.Context, poolID solana.PublicKey) (*types.PoolState, error)
}

// TickArrayLoader fetches one or more tick-array accounts.
type TickArrayLoader interface {
	LoadTickArray(ctx context.Context, addresses []solana.PublicKey) (map[int64]*layout.TickArray, error)
}

// TickArrayBitmapExtensionLoader fetches the optional tick-array bitmap extension account.
type TickArrayBitmapExtensionLoader interface {
	LoadTickArrayBitmapExtension(ctx context.Context, poolID solana.PublicKey) (*layout.TickArrayBitmapExtension, error)
}

// Fetcher combines all loader capabilities needed by the CLMM SDK.
type Fetcher interface {
	PoolStateLoader
	TickArrayLoader
	TickArrayBitmapExtensionLoader
}
