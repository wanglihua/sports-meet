package job_status

import (
	"database/sql"

	"cube/core/code_type"
)

type JobStatus struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

var _ sql.Scanner = (*JobStatus)(nil)

func (t *JobStatus) Scan(value any) (err error) {
	*t, err = code_type.DbScan(value, GetList, None())
	return err
}

func NotStart() JobStatus {
	return JobStatus{
		Id:   100,
		Name: "尚未运行",
		Tag:  "info",
	}
}

func Start() JobStatus {
	return JobStatus{
		Id:   200,
		Name: "正在运行",
		Tag:  "primary",
	}
}

func Success() JobStatus {
	return JobStatus{
		Id:   300,
		Name: "运行成功",
		Tag:  "success",
	}
}

func Fail() JobStatus {
	return JobStatus{
		Id:   400,
		Name: "运行失败",
		Tag:  "danger",
	}
}

func None() JobStatus {
	return JobStatus{}
}

func GetList() []JobStatus {
	return []JobStatus{
		NotStart(),
		Start(),
		Success(),
		Fail(),
	}
}

func GetById(id int32) JobStatus {
	return code_type.GetById(id, GetList, None())
}
