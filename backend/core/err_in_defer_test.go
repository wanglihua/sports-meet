package core

import (
	"errors"
	"fmt"
	"testing"
)

func TestError(t *testing.T) {
	var err = process1()
	fmt.Println("error in process1:")
	fmt.Println(err)

	fmt.Println("error in process2:")
	err = process2()
	fmt.Println(err)
}

func process1() error {
	// 用这个办法，还是无法返回 defer 中的 error
	var errs = make([]error, 0)

	defer func() {
		errs = append(errs, fmt.Errorf("err in defer"))
	}()

	errs = append(errs, fmt.Errorf("err in normal"))

	return errors.Join(errs...)
}

func process2() error {
	// 只有 errs 放在命名的返回值中，才可以返回 defer 中的 error
	var errs = func() (errs []error) {
		defer func() {
			errs = append(errs, fmt.Errorf("err in defer"))
		}()

		errs = append(errs, fmt.Errorf("err in normal"))

		return errs
	}()

	return errors.Join(errs...)
}
