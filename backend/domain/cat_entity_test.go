package domain

import (
	"fmt"
	"testing"

	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/shopspring/decimal"
)

func TestCatGetById(t *testing.T) {
	var db = core.GetDb()
	var c = CatTable()

	{
		// 用花括号隔离 两个 var cat CatEntity
		// 让缓存的原 cat 变量失效回收
		var cat CatEntity
		has, err := db.GetById(c, 2782459838849025, &cat)
		if err != nil {
			t.Error(err)
		}

		if has {
			fmt.Println(cat.Id)
			fmt.Println(cat.Name)
			fmt.Println(cat.CreateTime)
			fmt.Println(cat.UpdateTime)
		}
	}

	fmt.Println()

	// 缓存中取
	{
		var cat CatEntity
		has, err := db.GetById(c, 2782459838849025, &cat)
		if err != nil {
			t.Error(err)
		}

		if has {
			fmt.Println(cat.Id)
			fmt.Println(cat.Name)
			fmt.Println(cat.CreateTime)
			fmt.Println(cat.UpdateTime)
		}
	}

	var idColName, ok = c.Id.GetCol().(string)
	fmt.Println(idColName)
	fmt.Println(ok)

	fmt.Println(c.Id.GetCol())
	fmt.Println(c.Name.GetCol())
	fmt.Println(c.CreateTime.GetCol())

	var colValMap = make(map[exp.IdentifierExpression]any)
	colValMap[c.Id] = 1243
	colValMap[c.Name] = "Hello"

	fmt.Printf("mapped value: %v \n", colValMap)
}

func TestCatSingleQuery(t *testing.T) {
	var db = core.GetDb()

	var c = CatTable()

	var cat CatEntity
	has, err := db.From(c).
		Select(c.All()).
		Where(goqu.And(c.Id.Gte(1), c.Id.Lte(1000000000000000000))).
		Limit(1).
		ScanStruct(&cat)
	if err != nil {
		t.Error(err)
	}

	if has {
		fmt.Println(cat.Id)
		fmt.Println(cat.Name)
		fmt.Println(cat.Amount)
		fmt.Println(cat.Male)
		fmt.Println(cat.CreateTime)
		fmt.Println(cat.UpdateTime)
	}
}

func TestCatListQuery(t *testing.T) {
	var db = core.GetDb()

	var c = CatTable()

	var catList = make([]CatEntity, 0)
	err := db.From(c).
		Select(c.All()).
		Where(goqu.And(c.Id.Gte(1), c.Id.Lte(1000000000000000000))).
		Order(c.Id.Asc()).
		ScanStructs(&catList)
	if err != nil {
		t.Error(err)
	}

	for _, cat := range catList {
		fmt.Println(cat.Id)
		fmt.Println(cat.Name)
		fmt.Println(cat.Amount)
		fmt.Println(cat.Male)
		fmt.Println(cat.CreateTime)
		fmt.Println(cat.UpdateTime)
	}
}

func TestCatInsert(t *testing.T) {
	var db = core.GetDb()

	var c = CatTable()

	id, err := db.Save(c, core.Record{
		c.Name:   "123",
		c.Amount: decimal.NewFromFloat(12.34),
		c.Male:   true,
	})

	if err != nil {
		t.Error(err)
	}

	if id <= 0 {
		t.Error(fmt.Errorf("sql insert not return new id"))
	}
}

func TestCatUpdate(t *testing.T) {
	var db = core.GetDb()

	var c = CatTable()

	_, err := db.Update(c,
		core.Record{
			c.Id:     2782459838849025,
			c.Name:   "15",
			c.Amount: decimal.NewFromFloat(12.34),
			c.Male:   true,
		},
	)

	if err != nil {
		t.Error(err)
	}

	_, err = db.BatchUpdate(c,
		core.Record{
			c.Name:   "15",
			c.Amount: decimal.NewFromFloat(12.34),
			c.Male:   true,
		},
		goqu.And(c.Id.Gte(0), c.Id.Lte(1000000000000000000)),
	)

	if err != nil {
		t.Error(err)
	}
}

func TestCateDelete(t *testing.T) {
	var db = core.GetDb()

	var c = CatTable()
	// err := core.EntityDeleteById(db, c, 2)
	err := db.BatchDelete(c, goqu.And(c.Id.Eq(2)))
	if err != nil {
		t.Error(err)
	}
}
