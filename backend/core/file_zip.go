package core

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// Zip src 文件或者目录，dest 目标 zip 文件
func Zip(src string, dest string) error {
	errs := func(src string, dest string) (errs []error) {
		destFile, err := os.Create(dest)
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return errs
		}

		defer func() {
			err := destFile.Close()
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
			}
		}()

		archive := zip.NewWriter(destFile)

		defer func() {
			err := archive.Close()
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
			}
		}()

		srcFileInfo, err := os.Stat(src)
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return errs
		}

		var basePath = src
		if srcFileInfo.IsDir() == false {
			basePath = filepath.Dir(src) // 获取文件所在目录
		}

		var walkFunc = func(path string, info os.FileInfo, err error) (errs []error) {
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
				return errs
			}

			header, err := zip.FileInfoHeader(info)
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
				return errs
			}

			header.Name, err = filepath.Rel(basePath, path)
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
				return errs
			}

			if info.IsDir() == true {
				header.Name += "/"
			} else {
				header.Method = zip.Deflate
			}

			writer, err := archive.CreateHeader(header)
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
				return errs
			}

			if info.IsDir() == false {
				file, err := os.Open(path)
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}

				defer func() {
					err := file.Close()
					errs = append(errs, err)
				}()

				_, err = io.Copy(writer, file)
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}
			}

			return errs
		}

		err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
			errs := walkFunc(path, info, err)
			return errors.Join(errs...)
		})

		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
		}

		return errs
	}(src, dest)

	return errors.Join(errs...)
}

func Unzip(srcZip string, destDir string) error {
	errs := func(srcZip string, destDir string) (errs []error) {
		zipReader, err := zip.OpenReader(srcZip)
		if err != nil {
			logrus.Error(err)
			errs = append(errs, err)
			return errs
		}

		defer func() {
			err := zipReader.Close()
			if err != nil {
				logrus.Error(err)
				errs = append(errs, err)
			}
		}()

		for _, file := range zipReader.File {

			var decodeFileName = file.Name
			if file.Flags == 0 { // //如果标致位是0  则是默认的本地编码   默认为gbk
				fileNameBytes := bytes.NewReader([]byte(file.Name))
				decodeReader := transform.NewReader(fileNameBytes, simplifiedchinese.GBK.NewDecoder())
				content, err := io.ReadAll(decodeReader)
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}

				decodeFileName = string(content)
			} else { // 如果标志为是 1 << 11也就是 2048  则是utf-8编码
				decodeFileName = file.Name
			}

			fullFilePath := filepath.Join(destDir, decodeFileName)
			if file.FileInfo().IsDir() == true {
				err = os.MkdirAll(fullFilePath, os.ModePerm)
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}
			} else {
				err = os.MkdirAll(filepath.Dir(fullFilePath), os.ModePerm)
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}

				inFile, err := file.Open()
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}

				outFile, err := os.OpenFile(fullFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
				if err != nil {
					logrus.Error(err)
					errs = append(errs, err)
					return errs
				}

				_, errCopy := io.Copy(outFile, inFile)

				errCloseInFile := inFile.Close()
				errCloseOutFile := outFile.Close()

				if errCopy != nil {
					errs = append(errs, errCopy)
					return errs
				}

				if errCloseInFile != nil {
					errs = append(errs, errCloseInFile)
					return errs
				}

				if errCloseOutFile != nil {
					errs = append(errs, errCloseOutFile)
					return errs
				}
			}
		}

		return errs
	}(srcZip, destDir)

	return errors.Join(errs...)
}
