package gen

import (
	"fmt"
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

func LoadEnvFile() error {
	fileName := ".env.hd"
	err := godotenv.Load(fileName)
	if err != nil {
		return fmt.Errorf("load env file %s failed, err=%w", fileName, err)
	}

	return nil
}
