package yaml

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSelfReferenceRestoredAfterOptionPanic(t *testing.T) {
	var value interface{}
	value = &value
	sentinel := errors.New("option panic")
	func() {
		defer func() {
			if got := recover(); got != sentinel {
				t.Fatalf("panic = %v, want option sentinel", got)
			}

		}()
		_ = Unmarshal([]byte("value"), &value, func(*json.Decoder) *json.Decoder {
			panic(sentinel)
		})
	}()
	if value != &value {
		t.Fatalf("self-reference not restored: %#v", value)
	}
}

func TestStructMergePriorityFromWrapper(t *testing.T) {
	type config struct {
		ID string `json:"id"`
	}
	for _, decode := range []func([]byte, interface{}, ...JSONOpt) error{Unmarshal, UnmarshalStrict} {
		for _, test := range []struct {
			doc  string
			want string
		}{
			{"ID: explicit\n<<: [{id: first}, {Id: second}]\n", "explicit"},
			{"<<: [{id: first}, {Id: second}]\n", "first"},
		} {
			var got config
			if err := decode([]byte(test.doc), &got); err != nil || got.ID != test.want {
				t.Errorf("%q: %#v, %v", test.doc, got, err)
			}
		}
	}
}
