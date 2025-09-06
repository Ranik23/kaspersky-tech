package pool

import "time"

type PoolConfig struct {
	WorkersNum 	int
	QueueSize 	int
	BaseDelay 	time.Duration
	MaxDelay 	time.Duration
}