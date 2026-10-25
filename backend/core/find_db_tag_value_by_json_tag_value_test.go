package core

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/modern-go/reflect2"
)

type testEntity struct {
	Id            int64    `db:"id" json:"id"`
	LoginName     string   `db:"login_name" json:"loginName"`
	UserName      string   `db:"user_name" json:"userName"`
	Password      string   `db:"password" json:"password"`
	Salt          string   `db:"salt" json:"salt"`
	LastLoginTime DateTime `db:"last_login_time" json:"lastLoginTime"`
	Status        int      `db:"status" json:"status"`
	CreateTime    DateTime `db:"create_time" json:"createTime"`
	UpdateTime    DateTime `db:"update_time" json:"updateTime"`
}

func TestReflect(t *testing.T) {
	var itemType = reflect.TypeFor[testEntity]()
	fmt.Println(itemType.Name())
	fmt.Println(itemType.PkgPath())
	fmt.Println(itemType.String())

	var entityTypeFullName = itemType.PkgPath() + "/" + itemType.Name()
	fmt.Println(entityTypeFullName)

	fmt.Println("---------------------------------------------------------")

	type testEntity2 struct {
		Id            int64    `db:"id" json:"id"`
		LoginName     string   `db:"login_name" json:"loginName"`
		UserName      string   `db:"user_name" json:"userName"`
		Password      string   `db:"password" json:"password"`
		Salt          string   `db:"salt" json:"salt"`
		LastLoginTime DateTime `db:"last_login_time" json:"lastLoginTime"`
		Status        int      `db:"status" json:"status"`
		CreateTime    DateTime `db:"create_time" json:"createTime"`
		UpdateTime    DateTime `db:"update_time" json:"updateTime"`
	}

	var itemType2 = reflect.TypeFor[testEntity2]()
	fmt.Println(itemType2.Name())
	fmt.Println(itemType2.PkgPath())
	fmt.Println(itemType2.String())

	entityTypeFullName = itemType2.PkgPath() + "/" + itemType2.Name()
	fmt.Println(entityTypeFullName)

	fmt.Println("---------------------------------------------------------")

	var testType = reflect2.TypeOf(testEntity{})
	fmt.Println(testType.Type1().Name())
	fmt.Println(testType.Type1().PkgPath())
	fmt.Println(testType.Type1().String())

	entityTypeFullName = testType.Type1().PkgPath() + "/" + testType.Type1().Name()
	fmt.Println(entityTypeFullName)
}

func TestFindDbTagValueByJsonTagValue(t *testing.T) {
	dbTagValue, found := FindDbTagValueByJsonTagValue(testEntity{}, "loginName")
	if found == false {
		t.Errorf("FindDbTagValueByJsonTagValue failed")
	}

	if dbTagValue != "login_name" {
		t.Errorf("FindDbTagValueByJsonTagValue failed")
	}
}
