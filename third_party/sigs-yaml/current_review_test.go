package yaml

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestStrictJSONMergeCollisionAtEqualPriority(t *testing.T) {
	doc := []byte("<<: {1: first, \"1\": second}\n")
	if data, err := YAMLToJSONStrict(doc); err == nil || !strings.Contains(err.Error(), "duplicate JSON key") {
		t.Fatalf("conversion = %s, error = %v", data, err)
	}
}

func TestJSONMergePriorityAfterKeyConversion(t *testing.T) {
	for _, convert := range []func([]byte) ([]byte, error){YAMLToJSON, YAMLToJSONStrict} {
		for _, doc := range []string{
			"1: explicit\n<<: {'1': inherited}\n",
			"'1': explicit\n<<: {1: inherited}\n",
		} {
			data, err := convert([]byte(doc))
			var got map[string]string
			if err == nil {
				err = json.Unmarshal(data, &got)
			}
			if err != nil || string(data) != `{"1":"explicit"}` || !reflect.DeepEqual(got, map[string]string{"1": "explicit"}) {
				t.Errorf("%q: %s, %v", doc, data, err)
			}
		}
	}
}
