package layout

import (
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

// AmmConfig mirrors the on-chain Raydium AMM configuration account layout.
type AmmConfig struct {
	Bump            uint8
	Index           uint16
	Owner           solana.PublicKey
	ProtocolFeeRate uint32
	TradeFeeRate    uint32
	TickSpacing     uint16
	FundFeeRate     uint32
	PaddingU32      uint32
	FundOwner       solana.PublicKey
	Padding         [3]uint64
}

func (a *AmmConfig) Decode(data []byte) error {
	if len(data) > 8 {
		data = data[8:]
	}
	dec := bin.NewBinDecoder(data)
	return dec.Decode(a)
}
