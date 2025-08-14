package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort int    `json:"server_port"`
	LogLevel   string `json:"log_level"`
}

var AppConfig *Config

// LoadConfig 加载配置
func LoadConfig() {
	// 尝试加载.env文件（如果存在）
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件，使用默认配置")
	}

	AppConfig = &Config{
		ServerPort: getEnvAsInt("SERVER_PORT", 62570), // 固定端口，禁止修改
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}

	log.Printf("配置加载完成: %+v", AppConfig)
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt 获取环境变量并转换为整数
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetServerAddr 获取服务器地址
func GetServerAddr() string {
	return ":" + strconv.Itoa(AppConfig.ServerPort)
}
