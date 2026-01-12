package scanner

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"math/big"
	"multi-chain-scanner/config"
	"multi-chain-scanner/internal/chain"
	"multi-chain-scanner/internal/db"
	"multi-chain-scanner/internal/db/model"
	"multi-chain-scanner/internal/util"
	"time"
)

type BatchScanner struct {
	chainID      string
	contractCfg  config.ContractConfig
	client       chain.ChainClient
	db           *gorm.DB
	maxBatch     int
	semaphore    *util.Semaphore
	stateManager *ScanStateManager
	ethFilter    *EthEventFilter // 仅以太坊系链有效
}

func NewBatchScanner(chainConfig config.ChainConfig, chainID string, contractCfg config.ContractConfig, client chain.ChainClient) *BatchScanner {
	bs := &BatchScanner{
		chainID:      chainID,
		contractCfg:  contractCfg,
		client:       client,
		db:           db.DB,
		maxBatch:     config.GlobalConfig.Scan.MaxBatch,
		semaphore:    util.NewSemaphore(),
		stateManager: NewScanStateManager(), // 初始化状态管理器
	}

	// 以太坊系链初始化事件过滤器
	if chainConfig.ChainType == "ethereum" {
		filter, err := NewEthEventFilter(chainConfig.RpcUrl, contractCfg.ContractAddress, []string{contractCfg.Topic0})
		if err == nil {
			bs.ethFilter = filter
		} else {
			util.Logger.Warn("init eth event filter failed", zap.Error(err))
		}
	}

	return bs
}

// 分批扫描块高区间，优化批量插入+并发控制
func (s *BatchScanner) ScanBatch(ctx context.Context, startBlock, endBlock uint64) error {
	util.Logger.Info("开始批次扫描",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractCfg.ContractAddress),
		zap.Uint64("起始块", startBlock),
		zap.Uint64("结束块", endBlock))

	if startBlock > endBlock {
		util.Logger.Info("批次扫描跳过，起始块大于结束块",
			zap.String("链", s.chainID),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock))
		return nil
	}

	// 计算批次
	totalBlocks := endBlock - startBlock + 1
	batches := (totalBlocks + uint64(s.maxBatch) - 1) / uint64(s.maxBatch)
	util.Logger.Info("批次扫描计算结果",
		zap.String("链", s.chainID),
		zap.Uint64("总块数", totalBlocks),
		zap.Uint64("批次数量", batches),
		zap.Int("批次大小", s.maxBatch))

	wg := &util.WaitGroupWrapper{}
	errChan := make(chan error, batches)

	for i := uint64(0); i < batches; i++ {
		batchStart := startBlock + i*uint64(s.maxBatch)
		batchEnd := batchStart + uint64(s.maxBatch) - 1
		if batchEnd > endBlock {
			batchEnd = endBlock
		}

		util.Logger.Info("开始处理批次",
			zap.String("链", s.chainID),
			zap.String("合约", s.contractCfg.ContractAddress),
			zap.Uint64("批次索引", i),
			zap.Uint64("批次起始", batchStart),
			zap.Uint64("批次结束", batchEnd))

		wg.Wrap(func() {
			if err := s.semaphore.Acquire(ctx); err != nil {
				util.Logger.Error("获取信号量失败", zap.Error(err))
				errChan <- err
				return
			}
			defer s.semaphore.Release()

			// 1. 创建扫描记录
			record := &model.ScanRecord{
				ChainID:         s.chainID,
				ContractAddress: s.contractCfg.ContractAddress,
				StartBlock:      batchStart,
				EndBlock:        batchEnd,
				Status:          "running",
			}
			if err := s.db.Create(record).Error; err != nil {
				util.Logger.Error("创建扫描记录失败",
					zap.String("链", s.chainID),
					zap.String("合约", s.contractCfg.ContractAddress),
					zap.Uint64("批次起始", batchStart),
					zap.Uint64("批次结束", batchEnd),
					zap.Error(err))
				errChan <- fmt.Errorf("创建扫描记录失败: %v", err)
				return
			}
			util.Logger.Info("扫描记录创建成功",
				zap.String("链", s.chainID),
				zap.String("合约", s.contractCfg.ContractAddress),
				zap.Uint64("批次起始", batchStart),
				zap.Uint64("批次结束", batchEnd))

			// 2. 获取合约事件
			events, err := s.client.GetContractEvents(ctx, s.contractCfg.ContractAddress, s.contractCfg.Topic0, batchStart, batchEnd)
			if err != nil {
				record.Status = "failed"
				record.ErrorMsg = err.Error()
				s.db.Save(record)
				util.Logger.Error("获取事件失败",
					zap.String("链", s.chainID),
					zap.String("合约", s.contractCfg.ContractAddress),
					zap.Uint64("批次起始", batchStart),
					zap.Uint64("批次结束", batchEnd),
					zap.Error(err))
				errChan <- fmt.Errorf("获取事件失败: %v", err)
				return
			}

			// 3. 解析事件并批量插入数据库
			transferEvents := s.parseEvents(events)
			util.Logger.Info("事件解析完成",
				zap.String("链", s.chainID),
				zap.String("合约", s.contractCfg.ContractAddress),
				zap.Uint64("批次起始", batchStart),
				zap.Uint64("批次结束", batchEnd),
				zap.Int("解析事件数量", len(transferEvents)))

			if err := model.BatchCreate(s.db, transferEvents); err != nil {
				record.Status = "failed"
				record.ErrorMsg = err.Error()
				s.db.Save(record)
				util.Logger.Error("批量创建事件失败",
					zap.String("链", s.chainID),
					zap.String("合约", s.contractCfg.ContractAddress),
					zap.Uint64("批次起始", batchStart),
					zap.Uint64("批次结束", batchEnd),
					zap.Error(err))
				errChan <- fmt.Errorf("批量创建事件失败: %v", err)
				return
			}

			// 4. 更新扫描记录状态
			record.Status = "success"
			s.db.Save(record)
			util.Logger.Info("批次扫描成功",
				zap.String("链", s.chainID),
				zap.String("合约", s.contractCfg.ContractAddress),
				zap.Uint64("批次起始", batchStart),
				zap.Uint64("批次结束", batchEnd),
				zap.Int("事件数量", len(transferEvents)))

			// 在批次处理完成后添加延迟，避免请求过于频繁
			time.Sleep(300 * time.Millisecond)
		})
	}

	wg.Wait()
	close(errChan)

	// 收集错误
	var finalErr error
	for err := range errChan {
		if err != nil {
			util.Logger.Error("批次扫描错误", zap.Error(err))
			finalErr = fmt.Errorf("批次扫描有错误: %v", err)
		}
	}

	if finalErr == nil {
		util.Logger.Info("批次扫描完成成功",
			zap.String("链", s.chainID),
			zap.String("合约", s.contractCfg.ContractAddress),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock))
	} else {
		util.Logger.Error("批次扫描完成但有错误",
			zap.String("链", s.chainID),
			zap.String("合约", s.contractCfg.ContractAddress),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", endBlock),
			zap.Error(finalErr))
	}

	return finalErr
}

