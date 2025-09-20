package core

import (
	"fmt"
	"golang-clmm/pkg/clmm/constant"
	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/types"
	"math"
	"math/big"
)

// TickCount returns the number of individual ticks contained in a single tick-array
func TickCount(tickSpacing int64) int64 {
	return tickSpacing * constant.TICK_ARRAY_SIZE
}

// TickArrayBitIndex converts a concrete tick index into the logical bitmap index
func TickArrayBitIndex(tickIndex int64, tickSpacing int64) int64 {
	ticksInArray := TickCount(tickSpacing)
	startIndex := float64(tickIndex) / float64(ticksInArray)

	if tickIndex < 0 && tickIndex%ticksInArray != 0 {
		return int64(math.Ceil(startIndex) - 1)
	}
	return int64(math.Floor(startIndex))
}

// TickArrayStartIndexByTick returns the tick-array start index for the given tick.
func TickArrayStartIndexByTick(tickIndex int64, tickSpacing int64) int64 {
	return TickArrayBitIndex(tickIndex, tickSpacing) * TickCount(tickSpacing)
}

// Check if the given tick index is a valid start index
func CheckIsValidStartIndex(startIndex int64, tickSpacing int64) bool {
	return startIndex%TickCount(tickSpacing) == 0
}

// TickRange returns the inclusive-exclusive boundaries of the tick values backed
func TickRange(tickSpacing int64) (maxTickBoundary int64, minTickBoundary int64) {
	maxTickBoundary = MaxTickInTickarrayBitmap(tickSpacing)
	minTickBoundary = -maxTickBoundary

	if maxTickBoundary > constant.MAX_TICK {
		maxTickBoundary = TickArrayStartIndexByTick(constant.MAX_TICK, tickSpacing) + TickCount(tickSpacing)
	}
	if minTickBoundary < constant.MIN_TICK {
		minTickBoundary = TickArrayStartIndexByTick(constant.MIN_TICK, tickSpacing)
	}
	return maxTickBoundary, minTickBoundary
}

// Search for initialized TickArrays around the current position to find the starting indices of a specified number of initialized TickArrays
func GetInitializedTickArrayInRange(pool *types.PoolState, extension *layout.TickArrayBitmapExtension, count int64) []int64 {
	tickSpacing := int64(pool.TickSpacing)

	// 计算当前 tick 所在的 tickArray 起始索引
	tickArrayStartIndex := TickArrayStartIndexByTick(int64(pool.TickCurrent), tickSpacing)

	// 计算 tickArray 在 bitmap 中的偏移量
	tickArrayOffset := math.Floor(float64(tickArrayStartIndex) / (float64(tickSpacing) * float64(constant.TICK_ARRAY_SIZE)))

	result := make([]int64, 0, count*2)

	// 搜索当前位置之前的 tickArray (向下搜索)
	lowBits := SearchLowBitFromStart(
		pool.TickArrayBitmap,
		extension,
		int64(tickArrayOffset-1),
		count,
		tickSpacing,
	)
	result = append(result, lowBits...)

	highBits := SearchHighBitFromStart(
		pool.TickArrayBitmap,
		extension,
		int64(tickArrayOffset),
		count,
		tickSpacing,
	)
	result = append(result, highBits...)

	return result
}

// CheckTickArrayIsInitialized checks if the TickArray corresponding to the given tick index has been initialized
func CheckTickArrayIsInitialized(tickArrayBitmap [16]uint64, tick int64, tickSpacing int64) (bool, int64) {
	multiplier := tickSpacing * constant.TICK_ARRAY_SIZE
	compressed := tick/multiplier + 512
	bitPos := int(math.Abs(float64(compressed)))

	wordPos := bitPos / 64
	if wordPos >= len(tickArrayBitmap) {
		return false, 0
	}

	bitPosInWord := uint(bitPos % 64)
	isInitialized := (tickArrayBitmap[wordPos] & (1 << bitPosInWord)) != 0

	// Calculate startIndex using the same logic as TypeScript: (bitPos - 512) * multiplier
	// This ensures consistency with TS implementation
	startIndex := int64(bitPos-512) * multiplier

	return isInitialized, startIndex
}

// Calculate the start index of the TickArray corresponding to the given tick index
func GetArrayStartIndex(tickIndex int64, tickSpacing int64) int64 {
	ticksInArray := TickCount(tickSpacing)
	start := math.Floor(float64(tickIndex) / float64(ticksInArray))
	return int64(start * float64(ticksInArray))
}

// Search for initialized TickArrays around the current position to find the starting indices of a specified number of initialized TickArrays
func SearchLowBitFromStart(
	tickArrayBitmap [16]uint64,
	exTickArrayBitmap *layout.TickArrayBitmapExtension,
	currentTickArrayBitStartIndex int64,
	expectedCount int64,
	tickSpacing int64,
) []int64 {
	var tickArrayBitmaps []*big.Int

	for i := len(exTickArrayBitmap.NegativeTickArrayBitmap) - 1; i >= 0; i-- {
		tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(exTickArrayBitmap.NegativeTickArrayBitmap[i]))
	}
	tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(tickArrayBitmap[0:8]))
	tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(tickArrayBitmap[8:16]))
	for _, bitmap := range exTickArrayBitmap.PositiveTickArrayBitmap {
		tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(bitmap))
	}

	result := make([]int64, 0)
	for currentTickArrayBitStartIndex >= -7680 {
		arrayIndex := (currentTickArrayBitStartIndex + 7680) / 512
		searchIndex := (currentTickArrayBitStartIndex + 7680) % 512

		if tickArrayBitmaps[arrayIndex].Bit(int(searchIndex)) == 1 {
			result = append(result, currentTickArrayBitStartIndex)
		}

		currentTickArrayBitStartIndex--
		if len(result) == int(expectedCount) {
			break
		}
	}

	tickCount := TickCount(tickSpacing)
	finalResult := make([]int64, len(result))
	for i, val := range result {
		finalResult[i] = val * tickCount
	}

	return finalResult
}

