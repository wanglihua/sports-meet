package gen

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"hd/core"

	"github.com/lib/pq"
)

const defaultTextLength = 512

func GetEntityFieldsInfo(tableName string) (EntityInfo, []FieldInfo) {
	dbCfg := pq.Config{
		Host:           "localhost",
		Port:           5432,
		User:           "postgres",
		Password:       "postgres",
		Database:       "cube",
		SSLMode:        pq.SSLModeDisable,
		ConnectTimeout: 5 * time.Second,
	}

	dbConn, err := pq.NewConnectorConfig(dbCfg)
	if err != nil {
		panic(err)
	}

	db := sql.OpenDB(dbConn)
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			panic(err)
		}
	}(db)

	var sqlTable = `
SELECT
    table_name,
    COALESCE(OBJ_DESCRIPTION ((table_schema||'.'||QUOTE_IDENT( table_name ))::REGCLASS), '') AS table_comment
FROM
    information_schema.tables
WHERE
    table_schema NOT IN ( 'pg_catalog', 'information_schema' ) AND table_name = $1
`
	type TableInfo struct {
		Name    string `db:"table_name"`
		Comment string `db:"table_comment"`
	}

	var table TableInfo
	tableQueryRow := db.QueryRow(sqlTable, tableName)
	if err = tableQueryRow.Scan(&table.Name, &table.Comment); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			panic(fmt.Errorf("no such table in database: %s", tableName))
		}

		panic(err)
	}

	var sqlCols = `
SELECT
	column_name,
	column_default,
	is_nullable,
	data_type,
	character_maximum_length,
	numeric_precision,
	numeric_scale,
	udt_name,
	COALESCE((SELECT pg_catalog.col_description(c.oid, ordinal_position::INT) FROM pg_catalog.pg_class c WHERE c.relname = table_name), '') AS column_comment
FROM
	information_schema.columns
WHERE
	table_schema = 'public' AND table_name = $1
ORDER BY
	ordinal_position
`
	colQueryRows, err := db.Query(sqlCols, tableName)
	if err != nil {
		panic(err)
	}

	defer func(colQueryRows *sql.Rows) {
		err := colQueryRows.Close()
		if err != nil {
			panic(err)
		}
	}(colQueryRows)

	type ColumnInfo struct {
		Name      string `db:"column_name"`
		Default   any    `db:"column_default"`
		Nullable  string `db:"is_nullable"` // YES, NO
		DataType  string `db:"data_type"`
		Length    *int   `db:"character_maximum_length"`
		Precision *int   `db:"numeric_precision"`
		Scale     *int   `db:"numeric_scale"`
		UDTName   string `db:"udt_name"`
		Comment   string `db:"column_comment"`
	}

	var columnList []ColumnInfo
	for colQueryRows.Next() {

		var column ColumnInfo
		err = colQueryRows.Scan(
			&column.Name,
			&column.Default,
			&column.Nullable,
			&column.DataType,
			&column.Length,
			&column.Precision,
			&column.Scale,
			&column.UDTName,
			&column.Comment)

		if err != nil {
			panic(err)
		}

		columnList = append(columnList, column)
	}

	prefixLen := len("tbl_")
	var tableNameWithoutPrefix = tableName[prefixLen:]
	var entityNameCamelCase = core.ToCamelCase(tableNameWithoutPrefix)
	var entityNamePascalCase = core.ToPascalCase(tableNameWithoutPrefix)
	var entityNameSnakeCase = core.ToSnakeCase(tableNameWithoutPrefix)
	var entityNameKebabCase = core.ToKebabCase(tableNameWithoutPrefix)

	var entity = EntityInfo{
		TableName:      tableName,
		NameCamelCase:  entityNameCamelCase,
		NamePascalCase: entityNamePascalCase,
		NameSnakeCase:  entityNameSnakeCase,
		NameKebabCase:  entityNameKebabCase,
		Comment:        table.Comment,
	}

	var fieldList []FieldInfo
	var nullable = false
	for _, column := range columnList {
		if column.Nullable == "YES" {
			nullable = true
		}

		var length = defaultTextLength
		if column.Length != nil {
			length = *column.Length
		}

		var precision = 0
		if column.Precision != nil {
			precision = *column.Precision
		}

		var scale = 0
		if column.Scale != nil {
			scale = *column.Scale
		}

		var udtName = column.UDTName

		var dataType = "string"
		var defaultValue = `""`
		if column.UDTName == "int8" {
			dataType = "int64"
			if nullable {
				dataType = "*int64"
			}
			defaultValue = "0"
		} else if column.UDTName == "int4" {
			dataType = "int32"
			if nullable {
				dataType = "*int32"
			}
			defaultValue = "0"
		} else if column.UDTName == "varchar" || column.UDTName == "text" {
			dataType = "string"
			defaultValue = `""`
		} else if column.UDTName == "timestamp" {
			dataType = "core.DateTime"
			defaultValue = "core.DateTime(time.Now())"
			if nullable {
				dataType = "*core.DateTime"
				defaultValue = "nil"
			}
		} else if column.UDTName == "bool" {
			dataType = "bool"
			if nullable {
				dataType = "*bool"
			}
			defaultValue = "false"
		} else if column.UDTName == "numeric" {
			dataType = "decimal.Decimal"
			if nullable {
				dataType = "*decimal.Decimal"
			}
			defaultValue = "0.0"
		}

		var fieldComment = column.Comment
		var indexOfHash = strings.Index(fieldComment, "#")
		if indexOfHash > 0 {
			fieldComment = fieldComment[:indexOfHash]
		}

		var field = FieldInfo{
			NameCamelCase:  core.ToCamelCase(column.Name),
			NamePascalCase: core.ToPascalCase(column.Name),
			NameSnakeCase:  core.ToSnakeCase(column.Name),
			ColumnName:     column.Name,
			UDTName:        udtName,
			Type:           dataType,
			Length:         length,
			Precision:      precision,
			Scale:          scale,
			Nullable:       nullable,
			Comment:        fieldComment,
			DefaultValue:   defaultValue,
		}

		fieldList = append(fieldList, field)
	}

	return entity, fieldList
}
