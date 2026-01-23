// package data 定义数据处理包，主要用于从API获取和处理交易数据
package data

import (
	"bytes"          // 字节缓冲区操作
	"encoding/csv"   // CSV文件解析
	"encoding/json"  // JSON编码/解码
	"fmt"            // 格式化输出
	"math"           // 数学运算
	"math/big"       // 大整数运算
	"net/http"       // HTTP客户端
	"net/url"        // URL解析
	"strconv"        // 字符串转换
	"strings"        // 字符串操作
	"sync"           // 同步原语（互斥锁等）
	"time"           // 时间处理
	"transfer-graph-evm/model"  // 项目内部模型定义
	"transfer-graph-evm/utils"  // 项目内部工具函数

	"github.com/ethereum/go-ethereum/common/hexutil"  // 以太坊十六进制工具
	"github.com/fbsobreira/gotron-sdk/pkg/common"     // Tron SDK通用工具
	"golang.org/x/sync/errgroup"                       // 错误组，用于并发控制
)

// URL_SCHEME 定义API请求使用的协议方案（HTTP）
const URL_SCHEME string = "http"
// URL_HOST 定义API服务器的主机地址和端口
const URL_HOST string = "localhost:8002"
// URL_TokenTransaction_PATH 定义代币交易查询API的路径
const URL_TokenTransaction_PATH string = "/api/v1/token/transaction"
// URL_TokenTransaction 定义代币交易查询API的完整URL
const URL_TokenTransaction string = "http://localhost:8882/api/v1/token/transaction"
// URL_ConditionTokenTransaction_PATH 定义条件代币交易查询API的路径
const URL_ConditionTokenTransaction_PATH string = "/api/v1/condition/token/transaction"
// URL_ConditionTokenTransaction 定义条件代币交易查询API的完整URL
const URL_ConditionTokenTransaction string = "http://localhost:8882/api/v1/condition/token/transaction"

// GLOBAL_TOTAL_LIMIT 全局总限制：单次查询最多获取的交易数量
const GLOBAL_TOTAL_LIMIT int = 2000  // Global limit for the number of transactions to fetch
// GLOBAL_SINGLE_LIMIT 全局单次限制：每次API请求最多获取的交易数量
const GLOBAL_SINGLE_LIMIT int = 1000 // Limit for each single request to the API

// Req_ConditionTokenTransaction 条件代币交易查询请求结构体
type Req_ConditionTokenTransaction struct {
	ChainId int `json:"ChainId"`  // 链ID
	//From           string `json:"From"`  // 发送地址（已注释，未使用）
	To             string `json:"To"`              // 接收地址
	Coin           string `json:"Coin"`            // 代币地址
	StartTimestamp string `json:"StartTimestamp"`  // 起始时间戳
	//EndTimestamp   string `json:"EndTimestamp"`  // 结束时间戳（已注释，未使用）
	Limit  int `json:"Limit"`   // 返回结果数量限制
	Offset int `json:"Offset"`  // 分页偏移量
}

// Res_Transaction API返回的交易数据结构体
type Res_Transaction struct {
	From      string  `json:"From"`      // 发送地址（十六进制字符串）
	To        string  `json:"To"`        // 接收地址（十六进制字符串）
	Type      uint32  `json:"Type"`      // 交易类型
	Identity  uint32  `json:"Identity"`  // 交易标识符
	Coin      string  `json:"Coin"`     // 代币地址（十六进制字符串）
	Value     string  `json:"Value"`    // 转账金额（字符串格式）
	Block     uint64  `json:"Number"`   // 区块号
	Index     uint32  `json:"Index"`    // 交易在区块中的索引
	TxHash    string  `json:"Tx"`       // 交易哈希（十六进制字符串）
	Timestamp string  `json:"Timestamp"` // 时间戳（字符串格式）
	TxFrom    string  `json:"TxFrom"`   // 交易发起地址（十六进制字符串）
	TxTo      string  `json:"TxTo"`     // 交易接收地址（十六进制字符串）
	RealValue float64 `json:"TokenPrice"` // 代币的美元价值
}

