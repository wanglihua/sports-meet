package {% if entity.DomainPkg == "" %}domain{% else %}{{ entity.DomainPkg }}{% endif %}

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/shopspring/decimal"
)

// {{ entity.NamePascalCase }}Entity {{ entity.Comment }}
type {{ entity.NamePascalCase }}Entity struct { {% for field in fieldList %}
	{{ field.NamePascalCase }} {{ field.Type }} `db:"{{ field.ColumnName }}" json:"{{ field.NameCamelCase }}"` // {{ field.Comment }}{% endfor %}
}

func (e {{ entity.NamePascalCase }}Entity) GetColMap() map[string]exp.IdentifierExpression {
	var t = {{ entity.NamePascalCase }}Table()
	return map[string]exp.IdentifierExpression{ {% for field in fieldList %}
		"{{ field.ColumnName }}": t.{{ field.NamePascalCase }},{% endfor %}
	}
}

func (e {{ entity.NamePascalCase }}Entity) GetRecord() core.Record {
	// 可以通过这里判断和修改的方式给字段默认值
	// if e.Id <= 0 {
	// }

	var t = {{ entity.NamePascalCase }}Table()
	return core.Record{ {% for field in fieldList %}
		t.{{ field.NamePascalCase }}: e.{{ field.NamePascalCase }},{% endfor %}
	}
}

type T{{ entity.NamePascalCase }}Table struct {
	exp.IdentifierExpression
{% for field in fieldList %}
	{{ field.NamePascalCase }} exp.IdentifierExpression // {{ field.Comment }}{% endfor %}
}

func {{ entity.NamePascalCase }}Table() T{{ entity.NamePascalCase }}Table {
	var t = goqu.T("{{ entity.TableName }}")

	var table = T{{ entity.NamePascalCase }}Table{
		IdentifierExpression: t,
{% for field in fieldList %}
		{{ field.NamePascalCase }}: t.Col("{{ field.ColumnName }}"),{% endfor %}
	}

	return table
}
