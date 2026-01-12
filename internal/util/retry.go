package util

import (
	"context"
	"multi-chain-scanner/config"
	"time"

	"github.com/avast/retry-go/v4"
)

// 带上下文的重试函数
func RetryWithContext(ctx context.Context, f func() error) error {
	cfg := config.GlobalConfig.Scan
	return retry.Do(
		f,
		retry.Attempts(uint(cfg.RetryMax)),
		retry.Delay(cfg.RetryDelay*time.Second),
		retry.DelayType(retry.FixedDelay),
		retry.Context(ctx),
	)
}
