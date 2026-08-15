package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	Dispatch    DispatchConfig
	LoadBalance LoadBalanceConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type RedisConfig struct {
	Host string
	Port string
}

type DispatchConfig struct {
	DispatchInterval   int
	DefaultRiderSpeed  float64
	DefaultMaxCapacity int
	MaxAssignFailures  int
}

type LoadBalanceConfig struct {
	ScanInterval      int
	OverloadThreshold float64
	WarningThreshold  float64
	IdleThreshold     float64
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "dispatch"),
			Password: getEnv("DB_PASSWORD", "dispatch123"),
			DBName:   getEnv("DB_NAME", "dispatch_db"),
		},
		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "localhost"),
			Port: getEnv("REDIS_PORT", "6379"),
		},
		Dispatch: DispatchConfig{
			DispatchInterval:   getEnvInt("DISPATCH_INTERVAL", 10),
			DefaultRiderSpeed:   float64(getEnvInt("DEFAULT_RIDER_SPEED", 15)),
			DefaultMaxCapacity: getEnvInt("DEFAULT_MAX_CAPACITY", 5),
			MaxAssignFailures:  getEnvInt("MAX_ASSIGN_FAILURES", 3),
		},
		LoadBalance: LoadBalanceConfig{
			ScanInterval:      getEnvInt("LB_SCAN_INTERVAL", 30),
			OverloadThreshold: getEnvFloat("LB_OVERLOAD_THRESHOLD", 2.0),
			WarningThreshold:  getEnvFloat("LB_WARNING_THRESHOLD", 1.5),
			IdleThreshold:     getEnvFloat("LB_IDLE_THRESHOLD", 0.3),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value, exists := os.LookupEnv(key); exists {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}
