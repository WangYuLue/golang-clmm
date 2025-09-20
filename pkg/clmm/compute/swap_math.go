package compute

import (
	"errors"
	"fmt"
	"math/big"

	"golang-clmm/pkg/clmm/constant"
	"golang-clmm/pkg/clmm/core"
	"golang-clmm/pkg/clmm/types"
	"golang-clmm/pkg/clmm/utils"

	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
)

var debugSwap = false

func SetDebugSwapDebug(on bool) {
	debugSwap = on
}

func SwapCompute(ctx *types.PoolContext, params types.SwapComputeParams) (types.SwapComputeResult, error) {
	if params.AmountSpecified.IsZero() {
		return types.SwapComputeResult{}, errors.New("input amount cannot be zero")
	}

	baseInput := params.AmountSpecified.IsPositive()
	var sqrtPriceLimitX64 cosmath.Int

	amountSpecifiedRemaining := params.AmountSpecified
	amountCalculated := cosmath.NewInt(0)
	feeAcc := cosmath.NewInt(0)
	sqrtPriceX64 := cosmath.NewIntFromBigInt(ctx.Pool.SqrtPriceX64.Big())
	liquidity := cosmath.NewIntFromBigInt(ctx.Pool.Liquidity.Big())
	var amountIn cosmath.Int
	var amountOut cosmath.Int
	var feeAmount cosmath.Int
	tick := int64(0)

	if baseInput {
		sqrtPriceLimitX64 = constant.MIN_SQRT_PRICE_X64.Add(cosmath.NewInt(1))
	} else {
		sqrtPriceLimitX64 = constant.MAX_SQRT_PRICE_X64.Sub(cosmath.NewInt(1))
	}

	// Check if SqrtPriceLimitX64 is valid (not zero value) before using it
	if params.SqrtPriceLimitX64.BigInt() != nil && !params.SqrtPriceLimitX64.IsZero() && params.SqrtPriceLimitX64.IsPositive() {
		sqrtPriceLimitX64 = params.SqrtPriceLimitX64
	}

	if params.CurrentTick > params.StartingTickArrayIndex {
		endOfArray := params.StartingTickArrayIndex + core.TickCount(int64(ctx.Pool.TickSpacing)) - 1
		if endOfArray < params.CurrentTick {
			tick = endOfArray
		} else {
			tick = params.CurrentTick
		}
	} else {
		tick = params.StartingTickArrayIndex
	}

	tickArrayCurrent, ok := ctx.TickArrays[params.StartingTickArrayIndex]
	if !ok {
		return types.SwapComputeResult{}, fmt.Errorf("tick array %d not preloaded", params.StartingTickArrayIndex)
	}

	accounts := make([]solana.PublicKey, 0)
	tickArrayStartIndex := params.StartingTickArrayIndex
	cachedTick := *tickArrayCurrent
	directionFlag := !params.ZeroForOne && int64(cachedTick.StartTickIndex) == tick

	if debugSwap {
		fmt.Printf("[SwapCompute] startTick=%d, startArray=%d, zeroForOne=%v\n", params.CurrentTick, tickArrayStartIndex, params.ZeroForOne)
	}

	loopGuard := 0

	for {
		if amountSpecifiedRemaining.IsZero() || sqrtPriceX64.Equal(sqrtPriceLimitX64) {
			break
		}

		sqrtPriceStartX64 := sqrtPriceX64
		nextInitTick := core.NextInitTick(&cachedTick, tick, int64(ctx.Pool.TickSpacing), params.ZeroForOne, directionFlag)

		if nextInitTick == nil || nextInitTick.LiquidityGross.Big().Cmp(big.NewInt(0)) <= 0 {
			isExist, nextIndex, err := NextInitializedTickArrayStartIndex(
				ctx.ExtensionBitmap,
				tick,
				int64(ctx.Pool.TickSpacing),
				ctx.Pool.TickArrayBitmap,
				params.ZeroForOne,
			)
			if err != nil {
				return types.SwapComputeResult{}, fmt.Errorf("failed to get next initialized tick array: %w", err)
			}
			if !isExist {
				if params.CatchLiquidityInsufficient {
					break
				}
				return types.SwapComputeResult{}, fmt.Errorf("insufficient liquidity")
			}

			tickArrayStartIndex = nextIndex
			tickArrayAddress, err := utils.GetTickArrayAddress(ctx.Pool.PoolID, tickArrayStartIndex)
			if err != nil {
				return types.SwapComputeResult{}, fmt.Errorf("failed to get tick array address: %w", err)
			}
			accounts = append(accounts, tickArrayAddress)

			if debugSwap {
				fmt.Printf("[SwapCompute] moved to array=%d (%s)\n", tickArrayStartIndex, tickArrayAddress)
			}

			cachedTickPtr, ok := ctx.TickArrays[nextIndex]
			if !ok {
				return types.SwapComputeResult{}, fmt.Errorf("tick array %d not preloaded", nextIndex)
			}
			cachedTick = *cachedTickPtr

			var errInit error
			nextInitTick, errInit = core.FirstInitializedTick(&cachedTick, params.ZeroForOne)
			if errInit != nil {
				return types.SwapComputeResult{}, fmt.Errorf("failed to get first initialized tick: %w", errInit)
			}
		}

		tickNext := int64(nextInitTick.Tick)
		initialized := nextInitTick.LiquidityGross.Big().Cmp(big.NewInt(0)) > 0

		if tickNext < constant.MIN_TICK {
			tickNext = constant.MIN_TICK
		} else if tickNext > constant.MAX_TICK {
			tickNext = constant.MAX_TICK
		}

		sqrtPriceNextX64, err := getSqrtPriceX64FromTick(int64(tickNext))
		if err != nil {
			return types.SwapComputeResult{}, fmt.Errorf("failed to get sqrt price: %w", err)
		}

		var targetPrice cosmath.Int
		if (params.ZeroForOne && sqrtPriceNextX64.LT(sqrtPriceLimitX64)) || (!params.ZeroForOne && sqrtPriceNextX64.GT(sqrtPriceLimitX64)) {
			targetPrice = sqrtPriceLimitX64
		} else {
			targetPrice = sqrtPriceNextX64
		}

		sqrtPriceX64, amountIn, amountOut, feeAmount = swapStepCompute(
			sqrtPriceX64.BigInt(),
			targetPrice.BigInt(),
			liquidity.BigInt(),
			amountSpecifiedRemaining.BigInt(),
			uint32(params.Fee.Int64()),
			params.ZeroForOne,
		)

		if debugSwap {
			fmt.Printf("[SwapCompute] tick=%d nextInit=%d targetPrice=%s sqrtStart=%s sqrtNext=%s amtIn=%s amtOut=%s fee=%s liq=%s remBefore=%s\n",
				tick,
				tickNext,
				targetPrice.String(),
				sqrtPriceStartX64.String(),
				sqrtPriceX64.String(),
				amountIn.String(),
				amountOut.String(),
				feeAmount.String(),
				liquidity.String(),
				amountSpecifiedRemaining.String(),
			)
		}

		if baseInput {
			amountSpecifiedRemaining = amountSpecifiedRemaining.Sub(amountIn.Add(feeAmount))
			amountCalculated = amountCalculated.Sub(amountOut)
		} else {
			amountSpecifiedRemaining = amountSpecifiedRemaining.Add(amountOut)
			amountCalculated = amountCalculated.Add(amountIn.Add(feeAmount))
		}

		feeAcc = feeAcc.Add(feeAmount)

		if sqrtPriceX64.Equal(sqrtPriceNextX64) {
			if initialized {
				liquidityNet := nextInitTick.LiquidityNet
				if params.ZeroForOne {
					liquidityNet = liquidityNet.Neg()
				}
				liquidity = liquidity.Add(liquidityNet)
			}
			directionFlag = tickNext != tick && !params.ZeroForOne && int64(cachedTick.StartTickIndex) == tickNext
			if params.ZeroForOne {
				tick = tickNext - 1
			} else {
				tick = tickNext
			}
		} else if sqrtPriceX64 != sqrtPriceStartX64 {
			derivedTick, err := getTickFromSqrtPriceX64(sqrtPriceX64)
			if err != nil {
				return types.SwapComputeResult{}, fmt.Errorf("failed to derive tick: %w", err)
			}
			directionFlag = derivedTick != tick && !params.ZeroForOne && int64(cachedTick.StartTickIndex) == derivedTick
			tick = derivedTick
		}

		loopGuard++
		if loopGuard > 200 {
			return types.SwapComputeResult{}, errors.New("swap computation exceeded maximum iterations")
		}
	}

	nextTickArrayStartIndex, isExist := core.NextInitializedTickArray(
		tick,
		int64(ctx.Pool.TickSpacing),
		params.ZeroForOne,
		ctx.Pool.TickArrayBitmap,
		ctx.ExtensionBitmap,
	)

	// fmt.Println("nextTickArrayStartIndex", nextTickArrayStartIndex)
	// fmt.Println("tickArrayStartIndex", tickArrayStartIndex)
	// fmt.Println("isExist", isExist)

	if isExist && tickArrayStartIndex != nextTickArrayStartIndex {
		nextTickArrayAddress, err := utils.GetTickArrayAddress(ctx.Pool.PoolID, nextTickArrayStartIndex)
		if err == nil {
			accounts = append(accounts, nextTickArrayAddress)
		}
	}

	return types.SwapComputeResult{
		AmountCalculated: amountCalculated,
		FeeAmount:        feeAcc,
		AmountRemaining:  amountSpecifiedRemaining,
		Accounts:         accounts,
		SqrtPriceX64:     sqrtPriceX64,
		LastTick:         tick,
	}, nil
}
