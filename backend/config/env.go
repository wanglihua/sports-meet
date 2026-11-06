package config

import (
	"os"

	"github.com/joho/godotenv"
)

func GetEnv(key string, defaultValue string) string {
	var val = os.Getenv(key)
	if val == "" {
		return defaultValue
	}

	return val
}

func SetEnv(key, value string) error {
	return os.Setenv(key, value)
}

func LoadEnvFile() error {
	appEnv := os.Getenv("SPORT_APP_ENV")
	fileName := ".env"
	if appEnv != "" {
		fileName = ".env." + appEnv
	}

	err := godotenv.Load(fileName)
	if err != nil {
		//  return fmt.Errorf("load env file(%s) failed, err=%w", fileName, err) 这里不返回错误，允许这个 .env 不存在
	}

	return nil
}
