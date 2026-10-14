package core

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestDateTimeJson(t *testing.T) {
	var dateTime = DateTime(time.Now())

	byteJson, err := json.Marshal(dateTime)
	if err != nil {
		t.Error(fmt.Sprint(err))
	}
	fmt.Println(string(byteJson))

	var dateTimeParse = DateTime{}
	err = json.Unmarshal(byteJson, &dateTimeParse)
	if err != nil {
		t.Error(fmt.Sprint(err))
	}
	fmt.Println(dateTimeParse)

}
