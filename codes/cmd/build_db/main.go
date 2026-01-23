package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"transfer-graph-evm/data"
	"transfer-graph-evm/graph"
	"transfer-graph-evm/model"
	"transfer-graph-evm/pricedb"
	"transfer-graph-evm/utils"
)

// getBlockID 从文件名解析 blockID
// 文件名格式: {start_block}_{end_block}.json.zst
// blockID = start_block / BlockSpan (100000)
func getBlockID(fileName string) (uint16, error) {
	re := regexp.MustCompile(`(\d+)_(\d+)\.json\.zst`)
	matches := re.FindStringSubmatch(fileName)
	if matches == nil {
		return 0, fmt.Errorf("invalid file name format: %s", fileName)
	}

	startBlockStr := matches[1]
	startBlock, err := strconv.ParseUint(startBlockStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse start block: %w", err)
	}

	blockID := uint16(startBlock / model.BlockSpan)
	return blockID, nil
}

// loadQueryResult 加载 QueryResult 文件
func loadQueryResult(fileName, dataDir string) (*model.QueryResult, uint16, error) {
	blockID, err := getBlockID(fileName)
	if err != nil {
		return nil, 0, err
	}

	filePath := filepath.Join(dataDir, fileName)
	qres, err := data.LoadQueryResult(filePath)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to load query result: %w", err)
	}

	return qres, blockID, nil
}

func main() {
	// 1. 初始化配置和日志
	model.InitGlobalTomlConfig()
	utils.SetupLoggers()

	// 2. 检查命令行参数
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run build_db.go <data_directory>")
		fmt.Println("Example: go run build_db.go /path/to/data")
		os.Exit(1)
	}

	dataDir := os.Args[1]

	// 3. 打开数据库
	dbPath := model.GetConfigDBPath()
	if dbPath == "" || dbPath == "path/to/database" {
		log.Fatal("Please configure database.path in config.toml")
	}

	log.Printf("Opening database at: %s", dbPath)
	g, err := graph.NewGraphDB(dbPath, false) // false = 可写模式
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer g.Close()

	// 4. 打开价格数据库（可选）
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
	} else {
		log.Println("Price database not configured, continuing without it")
	}

	// 5. 读取数据目录中的所有文件
	log.Printf("Reading data files from: %s", dataDir)
	files, err := os.ReadDir(dataDir)
	if err != nil {
		log.Fatalf("Failed to read data directory: %v", err)
	}

	// 6. 过滤出 .json.zst 文件
	dataFiles := make([]string, 0)
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json.zst") {
			dataFiles = append(dataFiles, file.Name())
		}
	}

	if len(dataFiles) == 0 {
		log.Fatalf("No .json.zst files found in %s", dataDir)
	}

	log.Printf("Found %d data files to process", len(dataFiles))

	// 7. 处理每个数据文件
	ctx := context.Background()
	parallel := 12 // 并发数，可根据系统资源调整

	successCount := 0
	failCount := 0

	for i, fileName := range dataFiles {
		log.Printf("[%d/%d] Processing %s...", i+1, len(dataFiles), fileName)

		// 加载数据
		qres, blockID, err := loadQueryResult(fileName, dataDir)
		if err != nil {
			log.Printf("  ❌ Failed to load %s: %v", fileName, err)
			failCount++
			continue
		}

		log.Printf("  Loaded: %d transfers, %d txs, blockID: %d",
			len(qres.Transfers), len(qres.Txs), blockID)

		// 同步到数据库
		err = graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, parallel)
		if err != nil {
			log.Printf("  ❌ Failed to sync %s: %v", fileName, err)
			failCount++
			continue
		}

		log.Printf("  ✅ Successfully synced %s", fileName)
		successCount++
	}

	// 8. 输出统计信息
	log.Println("\n" + strings.Repeat("=", 60))
	log.Printf("Database build completed!")
	log.Printf("  Success: %d files", successCount)
	log.Printf("  Failed:  %d files", failCount)
	log.Println(strings.Repeat("=", 60))

	// 9. 查询数据库元数据
	metadata, err := g.GetMetadata()
	if err != nil {
		log.Printf("Warning: Failed to get metadata: %v", err)
	} else {
		log.Printf("\nDatabase Statistics:")
		log.Printf("  Earliest Block: %d", metadata.EarliestBlock)
		log.Printf("  Latest Block:   %d", metadata.LatestBlock)
		if metadata.EdgeCount != nil {
			log.Printf("  Edge Count:    %s", metadata.EdgeCount.String())
		}
		log.Printf("  Write Records: %d", len(metadata.WriteRecords))
	}
}
