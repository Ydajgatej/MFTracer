# 数据库构建指南

本文档详细说明如何从零开始构建 MFTracer 的图数据库。

## 目录

1. [概述](#概述)
2. [数据准备](#数据准备)
3. [数据库构建流程](#数据库构建流程)
4. [代码示例](#代码示例)
5. [常见问题](#常见问题)

## 概述

MFTracer 使用 Pebble 数据库存储区块链转账图数据。数据库包含两类主要数据：

- **子图数据（Subgraph）**: 按区块和代币组织的转账图结构
- **交易/转账数据（Transfer/Tx）**: 详细的交易和转账记录

数据库构建的核心流程：
1. 准备原始数据（QueryResult 格式）
2. 将数据转换为子图和交易映射
3. 写入数据库（使用 GWrite 和 SWrite）

## 数据准备

### 数据格式要求

数据库构建需要 **QueryResult** 格式的数据文件，文件要求：

- **文件格式**: JSON 文件，使用 zstd 压缩
- **文件命名**: `{start_block}_{end_block}.json.zst`
  - 例如: `0_99999.json.zst`, `100000_199999.json.zst`
- **区块范围**: 必须是 `BlockSpan`（100000）的倍数
  - 起始区块: `start_block % 100000 == 0`
  - 结束区块: `end_block % 100000 == 0`
  - 范围大小: `end_block - start_block == 100000`

### QueryResult 数据结构

```go
type QueryResult struct {
    Transfers []*Transfer `json:"transfers"`  // 转账列表
    Txs       []*Tx       `json:"txs"`        // 交易列表（原生代币）
}
```

**Transfer 字段**:
- `Pos`: 位置（区块号 << 16 | 索引）
- `From/To`: 发送/接收地址
- `Token`: 代币地址
- `Value`: 转账金额
- `Timestamp`: 时间戳（RFC3339格式）
- `TxHash`: 交易哈希
- `Type`: 转账类型

**Tx 字段**:
- `Block`: 区块号
- `From/To`: 发送/接收地址
- `Value`: 转账金额
- `TxHash`: 交易哈希
- `Time`: 时间戳（RFC3339格式）

### 数据来源

数据可以通过以下方式获取：

#### 方式1: 从 API 直接构建（最简单，推荐）

**使用 `build_db_from_api` 工具直接从 API 获取数据并构建数据库**：

```bash
cd codes
go run cmd/build_db_from_api/main.go <start_block> <end_block> <chain_id> [token_address]
```

**示例**：
```bash
# 构建以太坊主网区块 0-1000000 的数据库
go run cmd/build_db_from_api/main.go 0 1000000 1

# 只处理 USDT 代币
go run cmd/build_db_from_api/main.go 0 1000000 1 0xdAC17F958D2ee523a2206206994597C13D831ec7
```

**优点**：
- ✅ 无需准备数据文件
- ✅ 自动处理数据转换和写入
- ✅ 支持批量查询和限流
- ✅ 支持代币过滤

**工作原理**：
1. 使用 `data.Query_TokenTransaction_BlockBatch` 批量从 API 获取交易数据
2. 将获取的 `Transfer` 数据转换为 `QueryResult` 格式
3. 调用 `graph.SyncFromQresSimple` 同步到数据库

**注意**：
- 需要配置 API 服务器地址（在 `data/request.go` 中）
- 默认 API 地址：`http://localhost:8882/api/v1/token/transaction`
- 如果 API 不可用，请使用其他方式

#### 方式2: 从 OpenSearch 查询

使用 `opensearch` 包中的函数从 OpenSearch 查询并导出数据：

```go
import "transfer-graph-evm/opensearch"

config := &opensearch.OpenSearchConfig{
    Index:    "eth_block",  // 或 "bsc_block"
    Url:      "http://localhost:9200",
    User:     "admin",
    Password: "admin",
}

// 导出数据到文件
opensearch.DumpDataFromOpenSearch(
    startBlock,  // 起始区块号（必须是100000的倍数）
    endBlock,    // 结束区块号（必须是100000的倍数）
    100000,      // 步长（必须是100000）
    "/path/to/data",  // 数据目录
    config,
    nil,  // Statistics（可选）
)
```

然后使用 `build_db` 工具处理导出的文件。

#### 方式3: 使用已有数据文件

如果你已经有符合格式的数据文件（`.json.zst`），使用 `build_db` 工具：

```bash
go run cmd/build_db/main.go /path/to/data/files
```

## 数据库构建流程

### 步骤1: 配置数据库路径

编辑 `config.toml` 文件，设置数据库路径：

```toml
[database]
path = "/path/to/graph_db"        # 图数据库路径
cache = "/path/to/cache"          # 缓存路径
price_db_path = "/path/to/price_db" # 价格数据库路径（可选）
```

### 步骤2: 初始化数据库

```go
import (
    "context"
    "transfer-graph-evm/graph"
    "transfer-graph-evm/model"
)

// 初始化配置
model.InitGlobalTomlConfig()

// 打开数据库（readonly=false 表示可写）
dbPath := model.GetConfigDBPath()
g, err := graph.NewGraphDB(dbPath, false)
if err != nil {
    panic(err)
}
defer g.Close()
```

### 步骤3: 加载并处理数据文件

对于每个数据文件，执行以下步骤：

```go
import (
    "context"
    "transfer-graph-evm/data"
    "transfer-graph-evm/graph"
    "transfer-graph-evm/model"
    "transfer-graph-evm/pricedb"
)

// 1. 加载 QueryResult
fileName := "0_99999.json.zst"
dataDir := "/path/to/data"
qres, blockID, err := loadQueryResult(fileName, dataDir)
if err != nil {
    panic(err)
}

// 2. 同步数据到数据库
ctx := context.Background()
pdbPath := model.GetConfigPriceDBPath()
pdb, err := pricedb.NewPriceDB(pdbPath, false)
if err != nil {
    panic(err)
}
defer pdb.Close()

err = graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, 12)
if err != nil {
    panic(err)
}
```

### 步骤4: 批量处理多个文件

```go
import (
    "os"
    "path/filepath"
    "strings"
)

dataDir := "/path/to/data"
files, err := os.ReadDir(dataDir)
if err != nil {
    panic(err)
}

for _, file := range files {
    if !strings.HasSuffix(file.Name(), ".json.zst") {
        continue
    }
    
    fileName := file.Name()
    qres, blockID, err := loadQueryResult(fileName, dataDir)
    if err != nil {
        log.Printf("Failed to load %s: %v", fileName, err)
        continue
    }
    
    err = graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, 12)
    if err != nil {
        log.Printf("Failed to sync %s: %v", fileName, err)
        continue
    }
    
    log.Printf("Successfully synced %s (blockID: %d)", fileName, blockID)
}
```

## 代码示例

### 完整示例：构建数据库

创建一个 `build_db.go` 文件：

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "strings"
    
    "transfer-graph-evm/graph"
    "transfer-graph-evm/model"
    "transfer-graph-evm/pricedb"
    "transfer-graph-evm/utils"
)

func loadQueryResult(fileName, dataDir string) (*model.QueryResult, uint16, error) {
    // 从 graph/sync.go 复制 loadQueryResult 函数
    // 或使用 data.LoadQueryResult
    blockID := getBlockID(fileName)
    filePath := filepath.Join(dataDir, fileName)
    qres, err := data.LoadQueryResult(filePath)
    if err != nil {
        return nil, 0, fmt.Errorf("load query result failed: %w", err)
    }
    return qres, blockID, nil
}

func getBlockID(fileName string) uint16 {
    // 解析文件名获取 blockID
    // 文件名格式: {start_block}_{end_block}.json.zst
    // blockID = start_block / 100000
    // 实现省略...
}

func main() {
    // 1. 初始化配置和日志
    model.InitGlobalTomlConfig()
    utils.SetupLoggers()
    
    // 2. 打开数据库
    dbPath := model.GetConfigDBPath()
    g, err := graph.NewGraphDB(dbPath, false)
    if err != nil {
        log.Fatalf("Failed to open database: %v", err)
    }
    defer g.Close()
    
    // 3. 打开价格数据库（可选）
    pdbPath := model.GetConfigPriceDBPath()
    pdb, err := pricedb.NewPriceDB(pdbPath, false)
    if err != nil {
        log.Printf("Warning: Failed to open price DB: %v", err)
        pdb = nil
    }
    if pdb != nil {
        defer pdb.Close()
    }
    
    // 4. 处理数据文件
    dataDir := "/path/to/data"  // 修改为你的数据目录
    files, err := os.ReadDir(dataDir)
    if err != nil {
        log.Fatalf("Failed to read data directory: %v", err)
    }
    
    ctx := context.Background()
    parallel := 12  // 并发数
    
    for _, file := range files {
        if !strings.HasSuffix(file.Name(), ".json.zst") {
            continue
        }
        
        fileName := file.Name()
        log.Printf("Processing %s...", fileName)
        
        qres, blockID, err := loadQueryResult(fileName, dataDir)
        if err != nil {
            log.Printf("Failed to load %s: %v", fileName, err)
            continue
        }
        
        err = graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, parallel)
        if err != nil {
            log.Printf("Failed to sync %s: %v", fileName, err)
            continue
        }
        
        log.Printf("Successfully synced %s (blockID: %d)", fileName, blockID)
    }
    
    log.Println("Database build completed!")
}
```

### SyncFromQresSimple 函数说明

`SyncFromQresSimple` 函数执行以下操作：

1. **构建交易和转账映射**: 将 QueryResult 中的交易和转账按地址对分组
2. **计算出度**: 计算每个地址的出度，用于后续处理
3. **添加交易内转账**: 使用 `preprocess.AddWithinTx` 添加交易内的虚拟转账
4. **过滤代币**: 只保留支持的代币（通过 `model.IsSupportToken` 检查）
5. **构建子图**: 为每个代币构建子图结构
6. **写入数据库**:
   - 使用 `GWrite` 写入子图数据
   - 使用 `SWrite` 写入交易和转账数据

## 数据文件命名规则

数据文件必须遵循以下命名规则：

- **格式**: `{start_block}_{end_block}.json.zst`
- **区块范围**: 
  - `start_block` 必须是 100000 的倍数
  - `end_block` 必须是 100000 的倍数
  - `end_block - start_block == 100000`
- **示例**:
  - ✅ `0_99999.json.zst` (区块 0-99999)
  - ✅ `100000_199999.json.zst` (区块 100000-199999)
  - ✅ `200000_299999.json.zst` (区块 200000-299999)
  - ❌ `1000_2000.json.zst` (不是100000的倍数)
  - ❌ `100000_200000.json.zst` (范围不是100000)

## 数据库结构

数据库包含两个主要部分：

### 1. 主数据库 (`db/`)

存储子图和交易/转账数据：

- **子图数据**: 键格式为 `G{blockID}{tokenHash}`
- **交易数据**: 键格式为 `S{blockID}{tokenHash}{srcID}{desID}`
- **转账数据**: 键格式为 `S{blockID}{tokenHash}{srcID}{desID}`

### 2. 元数据库 (`metadata/`)

存储数据库元数据：

- 最早/最晚区块号
- 边数量统计
- 写入记录历史

## 常见问题

### Q1: 如何检查数据库是否已构建？

```go
g, err := graph.NewGraphDB(dbPath, true)  // readonly=true
if err != nil {
    // 数据库不存在或无法打开
}

metadata, err := g.GetMetadata()
if err != nil {
    // 无法读取元数据
}

fmt.Printf("Earliest Block: %d\n", metadata.EarliestBlock)
fmt.Printf("Latest Block: %d\n", metadata.LatestBlock)
fmt.Printf("Edge Count: %s\n", metadata.EdgeCount.String())
```

### Q2: 如何增量更新数据库？

数据库支持增量更新。只需处理新的数据文件，`SyncFromQresSimple` 会自动追加数据。

```go
// 处理新的区块范围
newFiles := []string{
    "1000000_1099999.json.zst",
    "1100000_1199999.json.zst",
}

for _, fileName := range newFiles {
    qres, blockID, _ := loadQueryResult(fileName, dataDir)
    graph.SyncFromQresSimple(ctx, qres, blockID, g, pdb, 12)
}
```

### Q3: 数据文件太大，内存不足怎么办？

`SyncFromQresSimple` 内部使用批量写入，会自动处理大数据。如果仍然遇到内存问题：

1. 减少并发数（`parallel` 参数）
2. 分批处理文件
3. 增加系统内存

### Q4: 如何只构建特定代币的数据？

在调用 `SyncFromQresSimple` 之前，过滤 QueryResult：

```go
// 只保留 USDT 转账
filteredTransfers := make([]*model.Transfer, 0)
for _, ts := range qres.Transfers {
    if ts.Token == utils.USDTAddress {
        filteredTransfers = append(filteredTransfers, ts)
    }
}
qres.Transfers = filteredTransfers
```

### Q5: 价格数据库是必需的吗？

价格数据库是可选的。如果不提供价格数据库（传入 `nil`），某些功能（如交易内转账分析）可能无法使用，但基本的图构建和查询不受影响。

## 性能优化建议

1. **并发处理**: 使用多个 goroutine 并行处理多个文件
2. **批量写入**: `SyncFromQresSimple` 已实现批量写入，无需额外优化
3. **SSD 存储**: 将数据库存储在 SSD 上以提高写入速度
4. **内存配置**: 确保有足够的内存（建议至少 16GB）

## 验证数据库

构建完成后，可以使用以下代码验证数据库：

```go
// 查询特定区块范围的子图
blockID := uint16(0)  // 对应区块 0-99999
token := utils.USDTAddress

subgraphs, err := g.BlockIDRangeWithTokenToSubgraphs(
    context.Background(),
    blockID, blockID,  // 起始和结束 blockID
    token,
    graph.DefaultQueryConfig(),
)
if err != nil {
    log.Fatalf("Failed to query: %v", err)
}

fmt.Printf("Found %d subgraphs\n", len(subgraphs))
```

## 总结

数据库构建流程：

1. ✅ 准备 QueryResult 格式的数据文件（`.json.zst`）
2. ✅ 配置 `config.toml` 中的数据库路径
3. ✅ 使用 `graph.SyncFromQresSimple` 同步数据
4. ✅ 验证数据库内容

如有问题，请参考代码中的 `graph/sync.go` 和 `graph/graph.go` 文件。
