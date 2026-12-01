//go:build goexperiment.jsonv2

package yaml

import (
	jsonv2 "encoding/json/v2"
	"reflect"
)

const jsonV2Enabled = true

func hasJSONFromUnmarshaler(value reflect.Value) bool {
	_, ok := value.Interface().(jsonv2.UnmarshalerFrom)
	return ok
}
