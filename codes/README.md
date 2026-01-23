# MFTracer - EVM 兼容区块链资金流追踪系统

## 项目简介

MFTracer 是一个用于在 EVM 兼容区块链上自动追踪非法资金流的系统。该项目实现了转账图构建、资金流追踪、搜索和语义分析等功能，主要用于识别和分析区块链上的可疑资金流动。

本项目是论文 *Shedding Light on Shadows: Automatically Tracing Illicit Money Flows on EVM-Compatible Blockchains* (SIGMETRICS 2026) 的代码实现。

## 项目结构

```
codes/
├── main.go                 # 程序入口（当前为空）
├── config.toml            # 配置文件
├── go.mod                 # Go 模块定义
├── go.sum                 # 依赖校验和
│
├── model/                 # 数据模型定义
│   ├── address.go         # 地址处理
│   ├── config.go          # 配置管理
│   ├── model.go           # 核心数据模型（Transfer, Tx等）
│   ├── query.go           # 查询相关模型
│   └── subgraph.go        # 子图模型
│
├── graph/                 # 图数据库模块
│   ├── graph.go           # 图数据库核心实现
│   ├── query.go           # 图查询功能
│   ├── pebble.go          # Pebble 数据库封装
│   ├── metrics.go         # 性能指标
│   └── sync.go            # 数据同步
│
├── encoding/              # 编码/解码模块
│   ├── encoding.go        # 编码接口和实现
│   └── encoding_msgp.go   # MessagePack 编码实现
│
├── search/                # 搜索模块
│   ├── search.go          # 搜索核心算法
│   ├── maingraph.go       # 主图搜索
│   ├── multigraph.go      # 多图搜索
│   ├── basic.go           # 基础搜索功能
│   └── back.go            # 回溯搜索
│
├── flow/                  # 资金流分析模块
│   ├── rpflow.go          # 递归传播流（RP Flow）算法
│   ├── model.go           # 流模型定义
│   ├── edges.go           # 边处理
│   └── utils.go           # 工具函数
│
├── data/                  # 数据处理模块
│   ├── request.go         # API 请求处理
│   ├── cache.go           # 缓存管理
│   ├── local.go           # 本地数据处理
│   ├── json.go            # JSON 处理
│   └── show.go            # 数据展示
│
├── pricedb/               # 价格数据库模块
│   ├── db.go              # 价格数据库接口
│   ├── pebble.go          # Pebble 实现
│   ├── model.go           # 价格数据模型
│   ├── encoding.go        # 价格数据编码
│   ├── cache.go           # 缓存
│   ├── request.go         # 价格数据请求
│   └── utils.go           # 工具函数
│
├── opensearch/            # OpenSearch 集成
│   ├── opensearch.go      # OpenSearch 客户端
│   ├── dsl.go             # 查询 DSL
│   └── stats.go           # 统计功能
│
├── preprocess/            # 数据预处理
│   ├── utils.go           # 预处理工具
│   └── within.go          # 交易内处理
│
├── experiment/            # 实验代码
│   └── trace.go           # 资金流追踪实验
│
└── utils/                 # 工具模块
    ├── log.go             # 日志系统
    ├── token.go           # Token 工具（USDT等）
    ├── file.go            # 文件操作
    ├── compression.go     # 压缩工具
    ├── signal.go          # 信号处理
    ├── size.go            # 大小计算
    ├── atomicerr.go       # 原子错误处理
    ├── counter_map.go     # 计数器映射
    └── utils.go           # 通用工具
```

## 核心功能模块

### 1. 图数据库 (graph/)
- **GraphDB**: 基于 Pebble 的图数据库实现
- **子图管理**: 按区块和代币组织子图数据
- **查询功能**: 支持高效的图遍历和查询
- **数据同步**: 支持增量数据同步

### 2. 资金流追踪 (flow/)
实现了多种资金流算法：
- **RP Flow (Recursive Propagation Flow)**: 递归传播流算法
- **Threshold Flow**: 阈值流算法
- **Threshold Age Flow**: 带年龄限制的阈值流
- **Label Flow**: 带标签的资金流追踪

### 3. 搜索模块 (search/)
- **子图搜索**: 在单个子图内搜索路径
- **多图搜索**: 跨多个子图搜索
- **主图构建**: 构建主图用于分析
- **路径回溯**: 回溯找到完整路径

### 4. 数据处理 (data/)
- **API 请求**: 从外部 API 获取交易数据
- **缓存管理**: 缓存查询结果
- **数据转换**: 处理不同格式的数据

### 5. 价格数据库 (pricedb/)
- **价格存储**: 存储代币价格历史
- **价格查询**: 查询特定时间点的价格
- **价格转换**: 将代币数量转换为美元价值

## 配置说明

项目使用 `config.toml` 进行配置，主要配置项包括：

```toml
[database]
path = "path/to/database"        # 图数据库路径
cache = "path/to/cache"          # 缓存路径
price_db_path = "path/to/price_db" # 价格数据库路径

[search]
out_degree_limit = 1000          # 出度限制
depth = 10                        # 搜索深度

[flow]
activate_threshold = 100          # 激活阈值（美元）
age_limit = 10                   # 年龄限制（跳数）
label_limit = 3000                # 标签数量限制

[log]
level = "info"                    # 日志级别：debug, info, warn, error
```

### 完整配置结构

根据 `model/config.go`，还支持以下配置：

