package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"golang-clmm/pkg/clmm"
	"golang-clmm/pkg/clmm/loader"

	cosmath "cosmossdk.io/math"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

func main() {
	rpcURL := "https://api.mainnet-beta.solana.com"
	// poolID := "2AXXcN6oN9bBT5owwmTH53C7QHUXvhLeu718Kqt8rvY2" // raydium: WSOL/RAY
	poolID := "3ucNos4NbumPLZNWztqGHNFFgkHeRMBQAVemeeomsUxv" // raydium: WSOL/USDC
	inputMint := "So11111111111111111111111111111111111111112"
	// inputAmount := "1000000000" // 1sol
	inputAmount := "7000000000"

	if rpcURL == "" || poolID == "" || inputMint == "" || inputAmount == "" {
		fmt.Println("Set RPC_URL, CLMM_POOL_ID, CLMM_INPUT_MINT, and CLMM_INPUT_AMOUNT to run this example")
		return
	}

	poolKey, err := solana.PublicKeyFromBase58(poolID)
	if err != nil {
		log.Fatalf("invalid pool id: %v", err)
	}

	mintKey, err := solana.PublicKeyFromBase58(inputMint)
	if err != nil {
		log.Fatalf("invalid input mint: %v", err)
	}

	amountInt, ok := new(big.Int).SetString(inputAmount, 10)
	if !ok {
		log.Fatalf("invalid input amount: %s", inputAmount)
	}

	client := rpc.New(rpcURL)
	fetcher := loader.NewRPCFetcher(client)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	poolCtx, err := clmm.BuildPoolContext(ctx, fetcher, clmm.BuildContextParams{
		PoolID: poolKey,
	})

	if err != nil {
		log.Fatalf("build context: %v", err)
	}

	// Debug: show how many tick arrays we preloaded around current tick
	// startIndices := core.GetInitializedTickArrayInRange(poolCtx.Pool, poolCtx.ExtensionBitmap, 7)
	// fmt.Printf("Preloaded tick arrays around current tick (%d): %d\n", poolCtx.Pool.TickCurrent, len(startIndices))
	// for i, idx := range startIndices {
	// 	fmt.Printf("  %d: startIndex=%d\n", i+1, idx)
	// }
	// fmt.Printf("Loaded tick arrays in context: %d\n", len(poolCtx.TickArrays))

	resp, err := clmm.QuoteExactIn(ctx, clmm.QuoteExactInRequest{
		Context:                    poolCtx,
		InputMint:                  mintKey,
		InputAmount:                cosmath.NewIntFromBigInt(amountInt),
		SqrtPriceLimitX64:          cosmath.NewInt(0),
		CatchLiquidityInsufficient: true,
	})
	if err != nil {
		log.Fatalf("quote failed: %v", err)
	}

	fmt.Printf("All trade: %v\n", resp.AllTrade)
	fmt.Printf("Expected amount out: %s\n", resp.ExpectedAmountOut.String())
	fmt.Printf("Remaining accounts (%d):\n", len(resp.RemainingAccounts))
	for i, pk := range resp.RemainingAccounts {
		fmt.Printf("  %d: %s\n", i+1, pk.String())
	}
}