// Res_Transaction_Byte API返回的交易数据结构体（字节格式版本）
type Res_Transaction_Byte struct {
	From      []byte  `json:"from"`       // 发送地址（字节数组）
	To        []byte  `json:"to"`         // 接收地址（字节数组）
	Type      uint32  `json:"type"`       // 交易类型
	Identity  uint32  `json:"identity"`    // 交易标识符
	Coin      []byte  `json:"coin"`       // 代币地址（字节数组）
	Value     []byte  `json:"value"`      // 转账金额（字节数组）
	Block     string  `json:"number"`     // 区块号（字符串格式）
	Index     uint32  `json:"index"`     // 交易在区块中的索引
	TxHash    []byte  `json:"tx"`        // 交易哈希（字节数组）
	Timestamp string  `json:"timestamp"` // 时间戳（字符串格式，Unix毫秒时间戳）
	TxFrom    []byte  `json:"tx_from"`   // 交易发起地址（字节数组）
	TxTo      []byte  `json:"tx_to"`     // 交易接收地址（字节数组）
	RealValue float64 `json:"token_price"` // 代币的美元价值
}

// Decode 将Res_Transaction_Byte转换为model.Transfer结构
func (r *Res_Transaction_Byte) Decode() (*model.Transfer, error) {
	ret := &model.Transfer{}  // 创建Transfer结构体实例
	// 解析区块号，如果成功则计算位置（Pos = 区块号左移16位 | 索引）
	if block, err := strconv.ParseUint(r.Block, 10, 64); err == nil {
		ret.Pos = block<<16 | uint64(r.Index)  // 位置编码：高48位是区块号，低16位是索引
	} else {
		return nil, err  // 解析失败返回错误
	}
	ret.Txid = uint16(r.Identity)  // 将Identity转换为uint16作为交易ID
	ret.Type = uint16(r.Type)     // 将Type转换为uint16
	ret.From = model.BytesToAddress(r.From)  // 将字节数组转换为地址
	ret.To = model.BytesToAddress(r.To)    // 将字节数组转换为地址
	ret.Token = model.BytesToAddress(r.Coin) // 将代币地址字节数组转换为地址
	// 将金额字节数组转换为大整数
	ret.Value = (*hexutil.Big)(big.NewInt(0).SetBytes(r.Value))
	// 解析时间戳（Unix毫秒时间戳）并转换为RFC3339格式
	if unixTimeMs, err := strconv.ParseInt(r.Timestamp, 10, 64); err == nil {
		ret.Timestamp = time.UnixMilli(unixTimeMs).Format(time.RFC3339)  // 转换为RFC3339格式
	} else {
		return nil, err  // 解析失败返回错误
	}
	ret.TxHash = common.BytesToHash(r.TxHash)  // 将字节数组转换为哈希
	return ret, nil  // 返回转换后的Transfer结构
}

// Res_Transaction_String API返回的交易数据结构体（字符串格式版本）
type Res_Transaction_String struct {
	From      string  `json:"from"`       // 发送地址（十六进制字符串）
	To        string  `json:"to"`         // 接收地址（十六进制字符串）
	Type      uint32  `json:"type"`      // 交易类型
	Identity  uint32  `json:"identity"`   // 交易标识符
	Coin      string  `json:"coin"`      // 代币地址（十六进制字符串）
	Value     string  `json:"value"`     // 转账金额（十六进制字符串）
	Block     string  `json:"number"`   // 区块号（字符串格式）
	Index     uint32  `json:"index"`    // 交易在区块中的索引
	TxHash    string  `json:"tx"`       // 交易哈希（十六进制字符串）
	Timestamp string  `json:"timestamp"` // 时间戳（字符串格式，Unix毫秒时间戳）
	TxFrom    string  `json:"tx_from"`  // 交易发起地址（十六进制字符串）
	TxTo      string  `json:"tx_to"`    // 交易接收地址（十六进制字符串）
	RealValue float64 `json:"token_price"` // 代币的美元价值
}