- **Cex**: 中心化交易所地址文件配置
- **Path**: 路径搜索配置（深度、最大路径数等）
- **Aws**: AWS S3 数据源配置（区块范围、日期范围等）

## 依赖项

主要依赖包括：

- **github.com/cockroachdb/pebble**: 嵌入式键值数据库
- **github.com/ethereum/go-ethereum**: 以太坊相关功能
- **github.com/opensearch-project/opensearch-go/v2**: OpenSearch 客户端
- **github.com/tinylib/msgp**: MessagePack 编码
- **github.com/klauspost/compress**: 压缩库（zstd）
- **golang.org/x/sync**: 并发控制

完整依赖列表请参考 `go.mod` 文件。

## 如何运行项目

### 前置要求

1. **Go 环境**: 需要 Go 1.24.0 或更高版本
2. **数据库路径**: 需要准备图数据库和价格数据库的存储路径
3. **配置文件**: 需要配置 `config.toml` 文件

### 安装依赖

```bash
cd codes
go mod download
```

### 配置项目

1. 复制并编辑配置文件：
```bash
cp config.toml config.toml.local
# 编辑 config.toml.local，设置数据库路径等配置
```

2. 确保数据库路径存在：
```bash
mkdir -p path/to/database
mkdir -p path/to/cache
mkdir -p path/to/price_db
```

### 运行示例

项目目前 `main.go` 为空，主要功能通过 `experiment/trace.go` 中的函数提供。

#### 资金流追踪示例

`experiment/trace.go` 提供了 `TraceDownstream` 函数，用于追踪下游资金流：

```go
func TraceDownstream(
    ctx context.Context,
    sBlockId, eBlockId uint16,              // 区块范围
    srcAddressFilePath string,              // 源地址文件路径
    allowedAddressFilePath string,          // 允许的地址文件（可选）
    forbiddenAddressFilePath string,         // 禁止的地址文件（可选）
    oFilePath string,                       // 输出文件路径
) error
```

输出文件包括：
- `{oFilePath}.topn.csv`: Top N 节点结果
- `{oFilePath}.alln.csv`: 所有节点结果
- `{oFilePath}.alle.csv`: 所有边（交易）结果

### 构建项目

```bash
cd codes
go build -o mftracer .
```

### 使用作为库

项目也可以作为库使用，导入方式：

```go
import (
    "transfer-graph-evm/graph"
    "transfer-graph-evm/search"
    "transfer-graph-evm/flow"
    "transfer-graph-evm/model"
    // ...
)
```

## 主要数据结构

### Transfer（转账）
- `Pos`: 位置（区块 << 16 | 索引）
- `From/To`: 发送/接收地址
- `Token`: 代币地址
- `Value`: 转账金额
- `Timestamp`: 时间戳
- `TxHash`: 交易哈希

### Subgraph（子图）
- `BlockID`: 区块 ID
- `Token`: 代币地址
- `NodePtrs`: 节点指针数组
- `Columns`: 边数据（邻接表）
- `AddressMap`: 地址到 ID 的映射

### FlowGraph（流图）
- `Nodes`: 节点映射
- `Edges`: 边列表
- `SrcAddresses`: 源地址列表
- `DesAddresses`: 目标地址列表

## 数据格式

### 地址文件格式
地址文件应为文本文件，每行一个地址（十六进制格式）：
```
0x1234567890123456789012345678901234567890
0xabcdefabcdefabcdefabcdefabcdefabcdefabcd
```

### 输出 CSV 格式

**节点结果** (`*.alln.csv`, `*.topn.csv`):
```csv
address,total_in,total_out,remaining
0x...,1000.00,500.00,500.00
```

**边结果** (`*.alle.csv`):
```csv
pos,from,to,value,used_value,timestamp,tx_hash,age
12345,0x...,0x...,100.00,100.00,2024-01-01T00:00:00Z,0x...,1
```

## 性能优化

- **并行查询**: 支持多线程并行查询
- **批量写入**: 使用批量写入优化数据库性能
- **缓存机制**: 多层缓存减少重复查询
- **压缩存储**: 使用 zstd 压缩存储数据

## 日志系统

项目使用结构化日志，支持以下级别：
- `debug`: 调试信息
- `info`: 一般信息（默认）
- `warn`: 警告信息
- `error`: 错误信息

日志级别通过 `config.toml` 中的 `[log].level` 配置。

## 注意事项

1. **数据库路径**: 确保数据库路径有足够的磁盘空间
2. **内存使用**: 大规模图查询可能消耗大量内存
3. **并发限制**: 根据系统资源调整并发查询数量
4. **配置文件**: 运行前必须正确配置 `config.toml`

## 开发说明

### 添加新功能

1. 在相应模块目录下添加新文件
2. 遵循现有的代码风格和包结构
3. 添加必要的测试和文档

### 代码组织原则

- 每个包负责特定功能领域
- 使用接口提高可扩展性
- 错误处理要明确和一致
- 日志记录关键操作

## 许可证

请参考项目根目录的许可证文件。

## 相关论文

本项目是论文 *Shedding Light on Shadows: Automatically Tracing Illicit Money Flows on EVM-Compatible Blockchains* (SIGMETRICS 2026) 的实现。

## 贡献

欢迎提交 Issue 和 Pull Request。

## 联系方式

如有问题，请通过 Issue 联系项目维护者。
