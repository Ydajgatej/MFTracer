package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"transfer-graph-evm/data"
	"transfer-graph-evm/graph"
	"transfer-graph-evm/model"
	"transfer-graph-evm/pricedb"
	"transfer-graph-evm/utils"
)

// buildDatabaseFromAPI 从API获取数据并构建数据库
func buildDatabaseFromAPI(startBlock, endBlock uint64, chainId int, tokenFilter map[string]struct{}) error {
	// 1. 初始化配置和日志
	model.InitGlobalTomlConfig()
	utils.SetupLoggers()

	// 2. 打开数据库
	dbPath := model.GetConfigDBPath()
	if dbPath == "" || dbPath == "path/to/database" {
		return fmt.Errorf("please configure database.path in config.toml")
	}

	log.Printf("Opening database at: %s", dbPath)
	g, err := graph.NewGraphDB(dbPath, false) // false = 可写模式
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer g.Close()

	// 3. 打开价格数据库（可选）
	var pdb *pricedb.PriceDB
	pdbPath := model.GetConfigPriceDBPath()
	if pdbPath != "" && pdbPath != "path/to/price_db" {
		log.Printf("Opening price database at: %s", pdbPath)
		pdb, err = pricedb.NewPriceDB(pdbPath, false)
		if err != nil {
			log.Printf("Warning: Failed to open price DB (continuing without it): %v", err)
			pdb = nil
		} else {
			defer pdb.Close()
		}
	}

	// 4. 计算需要处理的区块范围（按 BlockSpan 分组）
	blockSpan := model.BlockSpan // 100000
	ctx := context.Background()
	parallel := 12

	// 按 BlockSpan 分组处理
	for blockStart := startBlock; blockStart < endBlock; blockStart += blockSpan {
		blockEnd := blockStart + blockSpan
		if blockEnd > endBlock {
			blockEnd = endBlock
		}

		// 确保区块范围对齐到 BlockSpan
		alignedStart := (blockStart / blockSpan) * blockSpan
		alignedEnd := ((blockEnd-1)/blockSpan + 1) * blockSpan

		log.Printf("\nProcessing blocks %d-%d (aligned to %d-%d)...",
			blockStart, blockEnd-1, alignedStart, alignedEnd-1)

		// 5. 批量查询区块数据
		blocks := make([]uint64, 0)
		for b := alignedStart; b < alignedEnd && b < endBlock; b++ {
			blocks = append(blocks, b)
		}

		config := &data.TokenTransaction_BatchConfig{
			ChainId:    chainId,
			Blocks:     blocks,
			EverySleep: 100,              // 每处理100个区块休眠一次
			Sleep:      100 * time.Millisecond, // 休眠100ms
			TokenFilter: tokenFilter,     // 代币过滤器（nil表示不过滤）
		}

		log.Printf("Querying %d blocks from API...", len(blocks))
		transfers, err := data.Query_TokenTransaction_BlockBatch(config)
		if err != nil {
			log.Printf("Failed to query blocks %d-%d: %v", alignedStart, alignedEnd-1, err)
			continue
		}

		log.Printf("Retrieved %d transfers from API", len(transfers))

		// 6. 将 Transfer 转换为 QueryResult 格式
		// 注意：API返回的数据可能不包含原生代币交易（Tx），只有转账（Transfer）
		blockID := uint16(alignedStart / blockSpan)
		qres := &model.QueryResult{
			Transfers: transfers,
			Txs:       make([]*model.Tx, 0), // API可能不返回原生代币交易
		}

		// 7. 同步到数据库
		log.Printf("Syncing to database (blockID: %d)...", blockID)
		err = graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, parallel)
		if err != nil {
			log.Printf("Failed to sync blocks %d-%d: %v", alignedStart, alignedEnd-1, err)
			continue
		}

		log.Printf("✅ Successfully synced blocks %d-%d", alignedStart, alignedEnd-1)
	}

	return nil
}

func main() {
	// 检查命令行参数
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run build_db_from_api.go <start_block> <end_block> <chain_id> [token_address]")
		fmt.Println("")
		fmt.Println("Arguments:")
		fmt.Println("  start_block: 起始区块号（例如: 0）")
		fmt.Println("  end_block:   结束区块号（例如: 1000000）")
		fmt.Println("  chain_id:    链ID（1=以太坊主网, 56=BSC）")
		fmt.Println("  token_address: 可选，只处理指定代币（例如: 0xdAC17F958D2ee523a2206206994597C13D831ec7）")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  # 构建以太坊主网区块 0-1000000 的数据库")
		fmt.Println("  go run build_db_from_api.go 0 1000000 1")
		fmt.Println("")
		fmt.Println("  # 只处理 USDT 代币")
		fmt.Println("  go run build_db_from_api.go 0 1000000 1 0xdAC17F958D2ee523a2206206994597C13D831ec7")
		os.Exit(1)
	}

	startBlock, err := strconv.ParseUint(os.Args[1], 10, 64)
	if err != nil {
		log.Fatalf("Invalid start_block: %v", err)
	}

	endBlock, err := strconv.ParseUint(os.Args[2], 10, 64)
	if err != nil {
		log.Fatalf("Invalid end_block: %v", err)
	}

	chainId, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatalf("Invalid chain_id: %v", err)
	}

	// 可选：代币过滤器
	var tokenFilter map[string]struct{}
	if len(os.Args) >= 5 {
		tokenAddr := os.Args[4]
		token := model.HexToAddress(tokenAddr)
		tokenFilter = map[string]struct{}{
			utils.AddrToAddrString(token): {},
		}
		log.Printf("Token filter enabled: %s", tokenAddr)
	}

	// 运行构建
	err = buildDatabaseFromAPI(startBlock, endBlock, chainId, tokenFilter)
	if err != nil {
		log.Fatalf("Failed to build database: %v", err)
	}

	log.Println("\n" + strings.Repeat("=", 60))
	log.Println("Database build completed!")
	log.Println(strings.Repeat("=", 60))

	// 查询数据库统计信息
	dbPath := model.GetConfigDBPath()
	g, err := graph.NewGraphDB(dbPath, true) // readonly
	if err == nil {
		defer g.Close()
		metadata, err := g.GetMetadata()
		if err == nil {
			log.Printf("\nDatabase Statistics:")
			log.Printf("  Earliest Block: %d", metadata.EarliestBlock)
			log.Printf("  Latest Block:   %d", metadata.LatestBlock)
			if metadata.EdgeCount != nil {
				log.Printf("  Edge Count:    %s", metadata.EdgeCount.String())
			}
		}
	}
}
