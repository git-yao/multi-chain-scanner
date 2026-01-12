package chain

import (
	"context"
	"fmt"
	"math/big"
	"multi-chain-scanner/internal/util"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"
)

type EthClient struct {
	client *ethclient.Client
	rpcUrl string
}

// 创建EthClient实例
func newEthClient(rpcUrl string) (*EthClient, error) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		return nil, err
	}
	return &EthClient{client: client, rpcUrl: rpcUrl}, nil
}

// 封装eth_getLogs获取ERC20 Transfer事件，带重试
func (c *EthClient) GetContractEvents(ctx context.Context, contractAddr string, topic0 string, startBlock, endBlock uint64) ([]interface{}, error) {
	util.Logger.Info("开始以太坊合约事件查询",
		zap.String("rpc", c.rpcUrl),
		zap.String("合约地址", contractAddr),
		zap.Uint64("起始块", startBlock),
		zap.Uint64("结束块", endBlock))

	var logs []types.Log
	err := util.RetryWithContext(ctx, func() error {
		// 添加请求延迟，避免限流
		time.Sleep(300 * time.Millisecond)
		contract := common.HexToAddress(contractAddr)
		query := ethereum.FilterQuery{
			Addresses: []common.Address{contract},
			FromBlock: big.NewInt(int64(startBlock)),
			ToBlock:   big.NewInt(int64(endBlock)),
			Topics: [][]common.Hash{
				{common.HexToHash(topic0)}, // Transfer事件签名
			},
		}

		res, err := c.client.FilterLogs(ctx, query)
		if err != nil {
			// 检查错误类型，如果是限流错误增加延迟
			if strings.Contains(err.Error(), "limit exceeded") ||
				strings.Contains(err.Error(), "query returned more than") {
				util.Logger.Warn("RPC 限制超出，增加延迟", zap.String("rpc", c.rpcUrl), zap.Error(err))
				time.Sleep(1000 * time.Millisecond) // 增加延迟
			} else {
				util.Logger.Warn("过滤日志重试", zap.String("rpc", c.rpcUrl), zap.Error(err))
			}
			return err
		}
		logs = res
		util.Logger.Info("以太坊合约事件查询成功",
			zap.String("rpc", c.rpcUrl),
			zap.String("合约地址", contractAddr),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock),
			zap.Int("事件数量", len(res)))
		return nil
	})
	if err != nil {
		util.Logger.Error("以太坊合约事件查询重试后仍然失败",
			zap.String("rpc", c.rpcUrl),
			zap.String("合约地址", contractAddr),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock),
			zap.Error(err))
		return nil, fmt.Errorf("过滤日志重试后失败: %v", err)
	}

	// 转换为通用接口返回
	var events []interface{}
	for _, log := range logs {
		events = append(events, log)
	}
	return events, nil
}

// 获取最新块号，带重试
func (c *EthClient) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	util.Logger.Info("开始获取最新块号", zap.String("rpc", c.rpcUrl))

	var num uint64
	//3.如果失败使用重试机制执行获取最新块号的操作
	err := util.RetryWithContext(ctx, func() error {
		//1.调用以太坊客户端的HeaderByNumber方法，nil表示获取最新区块
		header, err := c.client.HeaderByNumber(ctx, nil)
		//2.当获取区块头失败时执行,将错误返回给重试机制
		if err != nil {
			util.Logger.Warn("获取最新块重试", zap.String("rpc", c.rpcUrl), zap.Error(err))
			return err
		}
		//3.如果成功，则将块号保存到num变量中
		num = header.Number.Uint64()
		util.Logger.Info("获取最新块成功", zap.String("rpc", c.rpcUrl), zap.Uint64("块号", num))
		return nil
	})
	if err != nil {
		util.Logger.Error("获取最新块重试后失败", zap.String("rpc", c.rpcUrl), zap.Error(err))
		return 0, fmt.Errorf("获取最新块重试后失败: %v", err)
	}
	return num, nil
}
