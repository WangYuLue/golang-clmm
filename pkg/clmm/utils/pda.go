package utils

import (
	"golang-clmm/pkg/clmm/constant"

	"github.com/gagliardetto/solana-go"
)

const (
	ExBitmapAddressSeed = "pool_tick_array_bitmap_extension"
)

// GetExBitmapAddress derives the PDA for the tick-array bitmap extension account.
func GetExBitmapAddress(poolID solana.PublicKey) (solana.PublicKey, error) {
	seeds := [][]byte{
		[]byte(ExBitmapAddressSeed),
		poolID.Bytes(),
	}
	publicKey, _, err := solana.FindProgramAddress(seeds, constant.RAYDIUM_CLMM_PROGRAM_ID)
	if err != nil {
		return solana.PublicKey{}, err
	}
	return publicKey, nil
}

func GetTickArrayAddress(poolID solana.PublicKey, startIndex int64) (solana.PublicKey, error) {
	startIndexBytes := Int32ToBytes(startIndex)
	seeds := [][]byte{
		[]byte("tick_array"),
		poolID.Bytes(),
		startIndexBytes,
	}
	publicKey, _, err := solana.FindProgramAddress(seeds, constant.RAYDIUM_CLMM_PROGRAM_ID)
	if err != nil {
		return solana.PublicKey{}, err
	}
	return publicKey, nil
}
