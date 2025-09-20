package compute

import (
	"fmt"

	"golang-clmm/pkg/clmm/types"
	"golang-clmm/pkg/clmm/utils"

	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
)

// QuoteExactInParams represents parameters for exact input swap quote
type QuoteExactInParams struct {
	InputMint                  solana.PublicKey
	InputAmount                cosmath.Int
	SqrtPriceLimitX64          cosmath.Int
	CatchLiquidityInsufficient bool
}

// QuoteExactInResult represents the result of exact input swap quote
type QuoteExactInResult struct {
	AllTrade          bool
	ExpectedAmountOut cosmath.Int
	RemainingAccounts []solana.PublicKey
	ExecutionPrice    cosmath.Int
	FeeAmount         cosmath.Int
}

// QuoteExactOutParams represents parameters for exact output swap quote
type QuoteExactOutParams struct {
	OutputMint                 solana.PublicKey
	OutputAmount               cosmath.Int
	SqrtPriceLimitX64          cosmath.Int
	CatchLiquidityInsufficient bool
}

// QuoteExactOutResult represents the result of exact output swap quote
type QuoteExactOutResult struct {
	AllTrade          bool
	ExpectedAmountIn  cosmath.Int
	RemainingAccounts []solana.PublicKey
	ExecutionPrice    cosmath.Int
	FeeAmount         cosmath.Int
}

// QuoteSwapExactIn calculates the output amount for a given input amount
func QuoteSwapExactIn(ctx *types.PoolContext, params QuoteExactInParams) (QuoteExactInResult, error) {
	pool := ctx.Pool
	if pool == nil {
		return QuoteExactInResult{}, fmt.Errorf("pool context missing pool state")
	}

	zeroForOne := params.InputMint == pool.TokenMint0

	startIndex, ok, err := GetFirstInitializedTickArray(pool, zeroForOne, ctx.ExtensionBitmap)
	if err != nil {
		return QuoteExactInResult{}, err
	}
	if !ok {
		return QuoteExactInResult{}, fmt.Errorf("no initialized tick array found for pool %s", pool.PoolID)
	}

	tickArray := ctx.TickArrays[startIndex]
	if tickArray == nil {
		return QuoteExactInResult{}, fmt.Errorf("tick array %d not loaded", startIndex)
	}

	fee := cosmath.NewIntFromUint64(uint64(pool.FeeRate))

	firstAccount, err := utils.GetTickArrayAddress(pool.PoolID, startIndex)
	if err != nil {
		return QuoteExactInResult{}, err
	}

	result, err := SwapCompute(ctx, types.SwapComputeParams{
		CurrentTick:                int64(pool.TickCurrent),
		ZeroForOne:                 zeroForOne,
		AmountSpecified:            params.InputAmount,
		Fee:                        fee,
		StartingTickArrayIndex:     startIndex,
		SqrtPriceLimitX64:          params.SqrtPriceLimitX64,
		CatchLiquidityInsufficient: params.CatchLiquidityInsufficient,
	})
	if err != nil {
		return QuoteExactInResult{}, err
	}

	accounts := append([]solana.PublicKey{firstAccount}, result.Accounts...)

	expectedOut := result.AmountCalculated
	if expectedOut.IsNegative() {
		expectedOut = expectedOut.Neg()
	}

	return QuoteExactInResult{
		AllTrade:          result.AmountRemaining.IsZero(),
		ExpectedAmountOut: expectedOut,
		RemainingAccounts: accounts,
		ExecutionPrice:    result.SqrtPriceX64,
		FeeAmount:         result.FeeAmount,
	}, nil
}

// QuoteSwapExactOut calculates the input amount for a given output amount
func QuoteSwapExactOut(ctx *types.PoolContext, params QuoteExactOutParams) (QuoteExactOutResult, error) {
	pool := ctx.Pool
	if pool == nil {
		return QuoteExactOutResult{}, fmt.Errorf("pool context missing pool state")
	}

	zeroForOne := params.OutputMint == pool.TokenMint1

	startIndex, ok, err := GetFirstInitializedTickArray(pool, zeroForOne, ctx.ExtensionBitmap)
	if err != nil {
		return QuoteExactOutResult{}, err
	}
	if !ok {
		return QuoteExactOutResult{}, fmt.Errorf("no initialized tick array found for pool %s", pool.PoolID)
	}

	if ctx.TickArrays[startIndex] == nil {
		return QuoteExactOutResult{}, fmt.Errorf("tick array %d not loaded", startIndex)
	}

	fee := cosmath.NewIntFromUint64(uint64(pool.FeeRate))

	firstAccount, err := utils.GetTickArrayAddress(pool.PoolID, startIndex)
	if err != nil {
		return QuoteExactOutResult{}, err
	}

	amountSpecified := params.OutputAmount.Mul(cosmath.NewInt(-1))

	result, err := SwapCompute(ctx, types.SwapComputeParams{
		CurrentTick:                int64(pool.TickCurrent),
		ZeroForOne:                 zeroForOne,
		AmountSpecified:            amountSpecified,
		Fee:                        fee,
		StartingTickArrayIndex:     startIndex,
		SqrtPriceLimitX64:          params.SqrtPriceLimitX64,
		CatchLiquidityInsufficient: params.CatchLiquidityInsufficient,
	})
	if err != nil {
		return QuoteExactOutResult{}, err
	}

	accounts := append([]solana.PublicKey{firstAccount}, result.Accounts...)

	inputAmount := result.AmountCalculated
	if inputAmount.IsNegative() {
		inputAmount = inputAmount.Neg()
	}

	return QuoteExactOutResult{
		AllTrade:          result.AmountRemaining.IsZero(),
		ExpectedAmountIn:  inputAmount,
		RemainingAccounts: accounts,
		ExecutionPrice:    result.SqrtPriceX64,
		FeeAmount:         result.FeeAmount,
	}, nil
}
