package clmm

import (
	"context"
	"fmt"

	"golang-clmm/pkg/clmm/compute"
	"golang-clmm/pkg/clmm/core"
	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/loader"
	"golang-clmm/pkg/clmm/types"
	"golang-clmm/pkg/clmm/utils"

	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
)

type BuildContextParams struct {
	PoolID solana.PublicKey
}

type PoolContext struct {
	*types.PoolContext
}

func BuildPoolContext(ctx context.Context, fetcher loader.Fetcher, params BuildContextParams) (*PoolContext, error) {
	pool, err := fetcher.LoadPoolState(ctx, params.PoolID)
	if err != nil {
		return nil, err
	}

	extension, err := fetcher.LoadTickArrayBitmapExtension(ctx, pool.PoolID)
	if err != nil {
		return nil, err
	}

	// 获取当前 tick 的 tickArray 以及前后的 tickArrays
	startIndices := core.GetInitializedTickArrayInRange(pool, extension, 7)

	addresses := make([]solana.PublicKey, 0, len(startIndices))
	for _, start := range startIndices {
		address, err := utils.GetTickArrayAddress(pool.PoolID, start)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}

	tickArrays, err := fetcher.LoadTickArray(ctx, addresses)
	if err != nil {
		return nil, err
	}

	ctxMap := make(map[int64]*layout.TickArray)
	for _, start := range startIndices {
		if arr, ok := tickArrays[start]; ok {
			ctxMap[start] = arr
		}
	}

	return &PoolContext{
		PoolContext: &types.PoolContext{
			Pool:            pool,
			TickArrays:      ctxMap,
			ExtensionBitmap: extension,
		},
	}, nil
}

type QuoteExactInRequest struct {
	Context                    *PoolContext
	InputMint                  solana.PublicKey
	InputAmount                cosmath.Int
	SqrtPriceLimitX64          cosmath.Int
	CatchLiquidityInsufficient bool
}

type QuoteExactInResponse struct {
	AllTrade          bool
	ExpectedAmountOut cosmath.Int
	RemainingAccounts []solana.PublicKey
	ExecutionPrice    cosmath.Int
	FeeAmount         cosmath.Int
}

func QuoteExactIn(ctx context.Context, req QuoteExactInRequest) (QuoteExactInResponse, error) {
	if req.Context == nil || req.Context.PoolContext == nil {
		return QuoteExactInResponse{}, fmt.Errorf("pool context not initialised")
	}

	res, err := compute.QuoteSwapExactIn(req.Context.PoolContext, compute.QuoteExactInParams{
		InputMint:                  req.InputMint,
		InputAmount:                req.InputAmount,
		SqrtPriceLimitX64:          req.SqrtPriceLimitX64,
		CatchLiquidityInsufficient: req.CatchLiquidityInsufficient,
	})
	if err != nil {
		return QuoteExactInResponse{}, err
	}

	return QuoteExactInResponse(res), nil
}

type QuoteExactOutRequest struct {
	Context                    *PoolContext
	OutputMint                 solana.PublicKey
	OutputAmount               cosmath.Int
	SqrtPriceLimitX64          cosmath.Int
	CatchLiquidityInsufficient bool
}

type QuoteExactOutResponse struct {
	AllTrade          bool
	ExpectedAmountIn  cosmath.Int
	RemainingAccounts []solana.PublicKey
	ExecutionPrice    cosmath.Int
	FeeAmount         cosmath.Int
}

func QuoteExactOut(ctx context.Context, req QuoteExactOutRequest) (QuoteExactOutResponse, error) {
	if req.Context == nil || req.Context.PoolContext == nil {
		return QuoteExactOutResponse{}, fmt.Errorf("pool context not initialised")
	}

	res, err := compute.QuoteSwapExactOut(req.Context.PoolContext, compute.QuoteExactOutParams{
		OutputMint:                 req.OutputMint,
		OutputAmount:               req.OutputAmount,
		SqrtPriceLimitX64:          req.SqrtPriceLimitX64,
		CatchLiquidityInsufficient: req.CatchLiquidityInsufficient,
	})
	if err != nil {
		return QuoteExactOutResponse{}, err
	}

	return QuoteExactOutResponse(res), nil
}
