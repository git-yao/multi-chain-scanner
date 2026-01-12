package scanner

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 以太坊事件过滤器
type EthEventFilter struct {
	client     *ethclient.Client
	contract   common.Address
	topic0List []common.Hash // 支持多事件签名过滤
}

// 创建事件过滤器
func NewEthEventFilter(rpcUrl string, contractAddr string, topic0List []string) (*EthEventFilter, error) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		return nil, fmt.Errorf("连接RPC失败: %v", err)
	}

	// 转换topic0字符串为common.Hash
	var topics []common.Hash
	for _, topic0 := range topic0List {
		topics = append(topics, common.HexToHash(topic0))
	}

	return &EthEventFilter{
		client:     client,
		contract:   common.HexToAddress(contractAddr),
		topic0List: topics,
	}, nil
}
