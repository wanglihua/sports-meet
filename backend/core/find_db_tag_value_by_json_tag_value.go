package core

import (
	"github.com/modern-go/reflect2"
)

func FindDbTagValueByJsonTagValue(queryItemInstance any, jsonTagValue string) (tagValue string, found bool) {
	var queryItemType = reflect2.TypeOf(queryItemInstance).Type1()
	for index := 0; index < queryItemType.NumField(); index++ {
		field := queryItemType.Field(index)
		if jsonTagValueFound, ok := field.Tag.Lookup("json"); ok {
			if jsonTagValueFound == jsonTagValue {
				if dbTagValue, ok := field.Tag.Lookup("db"); ok {
					return dbTagValue, true
				} else {
					return "", false
				}
			}
		}
	}

	return "", false
}
