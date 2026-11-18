package code_type

import (
	"database/sql/driver"
	"fmt"
)

type ICodeType interface {
	GetId() int32
	GetName() string
}

var _ fmt.Stringer = (*CodeType)(nil)
var _ driver.Valuer = (*CodeType)(nil)
var _ ICodeType = (*CodeType)(nil)

type CodeType struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}

func (t CodeType) GetId() int32 {
	return t.Id
}

func (t CodeType) GetName() string {
	return t.Name
}

func (t CodeType) String() string {
	return fmt.Sprintf("%d %s", t.Id, t.Name)
}

func (t CodeType) Value() (driver.Value, error) {
	return t.Id, nil
}

func DbScan[T ICodeType](value any, getList func() []T, none T) (result T, err error) {
	if value == nil {
		return GetById(0, getList, none), nil
	}

	switch val := value.(type) {
	case int64:
		return GetById(int32(val), getList, none), nil
	case int32:
		return GetById(int32(val), getList, none), nil
	case int16:
		return GetById(int32(val), getList, none), nil
	case int8:
		return GetById(int32(val), getList, none), nil
	case uint64:
		return GetById(int32(val), getList, none), nil
	case uint32:
		return GetById(int32(val), getList, none), nil
	case uint16:
		return GetById(int32(val), getList, none), nil
	case uint8:
		return GetById(int32(val), getList, none), nil
	default:
		return GetById(0, getList, none), fmt.Errorf("CodeType.Scan: value is not a int type, %T", value)
	}
}

func GetById[T ICodeType](id int32, getList func() []T, none T) T {
	if getList == nil {
		return none
	}

	for _, t := range getList() {
		if t.GetId() == id {
			return t
		}
	}

	return none
}
