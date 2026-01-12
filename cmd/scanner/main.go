package main

import (
	"context"
	"fmt"
	"multi-chain-scanner/config"
	"multi-chain-scanner/internal/chain"
	"multi-chain-scanner/internal/db"
	"multi-chain-scanner/internal/scanner"
	"multi-chain-scanner/internal/util"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	// 1. 加载配置
	if err := config.LoadConfig("../../config/config.yaml"); err != nil {
		panic(fmt.Sprintf("加载配置失败: %v", err))
	}

	// 2. 初始化日志
	if err := util.InitLogger(); err != nil {
		panic(fmt.Sprintf("初始化日志失败: %v", err))
	}
	defer util.Logger.Sync()

	// 3. 初始化数据库
	if err := db.InitDB(); err != nil {
		util.Logger.Fatal("初始化数据库失败", zap.Error(err))
	}

	// 4. 创建上下文（支持优雅关闭）
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 5. 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		util.Logger.Info("收到关闭信号，正在退出...")
		cancel()
	}()

	// 6. 启动多链扫描任务
	util.Logger.Info("开始启动多链扫描任务")
	wg := &util.WaitGroupWrapper{}
	for _, chainCfg := range config.GlobalConfig.Chains {
		chainID := chainCfg.ChainID
		util.Logger.Info("创建链客户端", zap.String("链ID", chainID))

		// 创建链客户端
		client, err := chain.NewChainClient(chainCfg)
		if err != nil {
			util.Logger.Error("创建链客户端失败", zap.String("链", chainID), zap.Error(err))
			continue
		}

		// 遍历合约配置启动扫描
		for _, contractCfg := range chainCfg.ContractConfigs {
			contractAddr := contractCfg.ContractAddress
			util.Logger.Info("启动合约扫描", zap.String("链", chainID), zap.String("合约", contractAddr))

			wg.Wrap(func() {
				// 检查是否需要初始化扫描
				if !db.HasContractScanRecord(chainID, contractAddr) {
					util.Logger.Info("初始化合约扫描",
						zap.String("链", chainID),
						zap.String("合约", contractAddr),
					)
				}

				// 创建批次扫描器
				batchScanner := scanner.NewBatchScanner(chainCfg, chainID, contractCfg, client)
				// 创建定时扫描器
				periodicScanner := scanner.NewPeriodicScanner(batchScanner, chainID, contractAddr)

				// 启动定时扫描（在单独的goroutine中运行）
				go func() {
					util.Logger.Info("启动定时扫描任务",
						zap.String("链", chainID),
						zap.String("合约", contractAddr))

					if err := periodicScanner.RunPeriodicScan(ctx); err != nil {
						util.Logger.Error("定时扫描失败",
							zap.String("链", chainID),
							zap.String("合约", contractAddr),
							zap.Error(err),
						)
					}
				}()
				// 添加一个信号等待，让goroutine能正常结束
				<-ctx.Done()
			})
		}

	}

	wg.Wait()
	util.Logger.Info("所有扫描任务已退出")
}