// Decode 将Res_Transaction_String转换为model.Transfer结构
func (r *Res_Transaction_String) Decode() (*model.Transfer, error) {
	ret := &model.Transfer{}  // 创建Transfer结构体实例
	// 解析区块号，如果成功则计算位置（Pos = 区块号左移16位 | 索引）
	if block, err := strconv.ParseUint(r.Block, 10, 64); err == nil {
		ret.Pos = block<<16 | uint64(r.Index)  // 位置编码：高48位是区块号，低16位是索引
	} else {
		return nil, err  // 解析失败返回错误
	}
	ret.Txid = uint16(r.Identity)  // 将Identity转换为uint16作为交易ID
	ret.Type = uint16(r.Type)     // 将Type转换为uint16
	ret.From = model.HexToAddress(r.From)  // 将十六进制字符串转换为地址
	ret.To = model.HexToAddress(r.To)    // 将十六进制字符串转换为地址
	ret.Token = model.HexToAddress(r.Coin) // 将代币地址十六进制字符串转换为地址
	// 将金额十六进制字符串转换为大整数（base 16）
	if value, success := big.NewInt(0).SetString(r.Value, 16); success {
		ret.Value = (*hexutil.Big)(value)  // 转换成功，赋值
	} else {
		return nil, fmt.Errorf("invalid value: %s", r.Value)  // 转换失败返回错误
	}
	// 解析时间戳（Unix毫秒时间戳）并转换为RFC3339格式
	if unixTimeMs, err := strconv.ParseInt(r.Timestamp, 10, 64); err == nil {
		ret.Timestamp = time.UnixMilli(unixTimeMs).Format(time.RFC3339)  // 转换为RFC3339格式
	} else {
		return nil, err  // 解析失败返回错误
	}
	// 将交易哈希十六进制字符串转换为哈希
	if hash, err := common.HexToHash(r.TxHash); err == nil {
		ret.TxHash = hash  // 转换成功，赋值
	} else {
		return nil, err  // 转换失败返回错误
	}
	return ret, nil  // 返回转换后的Transfer结构
}

// @format CSV格式说明
// CSV行格式：15个字段，用引号包围
// "hex(from)","hex(to)","type","identity","hex(coin)","value","number","index","hex(tx)","timestamp","hex(tx_from)","hex(tx_to)","hex(gp)","hex(func)","token_price"
const csvLineParts = 15  // CSV行应包含的字段数量

// Res_Transaction_CSVLine CSV格式的交易数据行（字符串类型）
type Res_Transaction_CSVLine string

// Decode 将CSV行解析并转换为model.Transfer结构
func (r Res_Transaction_CSVLine) Decode() (*model.Transfer, error) {
	line := string(r)  // 将类型转换为字符串
	reader := csv.NewReader(strings.NewReader(line))  // 创建CSV读取器
	parts, err := reader.Read()  // 读取CSV行，解析为字段数组
	if err != nil {
		return nil, err  // 读取失败返回错误
	}
	// 检查字段数量是否正确
	if len(parts) != csvLineParts {
		return nil, fmt.Errorf("invalid line: %d: %s", len(parts), line)  // 字段数量不匹配返回错误
	}
	// 移除每个字段前后的引号
	for i := range parts {
		parts[i] = strings.TrimPrefix(parts[i], "\"")  // 移除前导引号
		parts[i] = strings.TrimSuffix(parts[i], "\"")  // 移除尾随引号
	}
	// 创建Res_Transaction_String结构体并填充字段
	obj := &Res_Transaction_String{
		From:      parts[0],   // 发送地址（索引0）
		To:        parts[1],   // 接收地址（索引1）
		Coin:      parts[4],   // 代币地址（索引4）
		Value:     parts[5],   // 转账金额（索引5）
		Block:     parts[6],   // 区块号（索引6）
		TxHash:    parts[8],   // 交易哈希（索引8）
		Timestamp: parts[9],   // 时间戳（索引9）
		TxFrom:    parts[10],  // 交易发起地址（索引10）
		TxTo:      parts[11],  // 交易接收地址（索引11）
	}
	// 解析交易类型（索引2，十进制）
	if ttype, err := strconv.ParseUint(parts[2], 10, 32); err != nil {
		return nil, err  // 解析失败返回错误
	} else {
		obj.Type = uint32(ttype)  // 转换成功，赋值
	}
	// 解析交易标识符（索引3，十进制）
	if identity, err := strconv.ParseUint(parts[3], 10, 32); err != nil {
		return nil, err  // 解析失败返回错误
	} else {
		obj.Identity = uint32(identity)  // 转换成功，赋值
	}
	// 解析交易索引（索引7，十进制）
	if index, err := strconv.ParseUint(parts[7], 10, 32); err != nil {
		return nil, err  // 解析失败返回错误
	} else {
		obj.Index = uint32(index)  // 转换成功，赋值
	}
	return obj.Decode()  // 调用Res_Transaction_String的Decode方法进行最终转换
}

