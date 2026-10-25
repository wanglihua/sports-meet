package core

import (
	"github.com/modern-go/reflect2"
)

func FindDbTagValueByJsonTagValue(queryItemInstance any, jsonTagValue string) (tagValue string, found bool) {
	var queryItemType = reflect2.TypeOf(queryItemInstance).Type1()
	for field := range queryItemType.Fields() {
		jsonTagValueFound, ok := field.Tag.Lookup("json")
		if !ok {
			continue
		}

		if jsonTagValueFound != jsonTagValue {
			continue
		}

		if dbTagValue, ok := field.Tag.Lookup("db"); ok {
			return dbTagValue, true
		}

		// if !ok
		return "", false
	}

	return "", false
}
