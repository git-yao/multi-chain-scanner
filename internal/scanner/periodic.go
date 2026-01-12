package scanner

import (
	"context"
	"multi-chain-scanner/config"
	"multi-chain-scanner/internal/util"
	"time"

	"go.uber.org/zap"
)

// 定时扫描器
type PeriodicScanner struct {
	// 批量扫描器
	batchScanner *BatchScanner
	// 扫描间隔
	interval time.Duration
	// 链ID
	chainID string
	// 合约地址
	contractAddr string
}

// 根据配置创建定时扫描器实例,从全局配置中获取扫描间隔时间,将必要的参数注入到结构体中
func NewPeriodicScanner(batchScanner *BatchScanner, chainID, contractAddr string) *PeriodicScanner {
	interval := time.Duration(config.GlobalConfig.Scan.ScanInterval) * time.Second
	return &PeriodicScanner{
		batchScanner: batchScanner,
		interval:     interval,
		chainID:      chainID,
		contractAddr: contractAddr,
	}
}

// 启动定时扫描任务，接收上下文参数，返回错误信息
func (s *PeriodicScanner) RunPeriodicScan(ctx context.Context) error {
	util.Logger.Info("开始定时扫描",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractAddr))

	// 创建定时器,使用预设的间隔时间创建定时器
	ticker := time.NewTicker(s.interval)

	//  defer 关闭定时器,使用defer确保定时器在函数退出时被正确关闭
	defer ticker.Stop()

	// 启动后立即执行一次扫描任务
	util.Logger.Info("执行初始化扫描",
		zap.String("链", s.chainID),
		zap.String("合约", s.contractAddr))
	if err := s.batchScanner.ResumeScan(ctx); err != nil {
		util.Logger.Error("初始化扫描失败",
			zap.String("链", s.chainID),
			zap.String("合约", s.contractAddr),
			zap.Error(err),
		)
	}

	for {
		select {
		//检测到上下文被取消时，记录日志并返回错误
		//实现优雅关闭机制
		case <-ctx.Done():
			util.Logger.Info("收到上下文完成信号，关闭定时扫描器",
				zap.String("链", s.chainID),
				zap.String("合约", s.contractAddr))
			return ctx.Err()
		case <-ticker.C:
			startTime := time.Now()
			util.Logger.Info("执行定时扫描开始",
				zap.String("链", s.chainID),
				zap.String("合约", s.contractAddr),
				zap.Time("开始时间", startTime))

			if err := s.batchScanner.ResumeScan(ctx); err != nil {
				util.Logger.Error("定时扫描失败",
					zap.String("链", s.chainID),
					zap.String("合约", s.contractAddr),
					zap.Error(err),
				)
			} else {
				util.Logger.Info("定时扫描成功",
					zap.String("链", s.chainID),
					zap.String("合约", s.contractAddr),
					zap.Duration("执行耗时", time.Since(startTime)))
			}
		}
	}
}
