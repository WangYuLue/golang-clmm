package compute

import (
	"errors"
	"math/big"

	"golang-clmm/pkg/clmm/constant"

	cosmath "cosmossdk.io/math"
)

type swapStep struct {
	sqrtPriceNext *big.Int
	amountIn      *big.Int
	amountOut     *big.Int
	feeAmount     *big.Int
}

func swapStepCompute(
	sqrtPriceCurrent *big.Int,
	sqrtPriceTarget *big.Int,
	liquidity *big.Int,
	amountRemaining *big.Int,
	feeRate uint32,
	zeroForOne bool,
) (cosmath.Int, cosmath.Int, cosmath.Int, cosmath.Int) {
	step := &swapStep{
		sqrtPriceNext: new(big.Int),
		amountIn:      new(big.Int),
		amountOut:     new(big.Int),
		feeAmount:     new(big.Int),
	}

	zero := new(big.Int)
	baseInput := amountRemaining.Cmp(zero) >= 0

	feeRateInt := cosmath.NewInt(int64(feeRate))
	denominator := constant.FEE_RATE_DENOMINATOR

	if baseInput {
		amountRemainingLessFee := mulDivFloor(cosmath.NewIntFromBigInt(amountRemaining), denominator.Sub(feeRateInt), denominator)
		if zeroForOne {
			step.amountIn = getTokenAmountAFromLiquidity(sqrtPriceTarget, sqrtPriceCurrent, liquidity, true)
		} else {
			step.amountIn = getTokenAmountBFromLiquidity(sqrtPriceCurrent, sqrtPriceTarget, liquidity, true)
		}

		if amountRemainingLessFee.GTE(cosmath.NewIntFromBigInt(step.amountIn)) {
			step.sqrtPriceNext.Set(sqrtPriceTarget)
		} else {
			step.sqrtPriceNext = getNextSqrtPriceX64FromInput(sqrtPriceCurrent, liquidity, amountRemainingLessFee.BigInt(), zeroForOne)
		}
	} else {
		if zeroForOne {
			step.amountOut = getTokenAmountBFromLiquidity(sqrtPriceTarget, sqrtPriceCurrent, liquidity, false)
		} else {
			step.amountOut = getTokenAmountAFromLiquidity(sqrtPriceCurrent, sqrtPriceTarget, liquidity, false)
		}

		negativeOne := new(big.Int).SetInt64(-1)
		amountRemainingNeg := new(big.Int).Mul(amountRemaining, negativeOne)

		if amountRemainingNeg.Cmp(step.amountOut) >= 0 {
			step.sqrtPriceNext.Set(sqrtPriceTarget)
		} else {
			step.sqrtPriceNext = getNextSqrtPriceX64FromOutput(sqrtPriceCurrent, liquidity, amountRemainingNeg, zeroForOne)
		}
	}

	reachTargetPrice := step.sqrtPriceNext.Cmp(sqrtPriceTarget) == 0

	if zeroForOne {
		if !(reachTargetPrice && baseInput) {
			step.amountIn = getTokenAmountAFromLiquidity(step.sqrtPriceNext, sqrtPriceCurrent, liquidity, true)
		}
		if !(reachTargetPrice && !baseInput) {
			step.amountOut = getTokenAmountBFromLiquidity(step.sqrtPriceNext, sqrtPriceCurrent, liquidity, false)
		}
	} else {
		if !(reachTargetPrice && baseInput) {
			step.amountIn = getTokenAmountBFromLiquidity(sqrtPriceCurrent, step.sqrtPriceNext, liquidity, true)
		}
		if !(reachTargetPrice && !baseInput) {
			step.amountOut = getTokenAmountAFromLiquidity(sqrtPriceCurrent, step.sqrtPriceNext, liquidity, false)
		}
	}

	if !baseInput {
		negativeOne := new(big.Int).SetInt64(-1)
		amountRemainingNeg := new(big.Int).Mul(amountRemaining, negativeOne)
		if step.amountOut.Cmp(amountRemainingNeg) > 0 {
			step.amountOut.Set(amountRemainingNeg)
		}
	}

	if baseInput && step.sqrtPriceNext.Cmp(sqrtPriceTarget) != 0 {
		step.feeAmount = new(big.Int).Sub(amountRemaining, step.amountIn)
	} else {
		feeRateSub := denominator.Sub(feeRateInt)
		step.feeAmount = mulDivCeil(cosmath.NewIntFromBigInt(step.amountIn), feeRateInt, feeRateSub).BigInt()
	}

	return cosmath.NewIntFromBigInt(step.sqrtPriceNext),
		cosmath.NewIntFromBigInt(step.amountIn),
		cosmath.NewIntFromBigInt(step.amountOut),
		cosmath.NewIntFromBigInt(step.feeAmount)
}

