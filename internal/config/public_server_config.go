package config

type PublicServerConfig struct {
	Enable          bool   `json:"enabled"`
	Host        	string `json:"host"`
	Port            int    `json:"port"`
	ShutdownTimeout int    `json:"shutdown_timeout"`
}