// Search for initialized TickArrays around the current position to find the starting indices of a specified number of initialized TickArrays
func SearchHighBitFromStart(
	tickArrayBitmap [16]uint64,
	exTickArrayBitmap *layout.TickArrayBitmapExtension,
	currentTickArrayBitStartIndex int64,
	expectedCount int64,
	tickSpacing int64,
) []int64 {
	var tickArrayBitmaps []*big.Int

	for i := len(exTickArrayBitmap.NegativeTickArrayBitmap) - 1; i >= 0; i-- {
		tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(exTickArrayBitmap.NegativeTickArrayBitmap[i]))
	}

	firstPart := MergeTickArrayBitmap(tickArrayBitmap[0:8])
	secondPart := MergeTickArrayBitmap(tickArrayBitmap[8:16])
	tickArrayBitmaps = append(tickArrayBitmaps, firstPart, secondPart)

	for _, bitmap := range exTickArrayBitmap.PositiveTickArrayBitmap {
		tickArrayBitmaps = append(tickArrayBitmaps, MergeTickArrayBitmap(bitmap))
	}

	result := make([]int64, 0)
	for currentTickArrayBitStartIndex < 7680 {
		arrayIndex := (currentTickArrayBitStartIndex + 7680) / 512
		searchIndex := (currentTickArrayBitStartIndex + 7680) % 512

		if tickArrayBitmaps[arrayIndex].Bit(int(searchIndex)) == 1 {
			result = append(result, currentTickArrayBitStartIndex)
		}

		currentTickArrayBitStartIndex++
		if len(result) == int(expectedCount) {
			break
		}
	}

	tickCount := TickCount(tickSpacing)
	finalResult := make([]int64, len(result))
	for i, val := range result {
		finalResult[i] = val * tickCount
	}

	return finalResult
}

// Merge bitmaps of multiple TickArrays
func MergeTickArrayBitmap(bns []uint64) *big.Int {
	result := new(big.Int)

	for i, bn := range bns {
		bnBig := new(big.Int).SetUint64(bn)
		shifted := new(big.Int).Lsh(bnBig, uint(64*i))
		result.Add(result, shifted)
	}

	return result
}

// Find the next initialized TickArray
func NextInitializedTickArray(
	tick int64,
	tickSpacing int64,
	zeroForOne bool,
	bitmapDefault [16]uint64,
	ext *layout.TickArrayBitmapExtension,
) (int64, bool) {
	currentOffset := math.Floor(float64(tick) / float64(TickCount(tickSpacing)))
	var result []int64
	if zeroForOne {
		result = SearchLowBitFromStart(bitmapDefault, ext, int64(currentOffset-1), 1, tickSpacing)
	} else {
		result = SearchHighBitFromStart(bitmapDefault, ext, int64(currentOffset+1), 1, tickSpacing)
	}
	if len(result) > 0 {
		return result[0], true
	}
	return 0, false
}

func FirstInitializedTick(tickArray *layout.TickArray, zeroForOne bool) (*layout.TickState, error) {
	if tickArray == nil || len(tickArray.Ticks) == 0 {
		return nil, fmt.Errorf("invalid tick array")
	}

	if zeroForOne {
		for i := constant.TICK_ARRAY_SIZE - 1; i >= 0; i-- {
			if i >= len(tickArray.Ticks) {
				continue
			}
			if tickArray.Ticks[i].LiquidityGross.Big().Cmp(big.NewInt(0)) > 0 {
				return &tickArray.Ticks[i], nil
			}
		}
	} else {
		for i := 0; i < constant.TICK_ARRAY_SIZE && i < len(tickArray.Ticks); i++ {
			if tickArray.Ticks[i].LiquidityGross.Big().Cmp(big.NewInt(0)) > 0 {
				return &tickArray.Ticks[i], nil
			}
		}
	}

	return nil, fmt.Errorf("no initialized tick found")
}

func NextInitTick(
	tickArray *layout.TickArray,
	currentTickIndex int64,
	tickSpacing int64,
	zeroForOne bool,
	includeBoundary bool,
) *layout.TickState {
	if tickArray == nil {
		return nil
	}

	currentStart := GetArrayStartIndex(currentTickIndex, tickSpacing)
	if currentStart != int64(tickArray.StartTickIndex) {
		return nil
	}

	offset := (currentTickIndex - int64(tickArray.StartTickIndex)) / tickSpacing

	if zeroForOne {
		for offset >= 0 {
			if tickArray.Ticks[offset].LiquidityGross.Big().Cmp(big.NewInt(0)) > 0 {
				return &tickArray.Ticks[offset]
			}
			offset--
		}
		return nil
	}

	if !includeBoundary {
		offset++
	}

	for offset < constant.TICK_ARRAY_SIZE && offset < int64(len(tickArray.Ticks)) {
		if tickArray.Ticks[offset].LiquidityGross.Big().Cmp(big.NewInt(0)) > 0 {
			return &tickArray.Ticks[offset]
		}
		offset++
	}
	return nil
}
