package db

import (
	"multi-chain-scanner/config"
	"multi-chain-scanner/internal/db/model"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	dsn := config.GlobalConfig.Database.Dsn
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	// 自动迁移表
	err = db.AutoMigrate(
		&model.TransferEvent{},
		&model.ScanRecord{},
	)
	if err != nil {
		return err
	}

	// 设置连接池参数（优化资源管控）
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxOpenConns(config.GlobalConfig.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.GlobalConfig.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(config.GlobalConfig.Database.ConnMaxLifetime * time.Second)

	DB = db
	return nil
}

// 检查合约是否有扫描记录
func HasContractScanRecord(chainID, contractAddress string) bool {
	var count int64
	DB.Model(&model.ScanRecord{}).
		Where("chain_id = ? AND contract_address = ?", chainID, contractAddress).
		Count(&count)
	return count > 0
}