func mulDivCeil(a, b, denominator cosmath.Int) cosmath.Int {
	if denominator.IsZero() {
		panic("division by zero")
	}
	numerator := a.Mul(b).Add(denominator.Sub(cosmath.OneInt()))
	return numerator.Quo(denominator)
}

func mulDivFloor(a, b, denominator cosmath.Int) cosmath.Int {
	if denominator.IsZero() {
		panic("division by zero")
	}
	numerator := a.Mul(b)
	return numerator.Quo(denominator)
}

func getTokenAmountAFromLiquidity(
	sqrtPriceA *big.Int,
	sqrtPriceB *big.Int,
	liquidity *big.Int,
	roundUp bool,
) *big.Int {
	priceA := new(big.Int).Set(sqrtPriceA)
	priceB := new(big.Int).Set(sqrtPriceB)

	if priceA.Cmp(priceB) > 0 {
		priceA, priceB = priceB, priceA
	}

	if priceA.Cmp(big.NewInt(0)) <= 0 {
		panic("sqrt price must be positive")
	}

	numerator1 := new(big.Int).Lsh(liquidity, constant.U64_RESOLUTION)
	numerator2 := new(big.Int).Sub(priceB, priceA)

	if roundUp {
		temp := mulDivCeil(cosmath.NewIntFromBigInt(numerator1), cosmath.NewIntFromBigInt(numerator2), cosmath.NewIntFromBigInt(priceB))
		return mulDivCeil(temp, cosmath.OneInt(), cosmath.NewIntFromBigInt(priceA)).BigInt()
	}

	temp := mulDivFloor(cosmath.NewIntFromBigInt(numerator1), cosmath.NewIntFromBigInt(numerator2), cosmath.NewIntFromBigInt(priceB))
	return temp.Quo(cosmath.NewIntFromBigInt(priceA)).BigInt()
}

func getTokenAmountBFromLiquidity(
	sqrtPriceA *big.Int,
	sqrtPriceB *big.Int,
	liquidity *big.Int,
	roundUp bool,
) *big.Int {
	priceA := new(big.Int).Set(sqrtPriceA)
	priceB := new(big.Int).Set(sqrtPriceB)

	if priceA.Cmp(priceB) > 0 {
		priceA, priceB = priceB, priceA
	}

	if priceA.Cmp(big.NewInt(0)) <= 0 {
		panic("sqrt price must be positive")
	}

	priceDiff := new(big.Int).Sub(priceB, priceA)
	denominator := new(big.Int).Lsh(big.NewInt(1), constant.U64_RESOLUTION)

	if roundUp {
		return mulDivCeil(cosmath.NewIntFromBigInt(liquidity), cosmath.NewIntFromBigInt(priceDiff), cosmath.NewIntFromBigInt(denominator)).BigInt()
	}

	return mulDivFloor(cosmath.NewIntFromBigInt(liquidity), cosmath.NewIntFromBigInt(priceDiff), cosmath.NewIntFromBigInt(denominator)).BigInt()
}

func getNextSqrtPriceX64FromInput(
	sqrtPriceCurrent *big.Int,
	liquidity *big.Int,
	amount *big.Int,
	zeroForOne bool,
) *big.Int {
	if sqrtPriceCurrent.Cmp(big.NewInt(0)) <= 0 || liquidity.Cmp(big.NewInt(0)) <= 0 {
		panic("invalid sqrt price or liquidity")
	}

	if amount.Cmp(big.NewInt(0)) == 0 {
		return sqrtPriceCurrent
	}

	if zeroForOne {
		return getNextSqrtPriceFromTokenAmountARoundingUp(sqrtPriceCurrent, liquidity, amount, true)
	}
	return getNextSqrtPriceFromTokenAmountBRoundingDown(sqrtPriceCurrent, liquidity, amount, true)
}