// @format CSV版本2格式说明
// CSV行格式：8个字段
// block, timestamp, index, hex(tx), string(coin), string(from), string(to), string_base10(value), float64(usd_value)
// 时间戳格式示例："2025-12-12 01:48:12"
const csvLinePartsVer2 = 8  // CSV版本2应包含的字段数量

// Res_Transaction_CSVLine_Ver2 CSV版本2格式的交易数据行（字符串类型）
type Res_Transaction_CSVLine_Ver2 string

// Decode 将CSV版本2行解析并转换为model.Transfer结构
func (r Res_Transaction_CSVLine_Ver2) Decode() (*model.Transfer, error) {
	line := string(r)  // 将类型转换为字符串
	reader := csv.NewReader(strings.NewReader(line))  // 创建CSV读取器
	parts, err := reader.Read()  // 读取CSV行，解析为字段数组
	if err != nil {
		return nil, err  // 读取失败返回错误
	}
	// 检查字段数量是否正确
	if len(parts) != csvLinePartsVer2 {
		return nil, fmt.Errorf("invalid line: %d: %s", len(parts), line)  // 字段数量不匹配返回错误
	}
	ret := &model.Transfer{}  // 创建Transfer结构体实例
	var block, index uint64    // 声明区块号和索引变量
	// 解析区块号（索引0，十进制）
	if block, err = strconv.ParseUint(parts[0], 10, 64); err != nil {
		return nil, err  // 解析失败返回错误
	}
	// 解析交易索引（索引2，十进制）
	if index, err = strconv.ParseUint(parts[2], 10, 32); err != nil {
		return nil, err  // 解析失败返回错误
	}
	ret.Pos = block<<16 | index  // 位置编码：高48位是区块号，低16位是索引

	// 解析时间戳，格式为"2006-01-02 15:04:05"并转换为RFC3339格式
	if ts, err := time.ParseInLocation("2006-01-02 15:04:05", parts[1], time.UTC); err != nil {
		return nil, fmt.Errorf("parse timestamp: %w", err)  // 解析失败返回错误
	} else {
		ret.Timestamp = ts.Format(time.RFC3339)  // 转换为RFC3339格式
	}

	// 将交易哈希十六进制字符串转换为哈希
	if hash, err := common.HexToHash(parts[3]); err == nil {
		ret.TxHash = hash  // 转换成功，赋值
	} else {
		return nil, err  // 转换失败返回错误
	}
	ret.Token = model.HexToAddress(parts[4])  // 将代币地址十六进制字符串转换为地址（索引4）
	ret.From = model.HexToAddress(parts[5])   // 将发送地址十六进制字符串转换为地址（索引5）
	ret.To = model.HexToAddress(parts[6])     // 将接收地址十六进制字符串转换为地址（索引6）
	// 将金额字符串（十进制）转换为大整数
	if value, success := big.NewInt(0).SetString(parts[7], 10); success {
		ret.Value = (*hexutil.Big)(value)  // 转换成功，赋值
	} else {
		return nil, fmt.Errorf("invalid value: %s", parts[7])  // 转换失败返回错误
	}

	ret.Type = uint16(model.TransferTypeEvent)  // 设置交易类型为事件类型
	ret.Txid = 1  // 设置交易ID为1

	return ret, nil  // 返回转换后的Transfer结构
}

