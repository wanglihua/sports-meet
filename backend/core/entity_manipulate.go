package core

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"cube/core/entity_id"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/erni27/imcache"
	"github.com/sirupsen/logrus"
)

var entityCache imcache.Cache[string, any]

const idColName = "id"

func getEntityKey(table string, id int64) string {
	return fmt.Sprintf("%s_%d", table, id)
}

func EntityGetById[T any](db *Db, table exp.IdentifierExpression, id int64, entity *T) (bool, error) {
	var tableName = table.GetTable()

	var cacheKey = getEntityKey(tableName, id)
	e, ok := entityCache.Get(cacheKey)
	if ok {
		eValue, ok := e.(T)
		if ok {
			*entity = eValue
			return true, nil
		}
	}

	var idCol = table.Col(idColName)
	has, err := db.From(table).
		Select(table.All()).
		Where(idCol.Eq(id)).
		Limit(1).
		ScanStruct(entity)
	if err != nil {
		err = fmt.Errorf("按id(%d)获取%s数据失败: %w", id, tableName, err)
		return false, err
	}

	if has {
		entityCache.Set(cacheKey, *entity, imcache.WithExpiration(time.Second*5)) // 在一次 URL 请求中，重复 EntityGetById() 时，能从缓存中获取就可以了
	}

	return has, nil
}

func EntityInsert(db *Db, table exp.IdentifierExpression, record Record) (int64, error) {
	return entityInsertInternal(db, table, record, true)
}

func EntityInsertNoUpdateTime(db *Db, table exp.IdentifierExpression, record Record) (int64, error) {
	return entityInsertInternal(db, table, record, false)
}

func entityInsertInternal(db *Db, table exp.IdentifierExpression, dataRecord Record, hasUpdateTime bool) (int64, error) {
	var record = make(goqu.Record)

	for k, v := range dataRecord {
		var colName, ok = k.GetCol().(string)
		if !ok {
			return 0, fmt.Errorf("获取数据库表列名发生错误，%s 不能转成 string 类型", k)
		}

		record[colName] = v
	}

	var tableName = table.GetTable()
	if strings.TrimSpace(tableName) == "" {
		return 0, fmt.Errorf("插入数据数据表名称不能为空")
	}

	var id int64
	var idInterface, has = record[idColName]

	var ok bool
	id, ok = idInterface.(int64)

	if !ok {
		var idInt uint64
		idInt, ok = idInterface.(uint64)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt int
		idInt, ok = idInterface.(int)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt uint
		idInt, ok = idInterface.(uint)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt int32
		idInt, ok = idInterface.(int32)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt uint32
		idInt, ok = idInterface.(uint32)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt int16
		idInt, ok = idInterface.(int16)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt uint16
		idInt, ok = idInterface.(uint16)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt int8
		idInt, ok = idInterface.(int8)
		if ok {
			id = int64(idInt)
		}
	}

	if !ok {
		var idInt uint8
		idInt, ok = idInterface.(uint8)
		if ok {
			id = int64(idInt)
		}
	}

	if !has || !ok || id <= 0 {
		id = entity_id.NewId()
		record[idColName] = id
	}

	var now = time.Now()

	record["create_time"] = now

	if hasUpdateTime {
		record["update_time"] = now
	}

	result, err := db.Insert(tableName).
		Rows(record).
		Executor().
		Exec()
	if err != nil {
		err = fmt.Errorf("插入 %s 数据发生错误，%w", tableName, err)
		return 0, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		err = fmt.Errorf("获取插入 %s 数据数量失败，%w", tableName, err)
		return 0, err
	}

	if rows != 1 {
		err = fmt.Errorf("%s 数据插入数量检查失败", tableName)
		return 0, err
	}

	// id, err := result.LastInsertId()
	// if err != nil {
	//	err = fmt.Errorf("获取 last insert id 失败，%w", err)
	//	return 0, err
	// }

	return id, nil
}

func EntityUpdate(db *Db, table exp.IdentifierExpression, dataRecord Record) (sql.Result, error) {
	var tableName = table.GetTable()

	var record = make(goqu.Record)

	for k, v := range dataRecord {
		var colName, ok = k.GetCol().(string)
		if !ok {
			return nil, fmt.Errorf("获取数据库表列名发生错误，%s 不能转成 string 类型", k)
		}

		// 这个时候就转一个 id 列就够了
		if colName == idColName {
			record[colName] = v
			break
		}
	}

	idInterface, ok := record[idColName]
	if ok == false {
		err := fmt.Errorf("未提供实体id的值，不能更新实际值")
		return nil, err
	}

	id, ok := idInterface.(int64)
	if ok == false {
		idInt, ok := idInterface.(int)
		if ok == false {
			idInt32, ok := idInterface.(int32)
			if ok == false {
				err := fmt.Errorf("提供实体的id的值，不是有效的 int64 或 int 或 int32")
				return nil, err
			}

			id = int64(idInt32)
		} else {
			id = int64(idInt)
		}
	}

	entityCache.Remove(getEntityKey(tableName, id))

	var where = table.Col(idColName).Eq(id)
	return entityBatchUpdateInternal(db, table, dataRecord, where, true)
}

