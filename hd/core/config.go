package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func GetTableName() string {
	return GetEnv("TABLE_NAME", "")
}

func GetTableAlias() string {
	return GetEnv("TABLE_ALIAS", "")
}

func GetDomainPkg() string {
	return GetEnv("DOMAIN_PKG", "")
}

func GetExeName() string {
	return GetEnv("EXE_NAME", "")
}

func GetBackendDir() string {
	return GetEnv("BACKEND_DIR", "")
}

func GetFrontendDir() string {
	return GetEnv("FRONTEND_DIR", "")
}

/*

.env.hd

export TABLE_NAME=tbl_agent_user_chat
export TABLE_ALIAS=uc
export DOMAIN_PKG=agent_domain

export EXE_NAME=itrade.exe
export BACKEND_DIR=d:/Projects/cube/backend
export FRONTEND_DIR=d:/Projects/cube/frontend

*/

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