// @format CSV版本3格式说明
// CSV行格式：5个字段
// int(block), int(index), string(from), string(to), float(usd_value)
const csvLinePartsVer3 = 5  // CSV版本3应包含的字段数量

// Res_Transaction_CSVLine_Ver3 CSV版本3格式的交易数据行（字符串类型）
type Res_Transaction_CSVLine_Ver3 string

// Decode 将CSV版本3行解析并转换为model.Transfer结构
func (r Res_Transaction_CSVLine_Ver3) Decode() (*model.Transfer, error) {
	line := string(r)  // 将类型转换为字符串
	reader := csv.NewReader(strings.NewReader(line))  // 创建CSV读取器
	parts, err := reader.Read()  // 读取CSV行，解析为字段数组
	if err != nil {
		return nil, err  // 读取失败返回错误
	}
	// 检查字段数量是否正确
	if len(parts) != csvLinePartsVer3 {
		return nil, fmt.Errorf("invalid line: %d: %s", len(parts), line)  // 字段数量不匹配返回错误
	}
	ret := &model.Transfer{}  // 创建Transfer结构体实例
	var block, index uint64    // 声明区块号和索引变量
	// 解析区块号（索引0，十进制）
	if block, err = strconv.ParseUint(parts[0], 10, 64); err != nil {
		return nil, err  // 解析失败返回错误
	}
	// 解析交易索引（索引1，十进制）
	if index, err = strconv.ParseUint(parts[1], 10, 32); err != nil {
		return nil, err  // 解析失败返回错误
	}
	ret.Pos = block<<16 | index  // 位置编码：高48位是区块号，低16位是索引
	ret.From = model.HexToAddress(parts[2])  // 将发送地址十六进制字符串转换为地址（索引2）
	ret.To = model.HexToAddress(parts[3])    // 将接收地址十六进制字符串转换为地址（索引3）
	ret.Token = utils.USDTAddress  // 固定使用USDT地址作为代币地址
	// 解析美元价值（索引4，浮点数）并转换为整数（乘以10的DollarDecimals次方）
	if usd_value, err := strconv.ParseFloat(parts[4], 64); err != nil {
		return nil, err  // 解析失败返回错误
	} else {
		// 将美元价值转换为整数：乘以10的DollarDecimals次方（通常是6，即1000000）
		usd_value_int, _ := big.NewFloat(usd_value * math.Pow10(model.DollarDecimals)).Int(nil)
		ret.Value = (*hexutil.Big)(usd_value_int)  // 赋值给Value字段
	}
	return ret, nil  // 返回转换后的Transfer结构
}

// Res_ConditionTokenTransaction 条件代币交易查询的响应结构体
type Res_ConditionTokenTransaction struct {
	Total        int                `json:"Total"`        // 总交易数量
	Transactions []*Res_Transaction `json:"Transactions"` // 交易列表
	NewOffset    int                `json:"NewOffset"`    // 新的偏移量（用于分页）
}

// Req_TokenTransaction 代币交易查询请求结构体
type Req_TokenTransaction struct {
	ChainId int    `json:"ChainId"` // 链ID
	Block   uint64 `json:"Number"`  // 区块号
}

// Res_TokenTransaction 代币交易查询的响应结构体
type Res_TokenTransaction struct {
	ChainId      int                `json:"ChainId"`      // 链ID
	Blocks       []uint64           `json:"Numbers"`      // 区块号列表
	Transactions []*Res_Transaction `json:"Transactions"` // 交易列表
}

