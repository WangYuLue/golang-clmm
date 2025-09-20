package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"time"

	"golang-clmm/pkg/clmm/layout"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	uint128 "lukechampine.com/uint128"
)

const RPC_ENDPOINT = "https://api.mainnet-beta.solana.com"

type decodeCase struct {
	name    string
	address string
	decode  func([]byte) (any, error)
}

func main() {
	client := rpc.New(RPC_ENDPOINT)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tests := []decodeCase{
		// {
		// 	name:    "test tick array",
		// 	address: "6TXKn9yxPfP8QusMQkrrXEDJ8cmF6H8LLpfSiD72UxKN",
		// 	decode:  decodeTickArray,
		// },
		{
			name:    "test amm config",
			address: "EdPxg8QaeFSrTYqdWJn6Kezwy9McWncTYueD9eMGCuzR",
			decode:  decodeAmmConfig,
		},
		// {
		// 	name:    "test pool state",
		// 	address: "CYbD9RaToYMtWKA7QZyoLahnHdWq553Vm62Lh6qWtuxq",
		// 	decode:  decodePoolState,
		// },
		// {
		// 	name:    "test tick array bitmap extension",
		// 	address: "DoPuiZfJu7sypqwR4eiU7C5TMcmmiFoU4HaF5SoD8mRy",
		// 	decode:  decodeTickArrayBitmapExtension,
		// },
	}

	fmt.Println("== test layout ==")
	for _, tc := range tests {
		if err := runDecodeTest(ctx, client, tc); err != nil {
			log.Fatalf("%s: %v", tc.name, err)
		}
	}
}

func runDecodeTest(ctx context.Context, client *rpc.Client, tc decodeCase) error {
	fmt.Printf("== %s ==\n", tc.name)

	data, err := fetchAccountData(ctx, client, tc.address)
	if err != nil {
		return err
	}

	result, err := tc.decode(data)
	if err != nil {
		return err
	}

	return printJSON(result)
}

func fetchAccountData(ctx context.Context, client *rpc.Client, addr string) ([]byte, error) {
	pubkey := solana.MustPublicKeyFromBase58(addr)
	acct, err := client.GetAccountInfo(ctx, pubkey)
	if err != nil {
		return nil, fmt.Errorf("get account %s: %w", addr, err)
	}
	if acct == nil || acct.Value == nil {
		return nil, fmt.Errorf("account %s not found", addr)
	}

	return acct.Value.Data.GetBinary(), nil
}

func printJSON(v any) error {
	encoded, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}
	fmt.Println(string(encoded))
	return nil
}

func decodeTickArray(data []byte) (any, error) {
	var tickArray layout.TickArray
	if err := tickArray.Decode(data); err != nil {
		return nil, fmt.Errorf("decode tick array: %w", err)
	}

	return tickArrayToJSON(tickArray), nil
}

func decodePoolState(data []byte) (any, error) {
	var state layout.PoolState
	if err := state.Decode(data); err != nil {
		return nil, fmt.Errorf("decode pool state: %w", err)
	}

	return poolStateToJSON(state), nil
}

func decodeTickArrayBitmapExtension(data []byte) (any, error) {
	var ext layout.TickArrayBitmapExtension
	if err := ext.Decode(data); err != nil {
		return nil, fmt.Errorf("decode tick array bitmap extension: %w", err)
	}

	return tickArrayBitmapExtensionToJSON(ext), nil
}

func decodeAmmConfig(data []byte) (any, error) {
	var cfg layout.AmmConfig
	if err := cfg.Decode(data); err != nil {
		return nil, fmt.Errorf("decode amm config: %w", err)
	}
	return ammConfigToJSON(cfg), nil
}

func tickArrayToJSON(arr layout.TickArray) map[string]any {
	jsonTicks := make([]map[string]any, len(arr.Ticks))
	for i, tick := range arr.Ticks {
		rewards := make([]string, len(tick.RewardGrowthsOutsideX64))
		for j, reward := range tick.RewardGrowthsOutsideX64 {
			rewards[j] = uint128ToString(reward)
		}

		jsonTicks[i] = map[string]any{
			"tick":                    tick.Tick,
			"liquidityNet":            tick.LiquidityNet.String(),
			"liquidityGross":          uint128ToString(tick.LiquidityGross),
			"feeGrowthOutsideX64A":    uint128ToString(tick.FeeGrowthOutsideX64A),
			"feeGrowthOutsideX64B":    uint128ToString(tick.FeeGrowthOutsideX64B),
			"rewardGrowthsOutsideX64": rewards,
		}
	}

	return map[string]any{
		"poolId":               arr.PoolId.String(),
		"startTickIndex":       arr.StartTickIndex,
		"initializedTickCount": arr.InitializedTickCount,
		"ticks":                jsonTicks,
	}
}

