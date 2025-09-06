package config



type PoolConfig struct {
	WorkersNum int	`json:"num_workers"`
	QueueSize  int	`json:"queue_size"`
	BaseDelay  int	`json:"base_delay"`
	MaxDelay   int	`json:"max_delay"`
}