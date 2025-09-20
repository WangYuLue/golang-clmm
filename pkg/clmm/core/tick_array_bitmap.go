package core

import (
	"errors"
	"fmt"
	"golang-clmm/pkg/clmm/constant"
	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/utils"
	"math"
	"math/big"
)

// Calculate the maximum tick range that a single bitmap can represent
func MaxTickInTickarrayBitmap(tickSpacing int64) int64 {
	return constant.TICK_ARRAY_BITMAP_SIZE * TickCount(tickSpacing)
}

// Used to check if a set of tickarray start indices exceed the boundary range of the default bitmap
func IsOverflowDefaultTickarrayBitmap(tickSpacing int64, indices []int64) bool {
	maxBoundary, minBoundary := TickRange(tickSpacing)
	for _, tickIndex := range indices {
		startIndex := TickArrayStartIndexByTick(tickIndex, tickSpacing)
		if startIndex >= maxBoundary || startIndex < minBoundary {
			return true
		}
	}
	return false
}

// Calculate the start index of the next initialized TickArray
func NextInitializedTickArrayStartIndex(
	bitmap *big.Int,
	lastTickArrayStartIndex int64,
	tickSpacing int64,
	zeroForOne bool,
) (bool, int64) {
	if !CheckIsValidStartIndex(lastTickArrayStartIndex, tickSpacing) {
		panic("invalid start index")
	}

	tickBoundary := MaxTickInTickarrayBitmap(tickSpacing)
	var nextTickArrayStartIndex int64
	if zeroForOne {
		nextTickArrayStartIndex = lastTickArrayStartIndex - TickCount(tickSpacing)
	} else {
		nextTickArrayStartIndex = lastTickArrayStartIndex + TickCount(tickSpacing)
	}

	if nextTickArrayStartIndex < -tickBoundary || nextTickArrayStartIndex >= tickBoundary {
		return false, lastTickArrayStartIndex
	}

	multiplier := int64(tickSpacing) * constant.TICK_ARRAY_SIZE
	compressed := float64(nextTickArrayStartIndex)/float64(multiplier) + 512
	if nextTickArrayStartIndex < 0 && nextTickArrayStartIndex%multiplier != 0 {
		compressed--
	}

	bitPos := int(math.Abs(compressed))

	if zeroForOne {
		offsetBitMap := new(big.Int).Set(bitmap)
		offsetBitMap.Lsh(offsetBitMap, uint(1024-bitPos-1))
		nextBit := utils.MostSignificantBit(1024, offsetBitMap)
		if nextBit != nil {
			nextArrayStartIndex := int64(bitPos-*nextBit-512) * multiplier
			return true, nextArrayStartIndex
		}
		return false, -tickBoundary
	}

	offsetBitMap := new(big.Int).Set(bitmap)
	offsetBitMap.Rsh(offsetBitMap, uint(bitPos))
	nextBit := utils.LeastSignificantBit(1024, offsetBitMap)
	if nextBit != nil {
		nextArrayStartIndex := int64(bitPos+*nextBit-512) * multiplier
		return true, nextArrayStartIndex
	}
	return false, tickBoundary - TickCount(tickSpacing)
}

func GetBitmapTickBoundary(startIndex int64, tickSpacing int64) (int64, int64) {
	ticksInOneBitmap := MaxTickInTickarrayBitmap(tickSpacing)
	m := utils.AbsInt64(startIndex) / ticksInOneBitmap

	if startIndex < 0 && utils.AbsInt64(startIndex)%ticksInOneBitmap != 0 {
		m += 1
	}

	minValue := ticksInOneBitmap * m
	if startIndex < 0 {
		return -minValue, -minValue + ticksInOneBitmap
	}
	return minValue, minValue + ticksInOneBitmap
}

