package constant

import (
	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
)

var (
	RAYDIUM_CLMM_PROGRAM_ID = solana.MustPublicKeyFromBase58("CAMMCzo5YL8w4VFF8KVHrK22GGUsp5VTaW7grrKgrWqK")
	TOKEN_2022_PROGRAM_ID   = solana.MustPublicKeyFromBase58("TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb")
	MEMO_PROGRAM_ID         = solana.MustPublicKeyFromBase58("MemoSq4gqABAXKb96qnH8TysNcWxMyWCqXgDLGmfcHr")
)

const (
	// TickArraySize is the fixed number of ticks stored in a single tick-array account.
	TICK_ARRAY_SIZE = 60
	// TickArrayBitmapSize is the number of bits tracked by the on-chain default bitmap.
	TICK_ARRAY_BITMAP_SIZE = 512
	// ExtensionTickArrayBitmapSize is the number of 512-bit windows stored per side in the extension bitmap account.
	EXTENSION_TICK_ARRAY_BITMAP_SIZE = 14
	// MaxTick and MinTick follow the Raydium CLMM hard boundaries.
	MAX_TICK = 443636
	MIN_TICK = -443636
	// U64Resolution matches the Q64.64 math used by the on-chain program.
	U64_RESOLUTION = 64
)

var (
	MIN_SQRT_PRICE_X64, _   = cosmath.NewIntFromString("4295048016")
	MAX_SQRT_PRICE_X64, _   = cosmath.NewIntFromString("79226673521066979257578248091")
	FEE_RATE_DENOMINATOR, _ = cosmath.NewIntFromString("1000000")
)