// Query_ConditionTokenTransaction 查询条件代币交易，支持分页获取
func Query_ConditionTokenTransaction(initReq *Req_ConditionTokenTransaction, totalLimit int) ([]*model.Transfer, error) {
	ret := make([]*model.Transfer, 0)  // 初始化返回结果切片
	// 如果总限制小于等于0，使用全局总限制
	if totalLimit <= 0 {
		totalLimit = GLOBAL_TOTAL_LIMIT
	}
	newOffset := 0  // 初始化偏移量为0
	// 循环获取数据，直到达到总限制或没有更多数据
	for len(ret) < totalLimit {
		initReq.Offset = newOffset  // 设置当前请求的偏移量
		// 计算本次请求的限制数量：如果剩余数量小于单次限制，则使用剩余数量
		if totalLimit-len(ret) < GLOBAL_SINGLE_LIMIT {
			initReq.Limit = totalLimit - len(ret)  // 使用剩余数量
		} else {
			initReq.Limit = GLOBAL_SINGLE_LIMIT  // 使用全局单次限制
		}
		thisSingleLimit := initReq.Limit  // 保存本次请求的限制数量
		// 将请求结构体序列化为JSON
		data, err := json.Marshal(initReq)
		if err != nil {
			return nil, err  // 序列化失败返回错误
		}
		// 创建HTTP GET请求
		req, err := http.NewRequest("GET", URL_ConditionTokenTransaction, bytes.NewBuffer(data))
		if err != nil {
			return nil, err  // 创建请求失败返回错误
		}
		req.Header.Add("Content-Type", "application/json")  // 设置请求头
		client := &http.Client{}  // 创建HTTP客户端
		res, err := client.Do(req)  // 发送请求
		if err != nil {
			return nil, err  // 请求失败返回错误
		}
		defer res.Body.Close()  // 确保响应体被关闭
		resBody := &Res_ConditionTokenTransaction{}  // 创建响应结构体
		// 解析响应JSON
		err = json.NewDecoder(res.Body).Decode(resBody)
		if err != nil {
			return nil, err  // 解析失败返回错误
		}
		// 如果总数为0，说明没有更多数据，退出循环
		if resBody.Total == 0 {
			break
		} else {
			// 转换响应中的交易数据为Transfer结构
			if retTransfers, err := convertConditionTokenTransaction(resBody.Transactions, nil); err != nil {
				return nil, err  // 转换失败返回错误
			} else {
				ret = append(ret, retTransfers...)  // 追加到结果切片
			}
			// 如果返回的总数小于本次请求的限制，说明没有更多数据，退出循环
			if resBody.Total < thisSingleLimit {
				break
			} else {
				newOffset = resBody.NewOffset  // 更新偏移量，继续获取下一页
			}
		}
	}
	return ret, nil  // 返回所有获取的交易数据
}

// Query_ConditionTokenTransactionPURL 使用URL参数查询条件代币交易（当前未实现）
func Query_ConditionTokenTransactionPURL(req *Req_ConditionTokenTransaction) (*Res_ConditionTokenTransaction, error) {
	// 以下代码被注释，展示了如何使用URL参数构建请求
	/*
		u := url.URL{
			Scheme: URL_SCHEME,   // 协议方案
			Host:   URL_HOST,      // 主机地址
			Path:   URL_ConditionTokenTransaction_PATH,  // API路径
			RawQuery: url.Values{  // URL查询参数
				"ChainId":        {fmt.Sprintf("%d", req.ChainId)},  // 链ID
				"To":             {req.To},                           // 接收地址
				"Coin":           {req.Coin},                         // 代币地址
				"StartTimestamp": {req.StartTimestamp},                // 起始时间戳
				"Limit":          {fmt.Sprintf("%d", req.Limit)},     // 限制数量
				"Offset":         {fmt.Sprintf("%d", 0)},            // 偏移量
			}.Encode(),  // 编码查询参数
		}
	*/
	return nil, nil  // 当前返回nil，未实现
}

// Query_TokenTransaction 查询指定区块的代币交易
func Query_TokenTransaction(req *Req_TokenTransaction) (*Res_TokenTransaction, error) {
	// 将请求结构体序列化为JSON
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err  // 序列化失败返回错误
	}
	// 创建HTTP GET请求，将JSON数据放在请求体中
	reqHttp, err := http.NewRequest("GET", URL_TokenTransaction, bytes.NewBuffer(data))
	if err != nil {
		return nil, err  // 创建请求失败返回错误
	}
	reqHttp.Header.Add("Content-Type", "application/json")  // 设置请求头
	client := &http.Client{}  // 创建HTTP客户端
	res, err := client.Do(reqHttp)  // 发送请求
	if err != nil {
		return nil, err  // 请求失败返回错误
	}
	defer res.Body.Close()  // 确保响应体被关闭
	resBody := &Res_TokenTransaction{}  // 创建响应结构体
	// 解析响应JSON
	err = json.NewDecoder(res.Body).Decode(resBody)
	if err != nil {
		return nil, err  // 解析失败返回错误
	}
	return resBody, nil  // 返回解析后的响应
}

