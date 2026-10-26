package core

var _ error = ValidationError("")

// ValidationError 验证错误异常类型定义
type ValidationError string

func (s ValidationError) Error() string {
	return string(s)
}

//// ThrowValidationError 抛出验证错误异常
//func ThrowValidationError(error string) {
//	panic(ValidationError(error))
//}

// IsValidationError 是不是验证错误异常
func IsValidationError(err any) bool {
	/*
		var validationError ValidationError
		if errors.As(err, &validationError) {
			return true
		}
		return false
	*/

	if _, ok := err.(ValidationError); ok {
		return true
	}
	return false
}
