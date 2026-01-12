package model

import (
	"time"

	"gorm.io/gorm"
)

// 扫描记录模型
type ScanRecord struct {
	ID uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	// 记录ID
	ChainID string `gorm:"size:50;index:idx_chain_contract" json:"chain_id"`
	// 区块链ID
	ContractAddress string `gorm:"size:50;index:idx_chain_contract" json:"contract_address"`
	// 合约地址
	StartBlock uint64 `gorm:"index:idx_start_block" json:"start_block"`
	// 起始区块
	EndBlock uint64 `gorm:"index:idx_end_block" json:"end_block"`
	// 结束区块
	Status string `gorm:"size:20;index:idx_status" json:"status"`
	// 扫描状态: success/failed/running
	ErrorMsg string `gorm:"size:500" json:"error_msg"`
	// 错误信息
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	// 创建时间
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	// 更新时间
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	// 软删除时间
}
