package main

import (
	"context"
	"encoding/json"
	"fmt"
	"golang-clmm/pkg/clmm"
	"golang-clmm/pkg/clmm/loader"
	"log"
	"math/big"
	"time"

	cosmath "cosmossdk.io/math"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type SimpleQuoteRequest struct {
	RPCURL                     string
	PoolID                     string
	InputMint                  string
	InputAmount                string
	SqrtPriceLimitX64          string        // 可选，默认为 "0"
	CatchLiquidityInsufficient bool          // 可选，默认为 false
	Timeout                    time.Duration // 可选，默认为 30 秒
}

type SimpleQuoteResponse struct {
	AllTrade          bool
	ExpectedAmountOut string
	TickArrayAccounts []string
	ExecutionPrice    string
	FeeAmount         string
	PoolInfo          struct {
		PoolID       string
		Token0Mint   string
		Token1Mint   string
		CurrentTick  int64
		SqrtPriceX64 string
		Liquidity    string
	}
}

func SimpleQuoteExactIn(req SimpleQuoteRequest) (SimpleQuoteResponse, error) {
	if req.Timeout == 0 {
		req.Timeout = 30 * time.Second
	}
	if req.SqrtPriceLimitX64 == "" {
		req.SqrtPriceLimitX64 = "0"
	}

	// 验证必需参数
	if req.RPCURL == "" || req.PoolID == "" || req.InputMint == "" || req.InputAmount == "" {
		return SimpleQuoteResponse{}, fmt.Errorf("RPCURL, PoolID, InputMint, and InputAmount are required")
	}

	// 解析公钥
	poolKey, err := solana.PublicKeyFromBase58(req.PoolID)
	if err != nil {
		return SimpleQuoteResponse{}, fmt.Errorf("invalid pool id: %w", err)
	}

	mintKey, err := solana.PublicKeyFromBase58(req.InputMint)
	if err != nil {
		return SimpleQuoteResponse{}, fmt.Errorf("invalid input mint: %w", err)
	}

	// 解析数量
	amountInt, ok := new(big.Int).SetString(req.InputAmount, 10)
	if !ok {
		return SimpleQuoteResponse{}, fmt.Errorf("invalid input amount: %s", req.InputAmount)
	}

	// 解析价格限制
	sqrtPriceLimitX64 := cosmath.NewInt(0)
	if req.SqrtPriceLimitX64 != "0" {
		limitInt, ok := new(big.Int).SetString(req.SqrtPriceLimitX64, 10)
		if !ok {
			return SimpleQuoteResponse{}, fmt.Errorf("invalid sqrt price limit: %s", req.SqrtPriceLimitX64)
		}
		sqrtPriceLimitX64 = cosmath.NewIntFromBigInt(limitInt)
	}

	// 创建 RPC 客户端和 fetcher
	client := rpc.New(req.RPCURL)
	fetcher := loader.NewRPCFetcher(client)

	// 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), req.Timeout)
	defer cancel()

	// 构建池子上下文
	poolCtx, err := clmm.BuildPoolContext(ctx, fetcher, clmm.BuildContextParams{
		PoolID: poolKey,
	})
	if err != nil {
		return SimpleQuoteResponse{}, fmt.Errorf("build context: %w", err)
	}

	// 执行报价
	resp, err := clmm.QuoteExactIn(ctx, clmm.QuoteExactInRequest{
		Context:                    poolCtx,
		InputMint:                  mintKey,
		InputAmount:                cosmath.NewIntFromBigInt(amountInt),
		SqrtPriceLimitX64:          sqrtPriceLimitX64,
		CatchLiquidityInsufficient: req.CatchLiquidityInsufficient,
	})
	if err != nil {
		return SimpleQuoteResponse{}, fmt.Errorf("quote failed: %w", err)
	}

	// 转换响应格式
	tickArrayAccounts := make([]string, len(resp.RemainingAccounts))
	for i, pk := range resp.RemainingAccounts {
		tickArrayAccounts[i] = pk.String()
	}

	// 获取池子信息
	poolInfo := struct {
		PoolID       string
		Token0Mint   string
		Token1Mint   string
		CurrentTick  int64
		SqrtPriceX64 string
		Liquidity    string
	}{
		PoolID:       poolCtx.Pool.PoolID.String(),
		Token0Mint:   poolCtx.Pool.TokenMint0.String(),
		Token1Mint:   poolCtx.Pool.TokenMint1.String(),
		CurrentTick:  int64(poolCtx.Pool.TickCurrent),
		SqrtPriceX64: poolCtx.Pool.SqrtPriceX64.String(),
		Liquidity:    poolCtx.Pool.Liquidity.String(),
	}

	return SimpleQuoteResponse{
		AllTrade:          resp.AllTrade,
		ExpectedAmountOut: resp.ExpectedAmountOut.String(),
		TickArrayAccounts: tickArrayAccounts,
		ExecutionPrice:    resp.ExecutionPrice.String(),
		FeeAmount:         resp.FeeAmount.String(),
		PoolInfo:          poolInfo,
	}, nil
}

func main() {
	// 官网默认的 RPC 接口可能较慢，可以改成内部付费节点
	rpcURL := "https://api.mainnet-beta.solana.com"
	poolID := "2AXXcN6oN9bBT5owwmTH53C7QHUXvhLeu718Kqt8rvY2" // raydium: WSOL/RAY
	inputMint := "So11111111111111111111111111111111111111112"
	inputAmount := "1000000000" // 1 SOL

	resp, err := SimpleQuoteExactIn(SimpleQuoteRequest{
		RPCURL:      rpcURL,
		PoolID:      poolID,
		InputMint:   inputMint,
		InputAmount: inputAmount,
	})
	if err != nil {
		log.Fatalf("quote failed: %v", err)
	}

	fmt.Printf("=== 交换报价结果 ===\n")
	fmt.Printf("是否可以完全交易: %v\n", resp.AllTrade)
	fmt.Printf("需要访问的 TickArray 账户 (%d 个):\n", len(resp.TickArrayAccounts))
	for i, account := range resp.TickArrayAccounts {
		fmt.Printf("  %d: %s\n", i+1, account)
	}
	fmt.Printf("预期输出数量: %s\n", resp.ExpectedAmountOut)
	fmt.Printf("手续费: %s\n", resp.FeeAmount)
	fmt.Printf("执行价格（sqrtPriceX64）: %s\n", resp.ExecutionPrice)

	// 输出 JSON 格式
	fmt.Printf("\n=== JSON 输出 ===\n")
	jsonData, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		log.Printf("JSON 序列化失败: %v", err)
	} else {
		fmt.Println(string(jsonData))
	}
}
