package util

import (
	"context"
	"go.uber.org/zap"
	"multi-chain-scanner/config"
	"sync"
)

// 信号量结构体，控制并发数
type Semaphore struct {
	sem chan struct{}
}

// 创建信号量
func NewSemaphore() *Semaphore {
	// 降低并发数以减少RPC压力，从配置中获取或使用默认值
	maxConcurrency := config.GlobalConfig.Scan.MaxConcurrency
	if maxConcurrency > 3 { // 限制最大并发数
		maxConcurrency = 3
	}
	return &Semaphore{
		sem: make(chan struct{}, maxConcurrency),
	}
}

// 获取信号量
func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// 释放信号量
func (s *Semaphore) Release() {
	<-s.sem
}

// goroutine panic 恢复函数
func RecoverGoroutine(name string) {
	if r := recover(); r != nil {
		Logger.Error("goroutine panic", zap.String("name", name), zap.Any("error", r))
	}
}

// 带panic恢复的WaitGroup封装
type WaitGroupWrapper struct {
	wg sync.WaitGroup
}

func (w *WaitGroupWrapper) Wrap(f func()) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		defer RecoverGoroutine("wait_group_wrapper")
		f()
	}()
}

func (w *WaitGroupWrapper) Wait() {
	w.wg.Wait()
}
