package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

// CopyDir 复制整个目录，删除整个目录用 os.RemoveAll()
// 需要保证目标录存在
func CopyDir(srcPath, destPath string) error {

	// 检查源路径
	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		logrus.Error(err)
		return err
	}

	if srcInfo.IsDir() == false {
		return errors.New("源路径不是一个正确的目录！")
	}

	// 检查目标路径
	destInfo, err := os.Stat(destPath)
	if err != nil {
		if os.IsNotExist(err) {
			err = os.MkdirAll(destPath, os.ModePerm)
			if err != nil {
				logrus.Error(err)
				return err
			}
		} else {
			logrus.Error(err)
			return err
		}
	} else {
		if destInfo.IsDir() == false {
			return errors.New("目标路径不是一个正确的目录！")
		}
	}

	// 两路径是否相同
	if strings.TrimSpace(srcPath) == strings.TrimSpace(destPath) {
		return errors.New("源路径与目标路径不能相同！")
	}

	// 复制
	err = filepath.Walk(srcPath, func(path string, f os.FileInfo, err error) error {
		if f == nil {
			logrus.Error(err)
			return err
		}

		// 忽略根目录
		if path == srcPath {
			return nil
		}

		// 新路径，这个实现方式要好点
		relPath, err := filepath.Rel(srcPath, path)
		if err != nil {
			logrus.Error(err)
			return err
		}

		destNewPath := filepath.Join(destPath, relPath)

		if f.IsDir() == false {
			_, err = CopyFile(path, destNewPath)
			if err != nil {
				logrus.Error(err)
				return err
			}
		} else {
			if _, err = os.Stat(destNewPath); os.IsNotExist(err) { // 判断文件文件夹不存在的方法
				err = os.MkdirAll(destNewPath, os.ModePerm)
				if err != nil {
					logrus.Error(err)
					return err
				}
			}
		}

		return nil
	})

	return err
}
