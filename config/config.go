package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type ContractConfig struct {
	ContractAddress string `yaml:"contract_address"`
	StartBlock      uint64 `yaml:"start_block"`
	Topic0          string `yaml:"topic0"`
}

type ChainConfig struct {
	ChainID         string           `yaml:"chain_id"`
	ChainType       string           `yaml:"chain_type"`
	RpcUrl          string           `yaml:"rpc_url"`
	ContractConfigs []ContractConfig `yaml:"contract_configs"`
}

type ScanConfig struct {
	MaxBatch       int           `yaml:"max_batch"`
	ScanInterval   int           `yaml:"scan_interval"`
	MaxConcurrency int           `yaml:"max_concurrency"`
	RetryMax       int           `yaml:"retry_max"`
	RetryDelay     time.Duration `yaml:"retry_delay"`
}

type DatabaseConfig struct {
	Dsn             string        `yaml:"dsn"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type LoggerConfig struct {
	Level string `yaml:"level"`
	Path  string `yaml:"path"`
}

type Config struct {
	Chains   []ChainConfig  `yaml:"chains"`
	Scan     ScanConfig     `yaml:"scan"`
	Database DatabaseConfig `yaml:"database"`
	Logger   LoggerConfig   `yaml:"logger"`
}

var GlobalConfig Config

func LoadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, &GlobalConfig)
}