// 解析多链事件为统一的TransferEvent模型
func (s *BatchScanner) parseEvents(events []interface{}) []model.TransferEvent {
	var transferEvents []model.TransferEvent
	for _, event := range events {
		switch e := event.(type) {
		// ETH/BSC事件解析
		case types.Log:
			transferEvents = append(transferEvents, model.TransferEvent{
				ChainID:         s.chainID,
				ContractAddress: s.contractCfg.ContractAddress,
				From:            common.BytesToAddress(e.Topics[1].Bytes()).Hex(),
				To:              common.BytesToAddress(e.Topics[2].Bytes()).Hex(),
				Value:           new(big.Int).SetBytes(e.Data).String(), // 正确转换为实际值
				TxHash:          e.TxHash.Hex(),
				BlockNumber:     e.BlockNumber,
				BlockTime:       0, // 可通过RPC获取块时间补充,
			})
		// Solana事件解析
		case chain.SolTransferEvent:
			transferEvents = append(transferEvents, model.TransferEvent{
				ChainID:         s.chainID,
				ContractAddress: s.contractCfg.ContractAddress,
				From:            e.From,
				To:              e.To,
				Value:           e.Value,
				TxHash:          e.TxHash,
				BlockNumber:     e.Slot,
				BlockTime:       0,
			})
		}
	}
	return transferEvents
}

// 断点续扫（从数据库最大块高到最新块高）
func (s *BatchScanner) ResumeScan(ctx context.Context) error {
	util.Logger.Info("开始断点续扫",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractCfg.ContractAddress))

	latestBlock, err := s.client.GetLatestBlockNumber(ctx)
	if err != nil {
		util.Logger.Error("获取最新块号失败", zap.Error(err))
		return err
	}
	// 使用状态管理器获取最大已扫块高
	currentMaxBlock := s.stateManager.GetMaxScannedBlock(s.chainID, s.contractCfg.ContractAddress)
	util.Logger.Info("断点续扫信息",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractCfg.ContractAddress),
		zap.Uint64("最新块", latestBlock),
		zap.Uint64("当前最大块", currentMaxBlock))

	if currentMaxBlock == 0 {
		startBlock := latestBlock - 50
		util.Logger.Info("开始初始化扫描",
			zap.String("链", s.chainID),
			zap.String("合约", s.contractCfg.ContractAddress),
			zap.Uint64("起始块", startBlock),
			zap.Uint64("结束块", latestBlock))
		return s.ScanBatch(ctx, startBlock, latestBlock)
	}
	// 打印扫描进度
	s.stateManager.GetScanProgress(s.chainID, s.contractCfg.ContractAddress, latestBlock)
	util.Logger.Info("开始增量扫描",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractCfg.ContractAddress),
		zap.Uint64("起始块", currentMaxBlock+1),
		zap.Uint64("结束块", latestBlock))
	return s.ScanBatch(ctx, currentMaxBlock+1, latestBlock)
}
