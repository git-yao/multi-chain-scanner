package chain

import (
	"context"
	"fmt"
	"multi-chain-scanner/internal/util"
	"strconv"
	"strings"
	"time"

	"github.com/blocto/solana-go-sdk/client"
	_ "github.com/blocto/solana-go-sdk/common"
	_ "github.com/blocto/solana-go-sdk/types"
	"go.uber.org/zap"
)

// Solana Transfer事件解析结构体
type SolTransferEvent struct {
	From   string // 转账发起方地址
	To     string // 转账接收方地址
	Value  string // 转账金额（字符串形式）
	TxHash string // 交易哈希
	Slot   uint64 // Solana的slot对应ETH的block number
}

type SolClient struct {
	client *client.Client // Solana SDK 客户端实例
	rpcUrl string         // RPC 服务地址
}

// 客户端创建函数
func newSolClient(rpcUrl string) (*SolClient, error) {
	c := client.NewClient(rpcUrl)                     //创建新的 Solana 客户端实例
	return &SolClient{client: c, rpcUrl: rpcUrl}, nil //使用指定的 RPC URL 初始化客户端
}

// Solana事件解析实现，通过getSignaturesForAddress + getTransaction
func (c *SolClient) GetContractEvents(ctx context.Context, contractAddr string, topic0 string, startBlock, endBlock uint64) ([]interface{}, error) {
	util.Logger.Info("开始Solana合约事件查询",
		zap.String("rpc", c.rpcUrl),
		zap.String("合约地址", contractAddr),
		zap.Uint64("起始块", startBlock),
		zap.Uint64("结束块", endBlock))

	var events []interface{} // 存储解析到的事件
	// 使用RetryWithContext进行重试
	err := util.RetryWithContext(ctx, func() error {
		// 添加请求延迟
		time.Sleep(300 * time.Millisecond)

		// 1. 获取合约地址的交易签名
		signatures, err := c.client.GetSignaturesForAddress(
			ctx,
			contractAddr,
		)
		if err != nil {
			// 检查是否是限流错误
			if strings.Contains(err.Error(), "Too many requests") {
				util.Logger.Warn("Solana RPC 限流", zap.String("rpc", c.rpcUrl), zap.Error(err))
				time.Sleep(1500 * time.Millisecond) // 限流时增加延迟
			} else {
				util.Logger.Warn("获取签名重试", zap.String("rpc", c.rpcUrl), zap.Error(err))
			}
			return err
		}

		util.Logger.Info("获取签名成功", zap.String("rpc", c.rpcUrl), zap.String("合约地址", contractAddr), zap.Int("签名数量", len(signatures)))

		// 2. 遍历签名获取交易详情，解析Transfer事件
		for i, sig := range signatures {
			// 添加请求延迟，避免限流 - 每处理几个交易后暂停
			if i > 0 && i%3 == 0 {
				time.Sleep(300 * time.Millisecond)
			}

			// 过滤slot范围
			if sig.Slot < startBlock || sig.Slot > endBlock {
				continue
			}

			tx, err := c.client.GetTransaction(ctx, sig.Signature)
			if err != nil {
				// 检查是否是限流错误
				if strings.Contains(err.Error(), "Too many requests") {
					util.Logger.Warn("Solana 交易 RPC 限流", zap.String("交易签名", sig.Signature), zap.Error(err))
					time.Sleep(1500 * time.Millisecond) // 限流时增加延迟
				} else {
					util.Logger.Warn("获取交易重试", zap.String("交易签名", sig.Signature), zap.Error(err))
				}
				return err
			}

			// 解析ERC20 Transfer事件（以USDT为例）
			for _, instr := range tx.Transaction.Message.Instructions {
				if len(instr.Data) < 1 {
					continue
				}
				// Solana USDT Transfer指令data首字节为0x03
				if instr.Data[0] == 0x03 {
					// 从账户索引获取实际的账户公钥
					var from, to string
					if len(instr.Accounts) > 0 {
						from = tx.Transaction.Message.Accounts[instr.Accounts[0]].ToBase58()
					}
					if len(instr.Accounts) > 1 {
						to = tx.Transaction.Message.Accounts[instr.Accounts[1]].ToBase58()
					}
					value := strconv.FormatUint(uint64(instr.Data[1]), 10)

					events = append(events, SolTransferEvent{
						From:   from,
						To:     to,
						Value:  value,
						TxHash: sig.Signature,
						Slot:   sig.Slot,
					})
				}
			}
		}
		util.Logger.Info("Solana合约事件查询成功",
			zap.String("rpc", c.rpcUrl),
			zap.String("合约地址", contractAddr),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock),
			zap.Int("事件数量", len(events)))
		return nil
	})
	if err != nil {
		util.Logger.Error("Solana合约事件查询重试后失败",
			zap.String("rpc", c.rpcUrl),
			zap.String("合约地址", contractAddr),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock),
			zap.Error(err))
		return nil, fmt.Errorf("Solana获取事件重试后失败: %v", err)
	}
	return events, nil
}

// 获取最新slot
func (c *SolClient) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	util.Logger.Info("开始获取最新slot", zap.String("rpc", c.rpcUrl))

	var slot uint64
	err := util.RetryWithContext(ctx, func() error {
		res, err := c.client.GetSlot(ctx)
		if err != nil {
			util.Logger.Warn("获取slot重试", zap.String("rpc", c.rpcUrl), zap.Error(err))
			return err
		}
		slot = res
		util.Logger.Info("获取最新slot成功", zap.String("rpc", c.rpcUrl), zap.Uint64("slot", slot))
		return nil
	})
	if err != nil {
		util.Logger.Error("获取最新slot重试后失败", zap.String("rpc", c.rpcUrl), zap.Error(err))
		return 0, fmt.Errorf("Solana获取最新slot重试后失败: %v", err)
	}
	return slot, nil
}
