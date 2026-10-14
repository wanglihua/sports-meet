package core

import "github.com/doug-martin/goqu/v9/exp"

func GetColAliasList(colMap map[string]exp.IdentifierExpression) []any {
	var colAliasList = make([]any, 0)

	for alias, col := range colMap {
		colAliasList = append(colAliasList, col.As(alias))
	}

	return colAliasList
}
