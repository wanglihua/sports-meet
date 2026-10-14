package core

import (
	"errors"
	"io"
	"os"

	"github.com/sirupsen/logrus"
)

func CopyFile(src, dest string) (written int64, err error) {
	written, errs := func(src, dest string) (written int64, errs []error) {
		srcFile, err := os.Open(src)
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return 0, errs
		}

		defer func() {
			err := srcFile.Close()
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
			}
		}()

		//获取源文件的权限
		fi, err := srcFile.Stat()
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return 0, errs
		}

		perm := fi.Mode()

		// destFile, err := os.Create(dest)  // 不复制源文件的所有权限
		destFile, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_TRUNC, perm) // 复制源文件的所有权限
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return 0, errs
		}

		defer func() {
			err = destFile.Close()
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
			}
		}()

		written, err = io.Copy(destFile, srcFile)
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
		}

		return written, errs
	}(src, dest)

	return written, errors.Join(errs...)
}
