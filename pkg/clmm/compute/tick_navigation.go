package compute

import (
	"errors"
	"fmt"

	"golang-clmm/pkg/clmm/constant"
	"golang-clmm/pkg/clmm/core"
	"golang-clmm/pkg/clmm/layout"
	"golang-clmm/pkg/clmm/types"
	"golang-clmm/pkg/clmm/utils"

	"github.com/gagliardetto/solana-go"
)

func NextInitializedTickArrayStartIndex(
	ext *layout.TickArrayBitmapExtension,
	tickCurrent int64,
	tickSpacing int64,
	defaultBitmap [16]uint64,
	zeroForOne bool,
) (bool, int64, error) {
	lastStart := core.GetArrayStartIndex(tickCurrent, tickSpacing)

	for {
		startIsInit, startIndex := core.NextInitializedTickArrayStartIndex(
			core.MergeTickArrayBitmap(defaultBitmap[:]),
			lastStart,
			tickSpacing,
			zeroForOne,
		)
		if startIsInit {
			return true, startIndex, nil
		}
		lastStart = startIndex
		isInit, tickIndex, err := core.NextInitializedTickArrayFromOneBitmap(lastStart, tickSpacing, zeroForOne, ext)
		if err != nil {
			return false, 0, err
		}
		if isInit {
			return true, tickIndex, nil
		}
		lastStart = tickIndex

		if lastStart < constant.MIN_TICK || lastStart > constant.MAX_TICK {
			return false, 0, errors.New("tick index out of range")
		}
	}
}

func GetFirstInitializedTickArray(
	pool *types.PoolState,
	zeroForOne bool,
	exBitmapInfo *layout.TickArrayBitmapExtension,
) (int64, bool, error) {
	tickCurrent := int64(pool.TickCurrent)
	tickSpacing := int64(pool.TickSpacing)

	// Step 1: Check if current tick exceeds default bitmap boundary
	isOverflow := core.IsOverflowDefaultTickarrayBitmap(tickSpacing, []int64{tickCurrent})

	// Step 2: Check if the current tick array is initialized and get the correct startIndex
	var isInitialized bool
	var startIndex int64

	if isOverflow {
		// Use extension bitmap for ticks outside default range
		// This now returns both isInitialized and startIndex (matching TS logic)
		isInitialized, startIndex = core.CheckTickArrayIsInit(
			core.GetArrayStartIndex(tickCurrent, tickSpacing),
			tickSpacing,
			exBitmapInfo,
		)
	} else {
		// Use default bitmap for ticks within range
		// This now returns both isInitialized and startIndex (matching TS logic)
		isInitialized, startIndex = core.CheckTickArrayIsInitialized(
			pool.TickArrayBitmap,
			tickCurrent,
			tickSpacing,
		)
	}

	// Step 3: If current tick array is initialized, return its start index
	if isInitialized {
		return startIndex, true, nil
	}

	// Step 5: If not initialized, find the next initialized tick array
	isExist, nextStartIndex, err := NextInitializedTickArrayStartIndex(
		exBitmapInfo,
		tickCurrent,
		tickSpacing,
		pool.TickArrayBitmap,
		zeroForOne,
	)
	if err != nil {
		return 0, false, fmt.Errorf("failed to find next initialized tick array: %w", err)
	}

	if isExist {
		return nextStartIndex, true, nil
	}

	// No initialized tick array found
	return startIndex, false, nil
}

func GetFirstInitializedTickArrayWithAddress(
	pool *types.PoolState,
	poolID solana.PublicKey,
	zeroForOne bool,
	ext *layout.TickArrayBitmapExtension,
) (int64, solana.PublicKey, bool, error) {
	startIndex, isExist, err := GetFirstInitializedTickArray(pool, zeroForOne, ext)
	if err != nil {
		return 0, solana.PublicKey{}, false, err
	}

	if !isExist {
		return startIndex, solana.PublicKey{}, false, nil
	}

	// Generate PDA address for the tick array
	address, err := utils.GetTickArrayAddress(poolID, startIndex)
	if err != nil {
		return 0, solana.PublicKey{}, false, fmt.Errorf("failed to generate tick array PDA: %w", err)
	}

	return startIndex, address, true, nil
}