// Query_TokenTransactionPURL 使用URL参数查询指定区块的代币交易
func Query_TokenTransactionPURL(req *Req_TokenTransaction) (*Res_TokenTransaction, error) {
	// 构建URL，包含查询参数
	u := url.URL{
		Scheme: URL_SCHEME,   // 协议方案（http）
		Host:   URL_HOST,      // 主机地址
		Path:   URL_TokenTransaction_PATH,  // API路径
		RawQuery: url.Values{  // URL查询参数
			"ChainId": {fmt.Sprintf("%d", req.ChainId)},  // 链ID参数
			"Number":  {fmt.Sprintf("%d", req.Block)},   // 区块号参数
		}.Encode(),  // 编码查询参数
	}
	// 创建HTTP GET请求，使用构建的URL
	reqHttp, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err  // 创建请求失败返回错误
	}
	client := &http.Client{}  // 创建HTTP客户端
	res, err := client.Do(reqHttp)  // 发送请求
	if err != nil {
		return nil, err  // 请求失败返回错误
	}
	defer res.Body.Close()  // 确保响应体被关闭
	resBody := &Res_TokenTransaction{}  // 创建响应结构体
	// 解析响应JSON
	err = json.NewDecoder(res.Body).Decode(resBody)
	if err != nil {
		return nil, err  // 解析失败返回错误
	}
	return resBody, nil  // 返回解析后的响应
}

// TokenTransaction_BatchConfig 批量查询代币交易的配置结构体
type TokenTransaction_BatchConfig struct {
	ChainId    int       // 链ID
	Blocks     []uint64  // 要查询的区块号列表
	EverySleep int       // 处理多少个区块后休眠（用于限流）
	Sleep      time.Duration // 每次休眠的持续时间（用于限流）

	TokenFilter map[string]struct{} // 代币过滤器：只返回涉及这些代币的转账（nil表示不过滤）
}

// Query_TokenTransaction_BlockBatch 批量查询多个区块的代币交易
func Query_TokenTransaction_BlockBatch(config *TokenTransaction_BatchConfig) ([]*model.Transfer, error) {
	ret := make([]*model.Transfer, 0)  // 初始化返回结果切片
	cache := make([]*Res_Transaction, 0)  // 初始化缓存切片
	// 遍历每个区块
	for i, block := range config.Blocks {
		// 创建查询请求
		req := &Req_TokenTransaction{
			ChainId: config.ChainId,  // 设置链ID
			Block:   block,            // 设置区块号
		}
		// 查询该区块的交易
		transfers, err := Query_TokenTransactionPURL(req)
		if err != nil {
			return nil, err  // 查询失败返回错误
		}
		cache = append(cache, transfers.Transactions...)  // 将交易添加到缓存
		// 如果处理了指定数量的区块，进行休眠并处理缓存
		if i > 0 && i%config.EverySleep == 0 {
			time.Sleep(config.Sleep)  // 休眠指定时间（限流）
			// 转换缓存中的交易数据
			cachedTransfers, err := convertConditionTokenTransaction(cache, config.TokenFilter)
			if err != nil {
				return nil, err  // 转换失败返回错误
			}
			ret = append(ret, cachedTransfers...)  // 追加到结果切片
			cache = make([]*Res_Transaction, 0) // 清空缓存
		}
	}
	// 处理缓存中剩余的交易
	if len(cache) > 0 {
		// 转换缓存中的交易数据
		cachedTransfers, err := convertConditionTokenTransaction(cache, config.TokenFilter)
		if err != nil {
			return nil, err  // 转换失败返回错误
		}
		ret = append(ret, cachedTransfers...)  // 追加到结果切片
		cache = make([]*Res_Transaction, 0) // 清空缓存
	}
	return ret, nil  // 返回所有查询到的交易数据
}

