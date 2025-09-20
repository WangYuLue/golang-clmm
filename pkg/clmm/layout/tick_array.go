package layout

import (
	"encoding/binary"
	"fmt"

	"golang-clmm/pkg/clmm/constant"
	"golang-clmm/pkg/clmm/utils"

	cosmath "cosmossdk.io/math"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"lukechampine.com/uint128"
)

type TickArray struct {
	_                    [8]byte          `bin:"skip"`         // padding
	PoolId               solana.PublicKey `bin:"fixed"`        // 32 bytes
	StartTickIndex       int32            `bin:"le"`           // 4 bytes
	Ticks                []TickState      `bin:"array,len=60"` // TICK_ARRAY_SIZE=60
	InitializedTickCount uint8            // 1 byte
	_                    [115]byte        `bin:"skip"` // padding
}

type TickState struct {
	Tick                    int32              `bin:"le"`   // 4 bytes
	LiquidityNet            cosmath.Int        `bin:"le"`   // 16 bytes (i128)
	LiquidityGross          uint128.Uint128    `bin:"le"`   // 16 bytes
	FeeGrowthOutsideX64A    uint128.Uint128    `bin:"le"`   // 16 bytes
	FeeGrowthOutsideX64B    uint128.Uint128    `bin:"le"`   // 16 bytes
	RewardGrowthsOutsideX64 [3]uint128.Uint128 `bin:"le"`   // 48 bytes
	_                       [52]byte           `bin:"skip"` // padding
}

// Decode decodes the tick array data
func (t *TickArray) Decode(data []byte) error {
	decoder := bin.NewBinDecoder(data)

	// Decode initial padding
	var padding [8]byte

	if err := decoder.Decode(&padding); err != nil {
		return fmt.Errorf("failed to decode initial padding: %w", err)
	}

	// Decode PoolId
	if err := decoder.Decode(&t.PoolId); err != nil {
		return fmt.Errorf("failed to decode poolId: %w", err)
	}

	// Decode StartTickIndex
	if err := decoder.Decode(&t.StartTickIndex); err != nil {
		return fmt.Errorf("failed to decode startTickIndex: %w", err)
	}

	// Calculate first tick position
	tickStartPos := 8 + 32 + 4 // padding + poolId + startTickIndex

	t.Ticks = make([]TickState, constant.TICK_ARRAY_SIZE)
	for i := 0; i < constant.TICK_ARRAY_SIZE; i++ {
		tick := int32(binary.LittleEndian.Uint32(data[tickStartPos:]))
		tickStartPos += 4

		liquidityNet, err := utils.ParseInt128LE(data[tickStartPos : tickStartPos+16])
		if err != nil {
			return fmt.Errorf("failed to decode liquidityNet: %w", err)
		}
		tickStartPos += 16

		liquidityGross := uint128.FromBytes(data[tickStartPos : tickStartPos+16])
		tickStartPos += 16

		feeGrowthOutsideX64A := uint128.FromBytes(data[tickStartPos : tickStartPos+16])
		tickStartPos += 16

		feeGrowthOutsideX64B := uint128.FromBytes(data[tickStartPos : tickStartPos+16])
		tickStartPos += 16

		var rewards [3]uint128.Uint128
		for j := 0; j < 3; j++ {
			rewards[j] = uint128.FromBytes(data[tickStartPos : tickStartPos+16])
			tickStartPos += 16
		}

		tickStartPos += 52

		t.Ticks[i] = TickState{
			Tick:                    tick,
			LiquidityNet:            liquidityNet,
			LiquidityGross:          liquidityGross,
			FeeGrowthOutsideX64A:    feeGrowthOutsideX64A,
			FeeGrowthOutsideX64B:    feeGrowthOutsideX64B,
			RewardGrowthsOutsideX64: rewards,
		}
	}

	// Decode InitializedTickCount
	t.InitializedTickCount = data[tickStartPos]

	return nil
}
