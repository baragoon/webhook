package yaml

import (
	"reflect"
	"strings"
	"testing"
)

func TestReviewNonSpecificCollectionTags(t *testing.T) {
	for _, doc := range []string{
		"? ! [item]\n: one\n? [item]\n: two\n",
		"? ! {key: value}\n: one\n? {key: value}\n: two\n",
	} {
		var got MapSlice
		if err := UnmarshalStrict([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "already set") {
			t.Errorf("duplicate collection keys in %q: %v", doc, err)
		}
		if err := Unmarshal([]byte(doc), &got); err != nil {
			t.Errorf("non-strict collection keys in %q: %v", doc, err)
		}
	}
}

func TestScannerTagDirectiveEscapes(t *testing.T) {
	tokens, problem := scannerReviewTokens("%TAG !e! tag:example.org,%2F\n---\n!e!item value\n")
	if problem != "" {
		t.Fatal(problem)
	}
	for _, token := range tokens {
		if token.typ == yaml_TAG_DIRECTIVE_TOKEN {
			if string(token.prefix) != "tag:example.org,%2F" {
				t.Fatalf("prefix = %q", token.prefix)
			}
			return
		}
	}
	t.Fatal("missing tag directive")
}

func TestScannerAnchorIndicatorCharacters(t *testing.T) {
	var got map[string]interface{}
	if err := Unmarshal([]byte("first: &build:blue [ok]\nsecond: *build:blue\n"), &got); err != nil {
		t.Fatal(err)
	}
	want := []interface{}{"ok"}
	if !reflect.DeepEqual(got["first"], want) || !reflect.DeepEqual(got["second"], want) {
		t.Fatalf("anchor values = %#v", got)
	}
}

func TestScannerReservedDirectivesAndTabs(t *testing.T) {
	var got []string
	if err := Unmarshal([]byte("%FOO bar\n---\n-\titem\n"), &got); err != nil || !reflect.DeepEqual(got, []string{"item"}) {
		t.Fatalf("reserved directive or inline tab = %#v, %v", got, err)
	}
	for _, input := range []string{"%YAML invalid\n---\nvalue\n", "a:\n \tbad: value\n"} {
		var value interface{}
		if err := Unmarshal([]byte(input), &value); err == nil {
			t.Errorf("accepted invalid input %q", input)
		}
	}
}

func TestScannerUnicodeSeparatorsRemainContent(t *testing.T) {
	for _, sep := range []string{"\u0085", "\u2028", "\u2029"} {
		for i, input := range []string{"a" + sep + "b", "\"a" + sep + "b\"", "|\n  a" + sep + "b\n"} {
			var got string
			want := "a" + sep + "b"
			if i == 2 {
				want += "\n"
			}
			if err := Unmarshal([]byte(input), &got); err != nil || got != want {
				t.Errorf("%q = %q, %v", input, got, err)
			}
		}
	}
}
