//go:build !goexperiment.jsonv2

package yaml

import "reflect"

const jsonV2Enabled = false

func hasJSONFromUnmarshaler(reflect.Value) bool {
	return false
}
