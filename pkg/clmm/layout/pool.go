package layout

import (
	"encoding/binary"

	"github.com/gagliardetto/solana-go"
	"lukechampine.com/uint128"
)

type PoolState struct {
	Bump                uint8
	AmmConfig           solana.PublicKey
	Owner               solana.PublicKey
	TokenMint0          solana.PublicKey
	TokenMint1          solana.PublicKey
	TokenVault0         solana.PublicKey
	TokenVault1         solana.PublicKey
	ObservationKey      solana.PublicKey
	MintDecimals0       uint8
	MintDecimals1       uint8
	TickSpacing         uint16
	Liquidity           uint128.Uint128
	SqrtPriceX64        uint128.Uint128
	TickCurrent         int32
	Padding3            uint16
	Padding4            uint16
	FeeGrowthGlobal0X64 uint128.Uint128
	FeeGrowthGlobal1X64 uint128.Uint128
	ProtocolFeesToken0  uint64
	ProtocolFeesToken1  uint64
	SwapInAmountToken0  uint128.Uint128
	SwapOutAmountToken1 uint128.Uint128
	SwapInAmountToken1  uint128.Uint128
	SwapOutAmountToken0 uint128.Uint128
	Status              uint8
	Padding             [7]uint8
	// Reward states
	RewardInfos [3]RewardInfo
	// Tick array states
	TickArrayBitmap [16]uint64
	// Fee states
	TotalFeesToken0        uint64
	TotalFeesClaimedToken0 uint64
	TotalFeesToken1        uint64
	TotalFeesClaimedToken1 uint64
	FundFeesToken0         uint64
	FundFeesToken1         uint64
	// Other states
	OpenTime    uint64
	RecentEpoch uint64
	Padding1    [24]uint64
	Padding2    [32]uint64
}

type RewardInfo struct {
	RewardState           uint8
	OpenTime              uint64
	EndTime               uint64
	LastUpdateTime        uint64
	EmissionsPerSecondX64 uint128.Uint128
	RewardTotalEmissioned uint64
	RewardClaimed         uint64
	TokenMint             solana.PublicKey
	TokenVault            solana.PublicKey
	Authority             solana.PublicKey
	RewardGrowthGlobalX64 uint128.Uint128
}

// Decode parses a RewardInfo from the beginning of data and returns bytes consumed.
func (r *RewardInfo) Decode(data []byte) (int, error) {
	// // Total size: 1 + 8 + 8 + 8 + 16 + 8 + 8 + 32 + 32 + 32 + 16 = 169 bytes
	// const rewardInfoSize = 169

	offset := 0
	r.RewardState = data[offset]
	offset += 1

	r.OpenTime = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	r.EndTime = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	r.LastUpdateTime = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	r.EmissionsPerSecondX64 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	r.RewardTotalEmissioned = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	r.RewardClaimed = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	r.TokenMint = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	r.TokenVault = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	r.Authority = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	r.RewardGrowthGlobalX64 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	return offset, nil
}

func (p *PoolState) Decode(data []byte) error {
	// Skip 8 bytes discriminator if present
	offset := 8

	// Parse core states
	p.Bump = data[offset]
	offset += 1

	p.AmmConfig = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.Owner = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.TokenMint0 = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.TokenMint1 = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.TokenVault0 = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.TokenVault1 = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.ObservationKey = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	p.MintDecimals0 = data[offset]
	offset += 1

	p.MintDecimals1 = data[offset]
	offset += 1

	p.TickSpacing = binary.LittleEndian.Uint16(data[offset : offset+2])
	offset += 2

	// Parse liquidity states
	p.Liquidity = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.SqrtPriceX64 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.TickCurrent = int32(binary.LittleEndian.Uint32(data[offset : offset+4]))
	offset += 4

	p.Padding3 = binary.LittleEndian.Uint16(data[offset : offset+2])
	offset += 2

	p.Padding4 = binary.LittleEndian.Uint16(data[offset : offset+2])
	offset += 2

	p.FeeGrowthGlobal0X64 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.FeeGrowthGlobal1X64 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.ProtocolFeesToken0 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.ProtocolFeesToken1 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.SwapInAmountToken0 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.SwapOutAmountToken1 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.SwapInAmountToken1 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.SwapOutAmountToken0 = uint128.FromBytes(data[offset : offset+16])
	offset += 16

	p.Status = data[offset]
	offset += 1

	// Skip padding
	offset += 7

	// Parse reward states
	for i := 0; i < 3; i++ {
		n, err := p.RewardInfos[i].Decode(data[offset:])
		if err != nil {
			return err
		}
		offset += n
	}

	// Parse tick array bitmap
	for i := 0; i < 16; i++ {
		p.TickArrayBitmap[i] = binary.LittleEndian.Uint64(data[offset : offset+8])
		offset += 8
	}

	// Parse fee states
	p.TotalFeesToken0 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.TotalFeesClaimedToken0 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.TotalFeesToken1 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.TotalFeesClaimedToken1 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.FundFeesToken0 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.FundFeesToken1 = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	// Parse other states
	p.OpenTime = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	p.RecentEpoch = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8

	// Skip padding1
	offset += 24 * 8

	// Skip padding2
	offset += 32 * 8

	return nil
}
