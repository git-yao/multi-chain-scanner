package model

import (
	"gorm.io/gorm/clause"
	"time"

	"gorm.io/gorm"
)

// 转账事件模型
type TransferEvent struct {
	ID uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	// 主键ID，自增
	ChainID string `gorm:"size:50;index:idx_chain_contract" json:"chain_id"`
	// 链ID，用于索引
	ContractAddress string `gorm:"size:50;index:idx_chain_contract" json:"contract_address"`
	// 合约地址，用于索引
	From string `gorm:"size:42" json:"from"`
	// 转出地址
	To string `gorm:"size:42" json:"to"`
	// 转入地址
	Value string `gorm:"size:100" json:"value"`
	// 转账金额（字符串存储大数）
	TxHash string `gorm:"size:66;uniqueIndex:idx_tx_hash" json:"tx_hash"`
	// 交易哈希，唯一索引防止重复
	BlockNumber uint64 `gorm:"index:idx_block_number" json:"block_number"`
	// 区块高度，用于索引
	BlockTime uint64 `gorm:"index:idx_block_time" json:"block_time"`
	// 区块时间戳，用于索引
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	// 创建时间，自动创建
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	// 更新时间，自动更新
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	// 软删除时间戳
}

// 批量插入事件，支持幂等更新
func BatchCreate(db *gorm.DB, events []TransferEvent) error {
	// 检查输入事件数组是否为空
	if len(events) == 0 {
		return nil
	}
	// 使用 GORM 的 OnConflict 处理重复插入情况
	return db.Clauses(clause.OnConflict{
		// 指定冲突检测的列（基于 tx_hash 唯一索引）
		Columns: []clause.Column{{Name: "tx_hash"}},
		// 当发生冲突时，更新 updated_at 字段为当前时间
		DoUpdates: clause.Assignments(map[string]interface{}{"updated_at": time.Now()}),
	}).CreateInBatches(events, 100).Error
}
