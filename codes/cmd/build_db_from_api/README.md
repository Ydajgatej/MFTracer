# 从 API 直接构建数据库工具

这个工具可以直接从 API 获取数据并构建数据库，无需准备数据文件。

## 快速开始

### 1. 配置 API 地址

编辑 `codes/data/request.go`，修改 API 地址：

```go
const URL_TokenTransaction string = "http://your-api-server:8882/api/v1/token/transaction"
```

### 2. 配置数据库路径

编辑 `codes/config.toml`:

```toml
[database]
path = "/path/to/your/graph_db"
cache = "/path/to/your/cache"
price_db_path = "/path/to/your/price_db"  # 可选
```

### 3. 运行工具

```bash
cd codes
go run cmd/build_db_from_api/main.go <start_block> <end_block> <chain_id> [token_address]
```

## 参数说明

- `start_block`: 起始区块号（例如: 0）
- `end_block`: 结束区块号（例如: 1000000）
- `chain_id`: 链ID
  - `1` = 以太坊主网
  - `56` = BSC (Binance Smart Chain)
  - 其他链ID根据实际情况设置
- `token_address`: 可选，只处理指定代币（十六进制地址）

## 使用示例

### 示例1: 构建以太坊主网数据库

```bash
# 构建区块 0-1000000 的数据库
go run cmd/build_db_from_api/main.go 0 1000000 1
```

### 示例2: 只处理 USDT 代币

```bash
# USDT 地址: 0xdAC17F958D2ee523a2206206994597C13D831ec7
go run cmd/build_db_from_api/main.go 0 1000000 1 0xdAC17F958D2ee523a2206206994597C13D831ec7
```

### 示例3: 构建 BSC 数据库

```bash
go run cmd/build_db_from_api/main.go 0 1000000 56
```

## 工作原理

1. **批量查询**: 使用 `data.Query_TokenTransaction_BlockBatch` 批量从 API 获取交易数据
2. **数据转换**: 将 API 返回的 `Transfer` 数据转换为 `QueryResult` 格式
3. **构建子图**: 自动构建子图结构
4. **写入数据库**: 使用 `graph.SyncFromQresSimple` 同步到数据库

## 输出示例

```
Opening database at: /data/mftracer/graph_db
Opening price database at: /data/mftracer/price_db

Processing blocks 0-99999 (aligned to 0-99999)...
Querying 100000 blocks from API...
Retrieved 1234567 transfers from API
Syncing to database (blockID: 0)...
✅ Successfully synced blocks 0-99999

Processing blocks 100000-199999 (aligned to 100000-199999)...
Querying 100000 blocks from API...
Retrieved 2345678 transfers from API
Syncing to database (blockID: 1)...
✅ Successfully synced blocks 100000-199999

...

============================================================
Database build completed!
============================================================

Database Statistics:
  Earliest Block: 0
  Latest Block:   999999
  Edge Count:     1234567890
```

## 注意事项

### API 要求

- API 必须实现 `/api/v1/token/transaction` 接口
- 接口应接受 `ChainId` 和 `Number` (区块号) 参数
- 返回格式应符合 `Res_TokenTransaction` 结构

### 性能考虑

- **限流**: 工具会自动限流（每100个区块休眠100ms），避免对 API 造成压力
- **批量处理**: 按 100000 区块（BlockSpan）分组处理
- **内存使用**: 建议至少 16GB 内存

### 数据完整性

- API 返回的数据可能不包含原生代币交易（Tx），只有转账（Transfer）
- 这不会影响基本的图构建和查询功能
- 如果需要完整的原生代币交易数据，建议使用 OpenSearch 方式

## 故障排除

### 问题1: API 连接失败

**错误**: `Failed to query blocks: connection refused`

**解决**:
1. 检查 API 服务器是否运行
2. 检查 API 地址是否正确（在 `data/request.go` 中）
3. 检查网络连接

### 问题2: API 返回格式错误

**错误**: `json decode failed`

**解决**:
1. 检查 API 返回的 JSON 格式是否符合 `Res_TokenTransaction` 结构
2. 查看 API 文档确认接口规范

### 问题3: 数据库路径未配置

**错误**: `please configure database.path in config.toml`

**解决**: 编辑 `config.toml`，设置正确的数据库路径

### 问题4: 内存不足

**错误**: `out of memory`

**解决**:
- 减少处理的区块范围
- 分批运行（例如：先处理 0-100000，再处理 100000-200000）
- 增加系统内存

## 与 build_db 工具的区别

| 特性 | build_db_from_api | build_db |
|------|------------------|----------|
| 数据来源 | API | 文件（.json.zst） |
| 需要准备数据 | ❌ 否 | ✅ 是 |
| 实时获取 | ✅ 是 | ❌ 否 |
| 数据完整性 | 可能缺少原生代币交易 | 完整 |
| 适用场景 | API 可用时 | 已有数据文件 |

## 高级用法

### 自定义 API 地址

修改 `codes/data/request.go`:

```go
const URL_TokenTransaction string = "http://your-custom-api:port/api/v1/token/transaction"
```

### 调整限流参数

修改 `codes/cmd/build_db_from_api/main.go`:

```go
config := &data.TokenTransaction_BatchConfig{
    ChainId:    chainId,
    Blocks:     blocks,
    EverySleep: 50,              // 改为每50个区块休眠
    Sleep:      200 * time.Millisecond, // 改为休眠200ms
    TokenFilter: tokenFilter,
}
```

### 只处理特定代币列表

修改代码，添加多个代币到过滤器：

```go
tokenFilter := map[string]struct{}{
    utils.AddrToAddrString(model.HexToAddress("0x...")): {}, // USDT
    utils.AddrToAddrString(model.HexToAddress("0x...")): {}, // USDC
    // 添加更多代币...
}
```

## 更多信息

详细说明请参考 [DATABASE_BUILD_GUIDE.md](../../DATABASE_BUILD_GUIDE.md)
