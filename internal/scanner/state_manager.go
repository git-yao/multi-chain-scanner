package scanner

import (
	"fmt"
	"multi-chain-scanner/internal/db"
	"multi-chain-scanner/internal/db/model"
	"multi-chain-scanner/internal/util"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 扫描状态管理器
type ScanStateManager struct {
	db *gorm.DB
}

// 创建状态管理器
func NewScanStateManager() *ScanStateManager {
	return &ScanStateManager{
		db: db.DB,
	}
}

// 获取合约已扫描的最大块高（断点续扫核心）
func (m *ScanStateManager) GetMaxScannedBlock(chainID, contractAddr string) uint64 {
	var maxBlock *uint64 // 使用指针类型接收可能为 NULL 的值
	err := m.db.Model(&model.TransferEvent{}).
		Where("chain_id = ? AND contract_address = ?", chainID, contractAddr).
		Select("MAX(block_number)").
		Scan(&maxBlock).Error

	if err != nil || maxBlock == nil {
		return 0
	}
	return *maxBlock
}

// 获取合约扫描进度（已扫块高/最新块高）
func (m *ScanStateManager) GetScanProgress(chainID, contractAddr string, latestBlock uint64) (float64, error) {
	maxScanned := m.GetMaxScannedBlock(chainID, contractAddr)
	if latestBlock == 0 {
		return 0, fmt.Errorf("最新块为零")
	}
	progress := float64(maxScanned) / float64(latestBlock) * 100
	util.Logger.Info("扫描进度",
		zap.String("链", chainID),
		zap.String("合约", contractAddr),
		zap.Uint64("已扫描", maxScanned),
		zap.Uint64("最新", latestBlock),
		zap.Float64("进度(%)", progress),
	)
	return progress, nil
}