// Query_TokenTransaction_BlockBatch_Parallel 并行批量查询多个配置的代币交易
func Query_TokenTransaction_BlockBatch_Parallel(configs []*TokenTransaction_BatchConfig, parallel int) ([]*model.Transfer, error) {
	var mu sync.Mutex  // 互斥锁，用于保护共享数据
	var ret []*model.Transfer  // 共享的结果切片
	// 定义查询函数，处理单个配置
	query := func(i int) error {
		// 查询该配置的交易数据
		thisRet, err := Query_TokenTransaction_BlockBatch(configs[i])
		if err != nil {
			return err  // 查询失败返回错误
		}
		// 加锁保护共享数据
		mu.Lock()
		ret = append(ret, thisRet...)  // 追加到共享结果切片
		mu.Unlock()
		return nil  // 成功返回nil
	}
	eg := errgroup.Group{}  // 创建错误组
	eg.SetLimit(parallel)   // 设置并发限制
	// 遍历所有配置，启动并发查询
	for i := range configs {
		i := i // 捕获循环变量（避免闭包问题）
		eg.Go(func() error {
			return query(i)  // 在goroutine中执行查询
		})
	}
	// 等待所有goroutine完成
	if err := eg.Wait(); err != nil {
		return nil, err  // 如果有错误，返回错误
	}
	return ret, nil  // 返回所有查询到的交易数据
}

// DEBUG_HOOKED 调试开关：如果为true，只处理USDT交易
const DEBUG_HOOKED = true

// convertConditionTokenTransaction 将API返回的交易数据转换为model.Transfer结构
func convertConditionTokenTransaction(rt []*Res_Transaction, tokenFilter map[string]struct{}) ([]*model.Transfer, error) {
	var err error
	transfers := make([]*model.Transfer, 0, len(rt))  // 预分配切片容量
	// 遍历每个交易
	for _, tx := range rt {
		// 如果调试模式开启，只处理USDT交易（TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t是USDT的Tron地址）
		if DEBUG_HOOKED {
			if strings.Compare(tx.Coin, "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t") != 0 {
				continue // 跳过非USDT交易
			}
		}
		var token model.Address  // 声明代币地址变量
		// 判断是否为原生代币
		if strings.Compare(tx.Coin, model.NativeTokenNotation) == 0 {
			// 如果是原生代币，使用原生代币地址
			token = model.NativeTokenAddress
		} else {
			// 否则将十六进制字符串转换为地址
			token = model.HexToAddress(tx.Coin)
		}
		// 如果提供了代币过滤器，检查代币是否在过滤列表中
		if tokenFilter != nil {
			// 如果代币不在过滤列表中，跳过该交易
			if _, ok := tokenFilter[utils.AddrToAddrString(token)]; !ok {
				continue  // 跳过不在过滤列表中的代币
			}
		}
		// 创建Transfer结构体并填充基本字段
		transfer := &model.Transfer{
			Pos:       uint64(tx.Block)<<16 | uint64(tx.Index),  // 位置编码：高48位是区块号，低16位是索引
			Txid:      uint16(tx.Identity),                       // 交易ID
			Type:      uint16(tx.Type),                           // 交易类型
			Timestamp: tx.Timestamp,                              // 时间戳
		}
		transfer.From = model.HexToAddress(tx.From)   // 发送地址
		transfer.To = model.HexToAddress(tx.To)       // 接收地址
		transfer.Token = token                         // 代币地址
		// 解析转账金额（十进制字符串）
		if value, success := big.NewInt(0).SetString(tx.Value, 10); success {
			transfer.Value = (*hexutil.Big)(value)  // 转换成功，赋值
		} else {
			continue  // 解析失败，跳过该交易
		}
		// 解析交易哈希
		if transfer.TxHash, err = common.HexToHash(tx.TxHash); err != nil {
			continue  // 解析失败，跳过该交易
		}
		transfers = append(transfers, transfer)  // 添加到结果切片
	}
	return transfers, nil  // 返回转换后的交易列表
}
