package core

import (
	"errors"
	"fmt"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func Transaction(f func() error) error {
	var db = GetDb()

	tx, err := db.Begin()
	if err != nil {
		err = fmt.Errorf("数据库事务开启失败，%w", err)
		logrus.Error(err)
		return err
	}

	// 也可以用后面简洁的 wrap 方式

	// 执行业务逻辑
	err = f()

	if err != nil {
		logrus.Error(err)

		errRollback := tx.Rollback()
		if errRollback != nil {
			errRollback = errors.Join(errRollback, err)
			errRollback = fmt.Errorf("数据库事务回退失败，%w", errRollback)
			logrus.Error(errRollback)
			return errRollback
		}

		return err
	}

	err = tx.Commit()
	if err != nil {
		err = fmt.Errorf("数据库事务提交失败，%w", err)
		logrus.Error(err)

		errRollback := tx.Rollback()
		if errRollback != nil {
			errRollback = errors.Join(errRollback, err)
			errRollback = fmt.Errorf("数据库事务回退失败，%w", errRollback)
			logrus.Error(errRollback)
			return errRollback
		}

		return err
	}

	/*
		// 这样更简洁
		err = tx.Wrap(f)
		if err != nil {
			err = fmt.Errorf("数据库事务执行失败，%w", err)
			logrus.Error(err)
			return err
		}
	*/

	return nil
}

const transactionKey = "transaction_in_context_key"
const transactionEndKey = "transaction_end_in_context_key"

func SetTransactionToContext(tx *goqu.TxDatabase, c *gin.Context) {
	c.Set(transactionKey, tx)
}

func GetTransactionFromContext(c *gin.Context) (*goqu.TxDatabase, bool) {
	txInterface, exists := c.Get(transactionKey)
	if exists == false {
		return nil, false
	}

	tx, ok := txInterface.(*goqu.TxDatabase)
	if ok == false {
		return nil, false
	}
	return tx, true
}

func SetTransactionEndToContext(transactionEnd bool, c *gin.Context) {
	c.Set(transactionEndKey, transactionEnd)
}

func GetTransactionEndFromContext(c *gin.Context) bool {
	txEndInterface, exists := c.Get(transactionEndKey)
	if exists == false {
		return true
	}

	txEnd, ok := txEndInterface.(bool)
	if ok == false {
		return true
	}

	return txEnd
}

func TransactionBegin(db *goqu.Database, c *gin.Context) error {
	tx, err := db.Begin()
	if err != nil {
		err = fmt.Errorf("数据库事务开启失败%w", err)
		logrus.Error(err)
		return err
	}

	SetTransactionToContext(tx, c)
	SetTransactionEndToContext(false, c)

	return nil
}

func TransactionCommit(c *gin.Context) error {
	tx, ok := GetTransactionFromContext(c)
	if ok == false {
		return nil
	}

	err := tx.Commit()
	if err != nil {
		err = fmt.Errorf("数据库事务提交失败%w", err)
		logrus.Error(err)
		return err
	}

	SetTransactionEndToContext(true, c)

	return nil
}
