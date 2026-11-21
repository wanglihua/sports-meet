package core

import (
	"os"
	"path/filepath"
)

var appPath string = ""

func GetAppPath() string {
	if appPath == "" {
		exeFile, err := os.Executable()
		if err != nil {
			panic(err)
		}

		exePath := filepath.Dir(exeFile)

		fi, err := os.Lstat(exePath)
		if err != nil {
			panic(err)
		}

		if fi.Mode()&os.ModeSymlink == os.ModeSymlink {
			exePath, err = os.Readlink(exePath)
			if err != nil {
				panic(err)
			}
		}

		if exePath == "." {
			exePath, err = os.Getwd()
			if err != nil {
				panic(err)
			}
		}

		appPath = exePath
	}

	return appPath
}
