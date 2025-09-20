package utils

import "math/big"

func IsZero(bitNum int, data *big.Int) bool {
	mask := new(big.Int).Lsh(big.NewInt(1), uint(bitNum))
	mask.Sub(mask, big.NewInt(1))
	result := new(big.Int).And(data, mask)
	return result.Sign() == 0
}

func LeadingZeros(bitNum int, data *big.Int) *int {
	var count int
	for j := bitNum - 1; j >= 0; j-- {
		if data.Bit(j) == 0 {
			count++
		} else {
			break
		}
	}
	return &count
}

func TrailingZeros(bitNum int, data *big.Int) *int {
	var count int
	for j := 0; j < bitNum; j++ {
		if data.Bit(j) == 0 {
			count++
		} else {
			break
		}
	}
	return &count
}

func LeastSignificantBit(bitNum int, data *big.Int) *int {
	if IsZero(bitNum, data) {
		return nil
	}
	return TrailingZeros(bitNum, data)
}

func MostSignificantBit(bitNum int, data *big.Int) *int {
	if IsZero(bitNum, data) {
		return nil
	}
	return LeadingZeros(bitNum, data)
}
