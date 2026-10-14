package core

import (
	"errors"
	"fmt"
	"testing"
)

func TestDeferFuncError(t *testing.T) {
	message, err := getMessage()
	if err != nil {
		t.Error(fmt.Sprint(err))
		return
	}

	fmt.Printf("Success. Message: '%s'\n", message)
}

func getMessage() (string, error) {
	msg, errs := getMessageInternal()
	return msg, errors.Join(errs...)
}

func getMessageInternal() (msg string, errs []error) {
	defer func() {
		if tempErr := cleanup(); tempErr != nil {
			errs = append(errs, tempErr)
		}
	}()

	if tempErr := doAnotherThing(); tempErr != nil {
		errs = append(errs, tempErr)
		return "", errs
	}

	return "hello world", errs
}

func cleanup() error {
	fmt.Println("Running cleanup...")
	return nil
	// return fmt.Errorf("error on cleanup")
}

func doAnotherThing() error {
	return nil
	// return fmt.Errorf("error from another thing")
}
