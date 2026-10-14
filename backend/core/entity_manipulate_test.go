package core

import (
	"testing"

	"github.com/doug-martin/goqu/v9"
)

// see more tests in cat_entity_test.go

func TestEntityDelete(t *testing.T) {
	var db = GetDb()

	var c = goqu.T("tbl_cat")
	var cId = c.Col("id")

	err := EntityBatchDelete(db, c, goqu.And(cId.Eq(1)))
	if err != nil {
		t.Error(err)
	}
}
