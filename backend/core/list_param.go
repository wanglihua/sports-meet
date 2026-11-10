package core

import (
	"cube/core/sort_order"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// ListParam 成员后面加上下划线是为了尽量不让直接访问
type ListParam struct {
	CurrentPage__ uint   `json:"currentPage"`
	PageSize__    uint   `json:"pageSize"`
	SortOrder__   string `json:"sortOrder"`
	SortProp__    string `json:"sortProp"`
}

func (p *ListParam) PageIndex() uint {
	if p.CurrentPage__ <= 0 {
		return 0 // 默认值，第一页
	}
	return p.CurrentPage__ - 1
}

func (p *ListParam) PageSize() uint {
	if p.PageSize__ <= 0 {
		return 15 // 默认 15 项一页
	}
	return p.PageSize__
}

func (p *ListParam) GetSort(listItemInstance any, colMap map[string]exp.IdentifierExpression) exp.OrderedExpression {

	idCol, ok := colMap["id"]
	if ok == false {
		// 约定每个可排序表格数据列表中都有一个别名是 id 的列名
		// panic(errors.New("数据列表中未包含id列！"))
		idCol = goqu.I("id")
	}

	// 默认按 id 降序排列
	var sort = idCol.Desc()

	var sortProp = p.SortProp__
	var sortOdr = p.SortOrder__
	sortColDbName, found := FindDbTagValueByJsonTagValue(listItemInstance, sortProp)
	if found {
		sortCol, ok := colMap[sortColDbName]
		if ok == true { // colMap里面存在的排序列才是合法的
			if sort_order.Ascending(sortOdr) == true {
				sort = sortCol.Asc()
			} else {
				sort = sortCol.Desc()
			}
		}
	}

	return sort
}
