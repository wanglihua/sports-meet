package config

const AppModeEnv = "APP_MODE"

var applicationMode = ""

// AppMode 如果用环境变量 APP_MODE 存在，就以坏境变量为准，
// 如果环境变量不存在，就以 appMode 为准
func AppMode() string {
	if applicationMode == "" {
		applicationMode = GetEnv(AppModeEnv, appMode)
	}

	return applicationMode
}

func AppRelease() bool {
	if AppMode() == "release" {
		return true
	}

	return false
}

func AppTest() bool {
	if AppMode() == "test" {
		return true
	}

	return false
}

func AppVersion() string {
	return appVersion
}
