package core

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// Date 日期
type Date time.Time

func (d *Date) MarshalJSON() ([]byte, error) {
	t := time.Time(*d)
	if y := t.Year(); y < 0 || y >= 10000 {
		return nil, errors.New("DateTime.MarshalJSON: 年份不在[0,9999]范围内")
	}

	return []byte(`"` + t.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	if data == nil {
		return nil
	}
	var str = strings.Trim(string(data), `"`)
	parseTime, err := time.Parse("2006-01-02", str)
	if err != nil {
		logrus.Error(err)
		return err
	}
	*d = Date(parseTime)
	return nil
}

func (d *Date) String() string {
	return time.Time(*d).Format("2006-01-02")
}

func (d *Date) Scan(value any) error {
	if value == nil {
		return nil
	}

	switch val := value.(type) {
	case time.Time:
		*d = Date(val)
	default:
		return fmt.Errorf("DateTime.Scan: value is not a time.Time, %T", value)
	}

	return nil
}

func (d *Date) Value() (driver.Value, error) {
	return time.Time(*d), nil
}

// DateTime 日期时间
type DateTime time.Time

func (dt *DateTime) MarshalJSON() ([]byte, error) {
	t := time.Time(*dt)
	if y := t.Year(); y < 0 || y >= 10000 {
		return nil, errors.New("DateTime.MarshalJSON: 年份不在[0,9999]范围内")
	}

	return []byte(`"` + t.Format("2006-01-02 15:04") + `"`), nil
}

func (dt *DateTime) UnmarshalJSON(data []byte) error {
	if data == nil {
		return nil
	}
	var str = strings.Trim(string(data), `"`)
	parseTime, err := time.Parse("2006-01-02 15:04", str)
	if err != nil {
		logrus.Error(err)
		return err
	}
	*dt = DateTime(parseTime)
	return nil
}

func (dt *DateTime) String() string {
	return time.Time(*dt).Format("2006-01-02 15:04")
}

func (dt *DateTime) Scan(value any) error {
	if value == nil {
		return nil
	}

	switch val := value.(type) {
	case time.Time:
		*dt = DateTime(val)
	default:
		return fmt.Errorf("DateTime.Scan: value is not a time.Time, %T", value)
	}

	return nil
}

func (dt *DateTime) Value() (driver.Value, error) {
	return time.Time(*dt), nil
}

// LongDateTime 长日期时间
type LongDateTime time.Time

func (ldt *LongDateTime) MarshalJSON() ([]byte, error) {
	t := time.Time(*ldt)
	if y := t.Year(); y < 0 || y >= 10000 {
		return nil, errors.New("DateTime.MarshalJSON: 年份不在[0,9999]范围内")
	}

	return []byte(`"` + t.Format("2006-01-02 15:04:05") + `"`), nil
}

func (ldt *LongDateTime) UnmarshalJSON(data []byte) error {
	if data == nil {
		return nil
	}
	var str = strings.Trim(string(data), `"`)
	parseTime, err := time.Parse("2006-01-02 15:04:05", str)
	if err != nil {
		logrus.Error(err)
		return err
	}
	*ldt = LongDateTime(parseTime)
	return nil
}

func (ldt *LongDateTime) String() string {
	return time.Time(*ldt).Format("2006-01-02 15:04:05")
}

func (ldt *LongDateTime) Scan(value any) error {
	if value == nil {
		return nil
	}

	switch val := value.(type) {
	case time.Time:
		*ldt = LongDateTime(val)
	default:
		return fmt.Errorf("DateTime.Scan: value is not a time.Time, %T", value)
	}

	return nil
}

func (ldt *LongDateTime) Value() (driver.Value, error) {
	return time.Time(*ldt), nil
}
