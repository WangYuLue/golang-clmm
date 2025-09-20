package utils

import (
	"encoding/binary"
	"fmt"
	"math/big"

	cosmath "cosmossdk.io/math"
)

func Int32ToBytes(num int64) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, uint32(num))
	return b
}

// ParseInt128LE parses a 16-byte little-endian slice into a signed 128-bit integer.
func ParseInt128LE(data []byte) (cosmath.Int, error) {
	if len(data) < 16 {
		return cosmath.Int{}, fmt.Errorf("int128 data too short: %d", len(data))
	}

	lo := binary.LittleEndian.Uint64(data[:8])
	hi := int64(binary.LittleEndian.Uint64(data[8:16]))

	value := new(big.Int).SetUint64(lo)
	hiBig := big.NewInt(hi)
	hiBig.Lsh(hiBig, 64)
	value.Add(value, hiBig)

	return cosmath.NewIntFromBigInt(value), nil
}

func AbsInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
