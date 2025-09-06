package config

import (
	"encoding/json"
	"os"
	"strconv"
)

type Config struct {
	Application  string             `json:"application"`
	PublicServer PublicServerConfig `json:"public_server"`
	WorkerPool   PoolConfig			`json:"pool"`
}

func LoadConfig(configPath string) (*Config, error) {
	bytes, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(bytes, &cfg); err != nil {
		return nil, err
	}

	if workersStr := os.Getenv("WORKERS"); workersStr != "" {
		if workers, err := strconv.Atoi(workersStr); err == nil {
			cfg.WorkerPool.WorkersNum = workers
		}
	}

	if sizeStr := os.Getenv("QUEUE_SIZE"); sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil {
			cfg.WorkerPool.QueueSize = size
		}
	}

	return &cfg, nil
}