func getNextSqrtPriceX64FromOutput(
	sqrtPriceCurrent *big.Int,
	liquidity *big.Int,
	amount *big.Int,
	zeroForOne bool,
) *big.Int {
	if sqrtPriceCurrent.Cmp(big.NewInt(0)) <= 0 || liquidity.Cmp(big.NewInt(0)) <= 0 {
		panic("invalid sqrt price or liquidity")
	}

	if zeroForOne {
		return getNextSqrtPriceFromTokenAmountBRoundingDown(sqrtPriceCurrent, liquidity, amount, false)
	}
	return getNextSqrtPriceFromTokenAmountARoundingUp(sqrtPriceCurrent, liquidity, amount, false)
}

func getNextSqrtPriceFromTokenAmountARoundingUp(
	sqrtPrice *big.Int,
	liquidity *big.Int,
	amount *big.Int,
	add bool,
) *big.Int {
	if amount.Cmp(big.NewInt(0)) == 0 {
		return sqrtPrice
	}

	liquidityShift := new(big.Int).Lsh(liquidity, constant.U64_RESOLUTION)

	if add {
		numerator1 := liquidityShift
		denominator := new(big.Int).Add(liquidityShift, new(big.Int).Mul(amount, sqrtPrice))
		if denominator.Cmp(numerator1) >= 0 {
			return mulDivCeil(cosmath.NewIntFromBigInt(numerator1), cosmath.NewIntFromBigInt(sqrtPrice), cosmath.NewIntFromBigInt(denominator)).BigInt()
		}
		temp := new(big.Int).Div(numerator1, sqrtPrice)
		temp.Add(temp, amount)
		return mulDivRoundingUp(numerator1, big.NewInt(1), temp)
	}

	amountMul := new(big.Int).Mul(amount, sqrtPrice)
	if liquidityShift.Cmp(amountMul) <= 0 {
		panic("liquidity too small")
	}
	denominator := new(big.Int).Sub(liquidityShift, amountMul)
	return mulDivCeil(cosmath.NewIntFromBigInt(liquidityShift), cosmath.NewIntFromBigInt(sqrtPrice), cosmath.NewIntFromBigInt(denominator)).BigInt()
}

func getNextSqrtPriceFromTokenAmountBRoundingDown(
	sqrtPrice *big.Int,
	liquidity *big.Int,
	amount *big.Int,
	add bool,
) *big.Int {
	deltaY := new(big.Int).Lsh(amount, constant.U64_RESOLUTION)
	if add {
		return new(big.Int).Add(sqrtPrice, new(big.Int).Div(deltaY, liquidity))
	}

	amountDivLiquidity := mulDivRoundingUp(deltaY, big.NewInt(1), liquidity)
	if sqrtPrice.Cmp(amountDivLiquidity) <= 0 {
		panic("sqrt price too small")
	}
	return new(big.Int).Sub(sqrtPrice, amountDivLiquidity)
}

func mulDivRoundingUp(a, b, denominator *big.Int) *big.Int {
	numerator := new(big.Int).Mul(a, b)
	quotient := new(big.Int).Div(numerator, denominator)
	if new(big.Int).Mod(numerator, denominator).Cmp(big.NewInt(0)) != 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	return quotient
}

var (
	maxUint128    = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	maxUint128Int = cosmath.NewIntFromBigInt(maxUint128)
)

func mulRightShift(val, mulBy cosmath.Int) cosmath.Int {
	result := val.Mul(mulBy)
	pow64, ok := cosmath.NewIntFromString("18446744073709551616")
	if !ok {
		panic("failed to parse pow64 constant")
	}
	return result.Quo(pow64)
}

func getSqrtPriceX64FromTick(tick int64) (cosmath.Int, error) {
	if tick < constant.MIN_TICK || tick > constant.MAX_TICK {
		return cosmath.Int{}, errors.New("tick out of bounds")
	}

	tickAbs := tick
	if tick < 0 {
		tickAbs = -tick
	}

	var ratio cosmath.Int
	if (tickAbs & 0x1) != 0 {
		ratio, _ = cosmath.NewIntFromString("18445821805675395072")
	} else {
		ratio, _ = cosmath.NewIntFromString("18446744073709551616")
	}

	if (tickAbs & 0x2) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18444899583751176192")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x4) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18443055278223355904")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x8) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18439367220385607680")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x10) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18431993317065453568")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x20) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18417254355718170624")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x40) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18387811781193609216")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x80) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18329067761203558400")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x100) != 0 {
		mulBy, _ := cosmath.NewIntFromString("18212142134806163456")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x200) != 0 {
		mulBy, _ := cosmath.NewIntFromString("17980523815641700352")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x400) != 0 {
		mulBy, _ := cosmath.NewIntFromString("17526086738831433728")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x800) != 0 {
		mulBy, _ := cosmath.NewIntFromString("16651378430235570176")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x1000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("15030750278694412288")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x2000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("12247334978884435968")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x4000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("8131365268886854656")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x8000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("3584323654725218816")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x10000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("696457651848324352")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x20000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("26294789957507116")
		ratio = mulRightShift(ratio, mulBy)
	}
	if (tickAbs & 0x40000) != 0 {
		mulBy, _ := cosmath.NewIntFromString("37481735321082")
		ratio = mulRightShift(ratio, mulBy)
	}

	if tick > 0 {
		ratio = maxUint128Int.Quo(ratio)
	}

	return ratio, nil
}

