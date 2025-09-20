package types

import (
	"golang-clmm/pkg/clmm/layout"

	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
)

type PoolState struct {
	*layout.PoolState

	PoolID  solana.PublicKey
	FeeRate uint32
}

// PoolContext aggregates the immutable state required to perform swap and
// tick-array traversal computations.
type PoolContext struct {
	Pool            *PoolState
	TickArrays      map[int64]*layout.TickArray
	ExtensionBitmap *layout.TickArrayBitmapExtension
}

// SwapComputeParams describes a simulation request for either exact-in or
// exact-out swap estimation.
type SwapComputeParams struct {
	CurrentTick                int64
	ZeroForOne                 bool
	AmountSpecified            cosmath.Int
	Fee                        cosmath.Int
	StartingTickArrayIndex     int64
	SqrtPriceLimitX64          cosmath.Int
	CatchLiquidityInsufficient bool
}

// SwapComputeResult captures the outcome of swap simulation.
type SwapComputeResult struct {
	AmountCalculated cosmath.Int
	FeeAmount        cosmath.Int
	AmountRemaining  cosmath.Int
	Accounts         []solana.PublicKey
	SqrtPriceX64     cosmath.Int
	LastTick         int64
}
