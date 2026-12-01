package yaml

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestStringMapKeysPreserveLargeIntegerSpelling(t *testing.T) {
	doc := "18446744073709551616: first\n18446744073709551617: second\n"
	for _, tt := range []struct {
		decode func([]byte, interface{}) error
		strict bool
	}{{Unmarshal, false}, {UnmarshalStrict, true}} {
		var got map[string]string
		err := tt.decode([]byte(doc), &got)
		if err != nil || len(got) != 2 || got["18446744073709551616"] != "first" || got["18446744073709551617"] != "second" {
			t.Fatalf("map = %#v, %v", got, err)
		}
		if tt.strict {
			var duplicate map[string]string
			err := tt.decode([]byte("18446744073709551616: first\n18446744073709551616: second\n"), &duplicate)
			var typeErr *TypeError
			if !errors.As(err, &typeErr) || !strings.Contains(typeErr.Error(), "key \"18446744073709551616\" already set in map") {
				t.Fatalf("duplicate key error = %v", err)
			}
		}
	}
}

func TestFloat32RoundsToMaximum(t *testing.T) {
	var got float32
	if err := Unmarshal([]byte("3.4028235e+38"), &got); err != nil || got != math.MaxFloat32 {
		t.Fatalf("maximum = %v, %v", got, err)
	}
}

func TestEOFPaddingCountsCharacters(t *testing.T) {
	p := newParser([]byte("é"))
	defer p.destroy()
	if !yaml_parser_update_buffer(&p.parser, 4) || p.parser.unread < 4 {
		t.Fatalf("unread = %d, error = %s", p.parser.unread, p.parser.problem)
	}
}

func TestExplicitIntegerRangeAndYAML11Spelling(t *testing.T) {
	for _, doc := range []string{
		"!!int -09223372036854775809",
		"%YAML 1.1\n---\n!!int -_1",
	} {
		var got interface{}
		if err := Unmarshal([]byte(doc), &got); err == nil {
			t.Errorf("%q accepted as %#v", doc, got)
		}
	}
}

func TestScannerAdditionalTagAndAnchorSyntax(t *testing.T) {
	for _, input := range []string{"!tag[more value", "!tag]more value"} {
		if _, problem := scannerReviewTokens(input); problem == "" {
			t.Errorf("accepted unescaped bracket in %q", input)
		}
	}
	for _, input := range []string{"!tag%5B%5D value", "%FOO.BAR arg\n---\nvalue\n"} {
		if _, problem := scannerReviewTokens(input); problem != "" {
			t.Errorf("%q: %s", input, problem)
		}
	}
	var got map[string]interface{}
	want := []interface{}{"ok"}
	if err := Unmarshal([]byte("first: &build? [ok]\nsecond: *build?\n"), &got); err != nil ||
		!reflect.DeepEqual(got["first"], want) || !reflect.DeepEqual(got["second"], want) {
		t.Fatalf("question-mark anchor = %#v, %v", got, err)
	}
}

func TestBlockScalarBOMBeforeDocument(t *testing.T) {
	d := NewDecoder(strings.NewReader("|\ntext\n\ufeff---\nnext\n"))
	var first, second string
	if err := d.Decode(&first); err != nil || first != "text\n" {
		t.Fatalf("first = %q, %v", first, err)
	}
	if err := d.Decode(&second); err != nil || second != "next" {
		t.Fatalf("second = %q, %v", second, err)
	}
}

func TestUnmarshalIgnoresUnscannedLaterDocuments(t *testing.T) {
	input := append([]byte("---\na: 1\n...\n"+strings.Repeat("x", input_raw_buffer_size*2)), 0xff)
	for _, decode := range []func([]byte, interface{}) error{
		Unmarshal, UnmarshalStrict,
		func(data []byte, out interface{}) error { return UnmarshalForJSON(data, out, false) },
	} {
		var got map[string]int
		if err := decode(input, &got); err != nil || got["a"] != 1 {
			t.Fatalf("first document = %#v, %v", got, err)
		}
	}
}

func TestMarshalMappingKeysIgnorePairOrder(t *testing.T) {
	first := MapSlice{{Key: "a", Value: 1}, {Key: "b", Value: 2}}
	reordered := MapSlice{{Key: "b", Value: 2}, {Key: "a", Value: 1}}
	distinct := MapSlice{{Key: "b", Value: 3}, {Key: "a", Value: 1}}
	if _, err := Marshal(MapSlice{{Key: first, Value: 1}, {Key: reordered, Value: 2}}); err == nil {
		t.Fatal("accepted reordered duplicate mapping keys")
	}
	if _, err := Marshal(MapSlice{{Key: first, Value: 1}, {Key: distinct, Value: 2}}); err != nil {
		t.Fatalf("rejected distinct mapping keys: %v", err)
	}
}