var (
	maxSqrtPriceX64, _        = cosmath.NewIntFromString("79226673521066979257578248091")
	minSqrtPriceX64, _        = cosmath.NewIntFromString("4295048016")
	bitPrecision              = 16
	logB2X32, _               = cosmath.NewIntFromString("59543866431248")
	logBPErrMarginLowerX64, _ = cosmath.NewIntFromString("184467440737095516")
	logBPErrMarginUpperX64, _ = cosmath.NewIntFromString("15793534762490258745")
)

func signedLeftShift(n *big.Int, shiftBy int, bitWidth int) *big.Int {
	result := new(big.Int).Lsh(n, uint(shiftBy))
	mask := new(big.Int).Lsh(big.NewInt(1), uint(bitWidth))
	mask.Sub(mask, big.NewInt(1))
	return new(big.Int).And(result, mask)
}

func signedRightShift(n *big.Int, shiftBy int, bitWidth int) *big.Int {
	return new(big.Int).Rsh(n, uint(shiftBy))
}

func getTickFromSqrtPriceX64(sqrtPriceX64 cosmath.Int) (int64, error) {
	if sqrtPriceX64.GT(maxSqrtPriceX64) || sqrtPriceX64.LT(minSqrtPriceX64) {
		return 0, errors.New("sqrt price out of range")
	}

	msb := sqrtPriceX64.BigInt().BitLen() - 1
	adjustedMsb := big.NewInt(int64(msb - 64))
	log2pIntegerX32 := signedLeftShift(adjustedMsb, 32, 128)

	bit, _ := new(big.Int).SetString("8000000000000000", 16)
	precision := 0
	log2pFractionX64 := big.NewInt(0)

	var r *big.Int
	if msb >= 64 {
		r = new(big.Int).Rsh(sqrtPriceX64.BigInt(), uint(msb-63))
	} else {
		r = new(big.Int).Lsh(sqrtPriceX64.BigInt(), uint(63-msb))
	}

	zero := big.NewInt(0)
	for bit.Cmp(zero) > 0 && precision < bitPrecision {
		r = new(big.Int).Mul(r, r)
		rMoreThanTwo := new(big.Int).Rsh(r, 127)
		r = new(big.Int).Rsh(r, uint(63+rMoreThanTwo.Int64()))
		log2pFractionX64 = new(big.Int).Add(log2pFractionX64, new(big.Int).Mul(bit, rMoreThanTwo))
		bit = new(big.Int).Rsh(bit, 1)
		precision++
	}

	log2pFractionX32 := new(big.Int).Rsh(log2pFractionX64, 32)
	log2pX32 := new(big.Int).Add(log2pIntegerX32, log2pFractionX32)
	logbpX64 := new(big.Int).Mul(log2pX32, logB2X32.BigInt())

	tickLow := new(big.Int).Sub(logbpX64, logBPErrMarginLowerX64.BigInt())
	tickLow = signedRightShift(tickLow, 64, 128)

	tickHigh := new(big.Int).Add(logbpX64, logBPErrMarginUpperX64.BigInt())
	tickHigh = signedRightShift(tickHigh, 64, 128)

	if tickLow.Cmp(tickHigh) == 0 {
		return tickLow.Int64(), nil
	}

	derivedHigh, err := getSqrtPriceX64FromTick(tickHigh.Int64())
	if err != nil {
		return 0, err
	}

	if derivedHigh.LTE(sqrtPriceX64) {
		return tickHigh.Int64(), nil
	}
	return tickLow.Int64(), nil
}
