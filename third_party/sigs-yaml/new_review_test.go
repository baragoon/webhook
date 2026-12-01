package yaml

import "testing"

func TestJSONTagWithSemicolon(t *testing.T) {
	var got struct {
		Value string `json:"a;b"`
	}
	if err := UnmarshalStrict([]byte("'a;b': 42"), &got); err != nil || got.Value != "42" {
		t.Fatalf("field = %#v, %v", got, err)
	}
}