func NextInitializedTickArrayFromOneBitmap(
	lastTickArrayStartIndex int64,
	tickSpacing int64,
	zeroForOne bool,
	tickArrayBitmapExtension *layout.TickArrayBitmapExtension,
) (bool, int64, error) {
	if tickArrayBitmapExtension == nil {
		return false, 0, fmt.Errorf("extension bitmap not available")
	}

	nextStart := int64(0)
	step := TickCount(tickSpacing)
	if zeroForOne {
		nextStart = lastTickArrayStartIndex - step
	} else {
		nextStart = lastTickArrayStartIndex + step
	}

	_, bucket, err := GetBitmap(nextStart, tickSpacing, tickArrayBitmapExtension)
	if err != nil {
		return false, 0, err
	}

	minBoundary, maxBoundary := GetBitmapTickBoundary(nextStart, tickSpacing)
	offsetInBitmap := TickArrayOffsetInBitmap(nextStart, tickSpacing)

	merged := MergeTickArrayBitmap(bucket)

	if zeroForOne {
		shifted := new(big.Int).Lsh(new(big.Int).Set(merged), uint(constant.TICK_ARRAY_BITMAP_SIZE-1-offsetInBitmap))
		if utils.IsZero(512, shifted) || utils.LeadingZeros(512, shifted) == nil {
			return false, minBoundary, nil
		}
		nextBit := *utils.LeadingZeros(512, shifted)
		nextArrayStartIndex := nextStart - int64(nextBit)*TickCount(tickSpacing)
		return true, nextArrayStartIndex, nil
	}

	shifted := new(big.Int).Rsh(new(big.Int).Set(merged), uint(offsetInBitmap))
	if !utils.IsZero(512, shifted) && utils.TrailingZeros(512, shifted) != nil {
		nextBit := *utils.TrailingZeros(512, shifted)
		nextArrayStartIndex := nextStart + int64(nextBit)*TickCount(tickSpacing)
		return true, nextArrayStartIndex, nil
	}
	if utils.IsZero(512, shifted) || utils.TrailingZeros(512, shifted) == nil {
		return false, maxBoundary - TickCount(tickSpacing), nil
	}

	return false, 0, errors.New("next initialized tick array out of range")
}

// Calculate the boundary values of the extended bitmap
func ExtensionTickBoundary(tickSpacing int64) (int64, int64, error) {
	positiveTickBoundary := MaxTickInTickarrayBitmap(tickSpacing)
	negativeTickBoundary := -positiveTickBoundary

	if constant.MAX_TICK <= positiveTickBoundary {
		return 0, 0, fmt.Errorf("extension boundary check error: %d <= %d", constant.MAX_TICK, positiveTickBoundary)
	}
	if negativeTickBoundary <= constant.MIN_TICK {
		return 0, 0, fmt.Errorf("extension boundary check error: %d <= %d", negativeTickBoundary, constant.MIN_TICK)
	}

	return positiveTickBoundary, negativeTickBoundary, nil
}

// Calculate the offset of the tick array in the extended bitmap
func GetBitmapOffset(tickIndex int64, tickSpacing int64) (int64, error) {
	if !CheckIsValidStartIndex(tickIndex, tickSpacing) {
		return 0, fmt.Errorf("no enough initialized tickArray")
	}

	positiveBoundary, negativeBoundary, err := ExtensionTickBoundary(tickSpacing)
	if err != nil {
		return 0, err
	}

	if tickIndex >= negativeBoundary && tickIndex < positiveBoundary {
		return 0, fmt.Errorf("tick %d remains inside default bitmap boundary", tickIndex)
	}

	ticksInOneBitmap := MaxTickInTickarrayBitmap(tickSpacing)
	offset := utils.AbsInt64(tickIndex)/ticksInOneBitmap - 1

	if tickIndex < 0 && utils.AbsInt64(tickIndex)%ticksInOneBitmap == 0 {
		offset--
	}

	return offset, nil
}

// GetBitmap returns the bitmap for a given tick index
func GetBitmap(tickIndex int64, tickSpacing int64, tickArrayBitmapExtension *layout.TickArrayBitmapExtension) (int64, []uint64, error) {
	offset, err := GetBitmapOffset(tickIndex, tickSpacing)
	if err != nil {
		return -1, nil, err
	}

	if tickArrayBitmapExtension == nil {
		return 0, nil, fmt.Errorf("extension bitmap not loaded")
	}

	if tickIndex < 0 {
		return offset, tickArrayBitmapExtension.NegativeTickArrayBitmap[offset], nil
	}
	return offset, tickArrayBitmapExtension.PositiveTickArrayBitmap[offset], nil
}

// CheckTickArrayIsInit checks if the tick array is initialized
func CheckTickArrayIsInit(tickArrayStartIndex int64, tickSpacing int64, exBitmapInfo *layout.TickArrayBitmapExtension) (bool, int64) {
	if exBitmapInfo == nil {
		return false, 0
	}

	_, tickArrayBitmap, err := GetBitmap(tickArrayStartIndex, tickSpacing, exBitmapInfo)
	if err != nil {
		return false, 0
	}
	tickArrayOffsetInBitmap := TickArrayOffsetInBitmap(tickArrayStartIndex, tickSpacing)

	merged := MergeTickArrayBitmap(tickArrayBitmap)
	isInitialized := merged.Bit(int(tickArrayOffsetInBitmap)) == 1

	return isInitialized, tickArrayStartIndex
}

func TickArrayOffsetInBitmap(startIndex int64, tickSpacing int64) int64 {
	maxTick := MaxTickInTickarrayBitmap(tickSpacing)
	m := utils.AbsInt64(startIndex) % maxTick
	offset := m / TickCount(tickSpacing)

	if startIndex < 0 && m != 0 {
		offset = constant.TICK_ARRAY_BITMAP_SIZE - offset
	}

	return offset
}
