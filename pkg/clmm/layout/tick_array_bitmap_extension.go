package layout

import (
	"encoding/binary"
	"fmt"

	"golang-clmm/pkg/clmm/constant"

	"github.com/gagliardetto/solana-go"
)

type TickArrayBitmapExtension struct {
	PoolId                  solana.PublicKey
	PositiveTickArrayBitmap [][]uint64
	NegativeTickArrayBitmap [][]uint64
}

func (t *TickArrayBitmapExtension) Decode(data []byte) error {
	// Skip 8 bytes discriminator if present
	offset := 8

	// PoolId (32 bytes)
	t.PoolId = solana.PublicKeyFromBytes(data[offset : offset+32])
	offset += 32

	// PositiveTickArrayBitmap: EXTENSION_TICK_ARRAY_BITMAP_SIZE groups, each 8 * uint64
	positive := make([][]uint64, constant.EXTENSION_TICK_ARRAY_BITMAP_SIZE)
	for i := 0; i < constant.EXTENSION_TICK_ARRAY_BITMAP_SIZE; i++ {
		if offset+64 > len(data) {
			return fmt.Errorf("unexpected end while reading positive bitmap %d", i)
		}
		row := make([]uint64, 8)
		for j := 0; j < 8; j++ {
			row[j] = binary.LittleEndian.Uint64(data[offset+(j*8) : offset+((j+1)*8)])
		}
		positive[i] = row
		offset += 64
	}
	t.PositiveTickArrayBitmap = positive

	// NegativeTickArrayBitmap: same shape
	negative := make([][]uint64, constant.EXTENSION_TICK_ARRAY_BITMAP_SIZE)
	for i := 0; i < constant.EXTENSION_TICK_ARRAY_BITMAP_SIZE; i++ {
		if offset+64 > len(data) {
			return fmt.Errorf("unexpected end while reading negative bitmap %d", i)
		}
		row := make([]uint64, 8)
		for j := 0; j < 8; j++ {
			row[j] = binary.LittleEndian.Uint64(data[offset+(j*8) : offset+((j+1)*8)])
		}
		negative[i] = row
		offset += 64
	}
	t.NegativeTickArrayBitmap = negative

	return nil
}