func poolStateToJSON(state layout.PoolState) map[string]any {
	rewards := make([]map[string]any, len(state.RewardInfos))
	for i := range state.RewardInfos {
		reward := state.RewardInfos[i]
		rewards[i] = map[string]any{
			"rewardState":           reward.RewardState,
			"openTime":              formatUint64(reward.OpenTime),
			"endTime":               formatUint64(reward.EndTime),
			"lastUpdateTime":        formatUint64(reward.LastUpdateTime),
			"emissionsPerSecondX64": uint128ToString(reward.EmissionsPerSecondX64),
			"rewardTotalEmissioned": formatUint64(reward.RewardTotalEmissioned),
			"rewardClaimed":         formatUint64(reward.RewardClaimed),
			"tokenMint":             reward.TokenMint.String(),
			"tokenVault":            reward.TokenVault.String(),
			"authority":             reward.Authority.String(),
			"rewardGrowthGlobalX64": uint128ToString(reward.RewardGrowthGlobalX64),
		}
	}

	return map[string]any{
		"bump":                   state.Bump,
		"ammConfig":              state.AmmConfig.String(),
		"owner":                  state.Owner.String(),
		"tokenMint0":             state.TokenMint0.String(),
		"tokenMint1":             state.TokenMint1.String(),
		"tokenVault0":            state.TokenVault0.String(),
		"tokenVault1":            state.TokenVault1.String(),
		"observationKey":         state.ObservationKey.String(),
		"mintDecimals0":          state.MintDecimals0,
		"mintDecimals1":          state.MintDecimals1,
		"tickSpacing":            state.TickSpacing,
		"liquidity":              uint128ToString(state.Liquidity),
		"sqrtPriceX64":           uint128ToString(state.SqrtPriceX64),
		"tickCurrent":            state.TickCurrent,
		"feeGrowthGlobal0X64":    uint128ToString(state.FeeGrowthGlobal0X64),
		"feeGrowthGlobal1X64":    uint128ToString(state.FeeGrowthGlobal1X64),
		"protocolFeesToken0":     formatUint64(state.ProtocolFeesToken0),
		"protocolFeesToken1":     formatUint64(state.ProtocolFeesToken1),
		"swapInAmountToken0":     uint128ToString(state.SwapInAmountToken0),
		"swapOutAmountToken1":    uint128ToString(state.SwapOutAmountToken1),
		"swapInAmountToken1":     uint128ToString(state.SwapInAmountToken1),
		"swapOutAmountToken0":    uint128ToString(state.SwapOutAmountToken0),
		"status":                 state.Status,
		"rewardInfos":            rewards,
		"tickArrayBitmap":        uint64SliceToStrings(state.TickArrayBitmap[:]),
		"totalFeesToken0":        formatUint64(state.TotalFeesToken0),
		"totalFeesClaimedToken0": formatUint64(state.TotalFeesClaimedToken0),
		"totalFeesToken1":        formatUint64(state.TotalFeesToken1),
		"totalFeesClaimedToken1": formatUint64(state.TotalFeesClaimedToken1),
		"fundFeesToken0":         formatUint64(state.FundFeesToken0),
		"fundFeesToken1":         formatUint64(state.FundFeesToken1),
		"openTime":               formatUint64(state.OpenTime),
		"recentEpoch":            formatUint64(state.RecentEpoch),
	}
}

func tickArrayBitmapExtensionToJSON(ext layout.TickArrayBitmapExtension) map[string]any {
	return map[string]any{
		"poolId":                  ext.PoolId.String(),
		"positiveTickArrayBitmap": bitmapMatrixToStrings(ext.PositiveTickArrayBitmap),
		"negativeTickArrayBitmap": bitmapMatrixToStrings(ext.NegativeTickArrayBitmap),
	}
}

func ammConfigToJSON(cfg layout.AmmConfig) map[string]any {
	padding := make([]string, len(cfg.Padding))
	for i, v := range cfg.Padding {
		padding[i] = strconv.FormatUint(v, 10)
	}

	return map[string]any{
		"bump":            cfg.Bump,
		"index":           cfg.Index,
		"owner":           cfg.Owner.String(),
		"protocolFeeRate": cfg.ProtocolFeeRate,
		"tradeFeeRate":    cfg.TradeFeeRate,
		"tickSpacing":     cfg.TickSpacing,
		"fundFeeRate":     cfg.FundFeeRate,
		"paddingU32":      cfg.PaddingU32,
		"fundOwner":       cfg.FundOwner.String(),
		"padding":         padding,
	}
}

func bitmapMatrixToStrings(matrix [][]uint64) [][]string {
	result := make([][]string, len(matrix))
	for i := range matrix {
		row := make([]string, len(matrix[i]))
		for j, value := range matrix[i] {
			row[j] = formatUint64(value)
		}
		result[i] = row
	}
	return result
}

func uint64SliceToStrings(values []uint64) []string {
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = formatUint64(value)
	}
	return result
}

func formatUint64(value uint64) string {
	return strconv.FormatUint(value, 10)
}

func uint128ToString(value uint128.Uint128) string {
	hi := new(big.Int).SetUint64(value.Hi)
	lo := new(big.Int).SetUint64(value.Lo)
	hi.Lsh(hi, 64).Add(hi, lo)
	return hi.String()
}
