package chain

import (
	"context"
	"fmt"
	"go.uber.org/zap"
	"multi-chain-scanner/config"
	"multi-chain-scanner/internal/util"
)

// 链客户端接口
type ChainClient interface {
	// GetContractEvents 获取合约事件
	GetContractEvents(ctx context.Context, contractAddr string, topic0 string, startBlock, endBlock uint64) ([]interface{}, error)
	// GetLatestBlockNumber 获取最新块高
	GetLatestBlockNumber(ctx context.Context) (uint64, error)
}

// 根据链类型创建客户端
func NewChainClient(chainCfg config.ChainConfig) (ChainClient, error) {
	util.Logger.Info("创建链客户端",
		zap.String("链ID", chainCfg.ChainID),
		zap.String("链类型", chainCfg.ChainType),
		zap.String("RPC_URL", chainCfg.RpcUrl))

	switch chainCfg.ChainType {
	case "ethereum":
		client, err := newEthClient(chainCfg.RpcUrl)
		if err != nil {
			util.Logger.Error("创建以太坊客户端失败", zap.Error(err))
			return nil, err
		}
		util.Logger.Info("以太坊客户端创建成功", zap.String("链ID", chainCfg.ChainID))
		return client, nil
	case "solana":
		client, err := newSolClient(chainCfg.RpcUrl)
		if err != nil {
			util.Logger.Error("创建Solana客户端失败", zap.Error(err))
			return nil, err
		}
		util.Logger.Info("Solana客户端创建成功", zap.String("链ID", chainCfg.ChainID))
		return client, nil
	default:
		err := fmt.Errorf("不支持的链类型: %s", chainCfg.ChainType)
		util.Logger.Error("不支持的链类型", zap.Error(err))
		return nil, err
	}
}
