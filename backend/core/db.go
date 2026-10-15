package core

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"sport/config"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	// _ "github.com/doug-martin/goqu/v9/dialect/mysql"
	// _ "github.com/go-sql-driver/mysql"

	_ "github.com/doug-martin/goqu/v9/dialect/sqlite3"
	_ "github.com/mattn/go-sqlite3"

	// _ "github.com/doug-martin/goqu/v9/dialect/postgres"
	// _ "github.com/lib/pq"
	"github.com/doug-martin/goqu/v9/exp"
)

// Record 用来表示数据行
type Record map[exp.IdentifierExpression]any

type Db struct {
	*goqu.Database
}

func (db *Db) GetById[T any](table exp.IdentifierExpression, id int64, entity *T) (bool, error) {
	return EntityGetById[T](db, table, id, entity)
}

func (db *Db) Save(table exp.IdentifierExpression, record Record) (int64, error) {
	return EntityInsert(db, table, record)
}

func (db *Db) SaveNoUpdateTime(table exp.IdentifierExpression, record Record) (int64, error) {
	return EntityInsertNoUpdateTime(db, table, record)
}

func (db *Db) Update(table exp.IdentifierExpression, record Record) (sql.Result, error) {
	return EntityUpdate(db, table, record)
}

func (db *Db) UpdateNoUpdateTime(table exp.IdentifierExpression, record Record) (sql.Result, error) {
	return EntityUpdateNoUpdateTime(db, table, record)
}

func (db *Db) BatchUpdate(table exp.IdentifierExpression, record Record, where exp.Expression) (sql.Result, error) {
	return EntityBatchUpdate(db, table, record, where)
}

func (db *Db) BatchUpdateNoUpdateTime(table exp.IdentifierExpression, record Record, where exp.Expression) (sql.Result, error) {
	return EntityBatchUpdateNoUpdateTime(db, table, record, where)
}

func (db *Db) Delete(table exp.IdentifierExpression, id int64) error {
	return EntityDelete(db, table, id)
}

func (db *Db) BatchDelete(table exp.IdentifierExpression, where exp.Expression) error {
	return EntityBatchDelete(db, table, where)
}

var db *Db = nil
var onceInitDb sync.Once

func initDb() error {
	var err = config.LoadEnvFile()
	if err != nil {
		logrus.Error(err)
		return err
	}

	if gin.Mode() == gin.ReleaseMode {
		goqu.SetDefaultPrepared(true) // 更安全
	} else {
		goqu.SetDefaultPrepared(false) // 更方便查看SQL
	}

	// loc, err := time.LoadLocation("Asia/Shanghai") // 这个在 windows 下面会报错，因为默认没有 zoneinfo.zip
	loc, err := LoadAsiaShanghaiTimeLocation() // 这里还是要加载一下的，因为是在 init() 函数中被调用的, Core.TimeLocation 肯定还没初始化
	if err != nil {
		err = fmt.Errorf("加载数据库时区数据错误，%w", err)
		logrus.Error(err)
		return err
	}

	goqu.SetTimeLocation(loc)

	// 如果.env 中没有定义 DB_URL, 就是测试环境
	var dbUrl = config.GetEnv(config.DbUrlEnv, config.DbUrlDefault)

	// 这个打开后是不需要关闭的
	nativeDb, err := sql.Open(config.DbDriverName, dbUrl)
	if err != nil {
		err = fmt.Errorf("打开数据库错误，%w", err)
		logrus.Error(err)
		return err
	}

	nativeDb.SetMaxIdleConns(10)
	nativeDb.SetMaxOpenConns(300)
	nativeDb.SetConnMaxLifetime(time.Second * 60 * 10)

	var goquDb = goqu.Dialect(config.DbDialect).DB(nativeDb)
	goquDb.Logger(&QueryLogger{})

	db = &Db{Database: goquDb}

	return nil
}

func GetDb() *Db {
	var err error = nil
	onceInitDb.Do(func() {
		err = initDb()
	})

	if err != nil {
		err = fmt.Errorf("数据访问初始化出现错误，%w", err)
		logrus.Error(err)
		panic(err) // 数据连接都无法初始化，panic() 应该可以
	}

	/*
		如果不能服务端配置修改，就连接时设置这些配置
				_, err = db.Exec(`
			SET idle_in_transaction_session_timeout = '5min';
			SET statement_timeout = '10s';
			SET lock_timeout = '1s';
			`)
				if err != nil {
					err = fmt.Errorf("运行连接设置出现错误，%w", err)
					logrus.Error(err)
					// 这里只记录，不退出
				}
	*/

	return db
}

func IsPostgres() bool {
	return db.Dialect() == "postgres"
}

func IsMySql() bool {
	return db.Dialect() == "mysql" || db.Dialect() == "mysql8"
}

func IsSqlite() bool {
	return db.Dialect() == "sqlite3"
}

// QueryLogger sql log
type QueryLogger struct {
}

func (ql QueryLogger) Printf(format string, v ...any) {
	if gin.Mode() == gin.DebugMode || gin.Mode() == gin.TestMode {
		format = strings.ReplaceAll(format, "`", "")
		format = strings.ReplaceAll(format, "\"", "")
		for index, value := range v {
			valueStr, ok := value.(string)
			if ok {
				valueStr = strings.ReplaceAll(valueStr, "`", "")
				valueStr = strings.ReplaceAll(valueStr, "\"", "")
				v[index] = valueStr
			}
		}

		logrus.Debugf(format, v...)

		fmt.Printf(format, v...)
		fmt.Println()
	}
}
