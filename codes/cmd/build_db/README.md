# 数据库构建工具使用说明

## 快速开始

### 1. 准备数据文件

确保你有符合格式的数据文件：
- 文件名格式: `{start_block}_{end_block}.json.zst`
- 例如: `0_99999.json.zst`, `100000_199999.json.zst`
- 区块范围必须是 100000 的倍数

### 2. 配置数据库路径

编辑 `config.toml`:

```toml
[database]
path = "/path/to/your/graph_db"        # 修改为你的数据库路径
cache = "/path/to/your/cache"          # 修改为你的缓存路径
price_db_path = "/path/to/your/price_db" # 可选：价格数据库路径
```

### 3. 运行构建工具

```bash
cd codes
go run cmd/build_db/main.go /path/to/data/files
```

或者编译后运行：

```bash
cd codes
go build -o build_db cmd/build_db/main.go
./build_db /path/to/data/files
```

## 示例

假设你的数据文件在 `/data/blockchain/` 目录下：

```bash
# 查看数据文件
ls /data/blockchain/
# 输出:
# 0_99999.json.zst
# 100000_199999.json.zst
# 200000_299999.json.zst

# 运行构建工具
go run cmd/build_db/main.go /data/blockchain/
```

## 输出示例

```
Opening database at: /data/mftracer/graph_db
Opening price database at: /data/mftracer/price_db
Reading data files from: /data/blockchain/
Found 3 data files to process
[1/3] Processing 0_99999.json.zst...
  Loaded: 123456 transfers, 78901 txs, blockID: 0
  ✅ Successfully synced 0_99999.json.zst
[2/3] Processing 100000_199999.json.zst...
  Loaded: 234567 transfers, 89012 txs, blockID: 1
  ✅ Successfully synced 100000_199999.json.zst
[3/3] Processing 200000_299999.json.zst...
  Loaded: 345678 transfers, 90123 txs, blockID: 2
  ✅ Successfully synced 200000_299999.json.zst

============================================================
Database build completed!
  Success: 3 files
  Failed:  0 files
============================================================

Database Statistics:
  Earliest Block: 0
  Latest Block:   299999
  Edge Count:     1234567890
  Write Records:  3
```

## 注意事项

1. **数据文件格式**: 确保文件是 zstd 压缩的 JSON 格式
2. **区块范围**: 必须是 100000 的倍数
3. **磁盘空间**: 确保有足够的磁盘空间（数据库大小约为原始数据的 2-3 倍）
4. **内存**: 建议至少 16GB 内存
5. **并发数**: 默认并发数为 12，可在代码中调整 `parallel` 变量

## 故障排除

### 问题1: 数据库路径未配置

**错误**: `Please configure database.path in config.toml`

**解决**: 编辑 `config.toml`，设置正确的数据库路径

### 问题2: 文件格式错误

**错误**: `invalid file name format: xxx`

**解决**: 确保文件名格式为 `{start_block}_{end_block}.json.zst`，且区块范围是 100000 的倍数

### 问题3: 内存不足

**错误**: `out of memory` 或程序崩溃

**解决**: 
- 减少并发数（修改代码中的 `parallel` 变量）
- 增加系统内存
- 分批处理文件

### 问题4: 数据库锁定

**错误**: `database is locked`

**解决**: 
- 确保没有其他程序正在使用数据库
- 检查数据库目录权限

## 更多信息

详细说明请参考 [DATABASE_BUILD_GUIDE.md](../DATABASE_BUILD_GUIDE.md)