// EntityUpdateNoUpdateTime 这个一般不会被调用，没有update_time，一般就不会被 update
func EntityUpdateNoUpdateTime(db *Db, table exp.IdentifierExpression, dataRecord Record) (sql.Result, error) {
	var tableName = table.GetTable()

	var record = make(goqu.Record)

	for k, v := range dataRecord {
		var colName, ok = k.GetCol().(string)
		if !ok {
			return nil, fmt.Errorf("获取数据库表列名发生错误，%s 不能转成 string 类型", k)
		}

		// 这个时候就转一个 id 列就够了
		if colName == idColName {
			record[colName] = v
			break
		}
	}

	idInterface, ok := record[idColName]
	if ok == false {
		err := fmt.Errorf("未提供实体id的值，不能更新实际值")
		return nil, err
	}

	id, ok := idInterface.(int64)
	if ok == false {
		idInt, ok := idInterface.(int)
		if ok == false {
			idInt32, ok := idInterface.(int32)
			if ok == false {
				err := fmt.Errorf("提供实体的id的值，不是有效的 int64 或 int 或 int32")
				return nil, err
			}

			id = int64(idInt32)
		} else {
			id = int64(idInt)
		}
	}

	entityCache.Remove(getEntityKey(tableName, id))

	var where = table.Col(idColName).Eq(id)
	return entityBatchUpdateInternal(db, table, dataRecord, where, false)
}

func EntityBatchUpdate(db *Db, table exp.IdentifierExpression, record Record, where exp.Expression) (sql.Result, error) {
	return entityBatchUpdateInternal(db, table, record, where, true)
}

// EntityBatchUpdateNoUpdateTime 这个一般不会被调用，没有update_time，一般就不会被 update
func EntityBatchUpdateNoUpdateTime(db *Db, table exp.IdentifierExpression, record Record, where exp.Expression) (sql.Result, error) {
	return entityBatchUpdateInternal(db, table, record, where, false)
}

func entityBatchUpdateInternal(db *Db, table exp.IdentifierExpression, dataRecord Record, where exp.Expression, hasUpdateTime bool) (sql.Result, error) {
	var tableName = table.GetTable()

	var record = make(goqu.Record)

	for k, v := range dataRecord {
		var colName, ok = k.GetCol().(string)
		if !ok {
			return nil, fmt.Errorf("获取数据库表列表发生错误，%s 不能转成 string 类型", k)
		}

		record[colName] = v
	}

	if hasUpdateTime {
		record["update_time"] = time.Now()
	}

	result, err := db.From(tableName).
		Where(where).
		Update().
		Set(record).
		Executor().
		Exec()

	if err != nil {
		err = fmt.Errorf("更新 %s 数据发生错误 %w", tableName, err)
		return result, err
	}

	return result, nil
}

func EntityDelete(db *Db, table exp.IdentifierExpression, id int64) error {
	var tableName = table.GetTable()

	var cacheKey = getEntityKey(tableName, id)
	entityCache.Remove(cacheKey)

	var idCol = table.Col(idColName)

	result, err := db.From(table).
		Where(idCol.Eq(id)).
		Delete().
		Executor().
		Exec()

	if err != nil {
		err = fmt.Errorf("%s 数据删除失败，%w", tableName, err)
		logrus.Error(err)
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		err = fmt.Errorf("获取删除 %s 数据数量失败，%w", tableName, err)
		logrus.Error(err)
		return err
	}

	if rows != 1 {
		err = fmt.Errorf("%s 数据删除数量检查失败，请确认要删除的 %[1]s 数据是否存在", tableName)
		logrus.Error(err)
		return err
	}

	return nil
}

func EntityBatchDelete(db *Db, table exp.IdentifierExpression, where exp.Expression) error {
	var tableName = table.GetTable()

	_, err := db.From(table).
		Where(where).
		Delete().
		Executor().
		Exec()

	if err != nil {
		err = fmt.Errorf("%s 数据删除失败，%w", tableName, err)
		logrus.Error(err)
		return err
	}

	return nil
}
