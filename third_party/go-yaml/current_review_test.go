package yaml

import (
	"strings"
	"testing"
)

type reviewRecursivePointer *reviewRecursivePointer

func TestDecodeRecursivePointerType(t *testing.T) {
	var value reviewRecursivePointer
	if err := Unmarshal([]byte("value"), &value); err == nil || !strings.Contains(err.Error(), "cyclic pointer type") {
		t.Fatalf("recursive pointer error = %v", err)
	}
	var finite **string
	if err := Unmarshal([]byte("value"), &finite); err != nil || finite == nil || *finite == nil || **finite != "value" {
		t.Fatalf("finite pointer = %#v, %v", finite, err)
	}
	value = nil
	if err := Unmarshal([]byte("null"), &value); err != nil || value != nil {
		t.Fatalf("null pointer = %#v, %v", value, err)
	}
}

func TestInlineMapSourceKeyCollisions(t *testing.T) {
	type config struct {
		Extra map[string]string `yaml:",inline"`
	}
	for _, doc := range []string{
		"1: numeric\n'1': quoted\n",
		"1: explicit\n<<: {'1': inherited}\n",
	} {
		var got config
		if err := Unmarshal([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "distinct YAML keys") {
			t.Errorf("%q: %#v, %v", doc, got, err)
		}
	}
	var got config
	if err := Unmarshal([]byte("key: explicit\n<<: {key: inherited}\n"), &got); err != nil || got.Extra["key"] != "explicit" {
		t.Fatalf("same key merge = %#v, %v", got, err)
	}
	if err := Unmarshal([]byte("key: first\nkey: second\n"), &got); err != nil || got.Extra["key"] != "second" {
		t.Fatalf("duplicate key = %#v, %v", got, err)
	}
	if err := UnmarshalStrict([]byte("key: first\nkey: second\n"), &got); err == nil {
		t.Fatal("strict decode accepted duplicate key")
	}
}

func TestExplicitIntegerLeadingZeroIsDecimal(t *testing.T) {
	for _, tt := range []struct {
		scalar string
		want   int
	}{
		{"!!int 012", 12},
		{"!!int 0755", 755},
		{"!!int +0755", 755},
		{"!!int -0755", -755},
		{"!!int 08", 8},
		{"!!int 0x12", 18},
		{"%YAML 1.1\n---\n!!int 012", 10},
	} {
		var got int
		if err := Unmarshal([]byte(tt.scalar), &got); err != nil || got != tt.want {
			t.Errorf("%s = %d, %v; want %d", tt.scalar, got, err, tt.want)
		}
	}
	var got int
	if err := Unmarshal([]byte("010"), &got); err != nil || got != 8 {
		t.Fatalf("legacy implicit integer = %d, %v", got, err)
	}
}

func TestBOMAfterQueuedToken(t *testing.T) {
	var parser yaml_parser_t
	yaml_parser_initialize(&parser)
	defer yaml_parser_delete(&parser)
	yaml_parser_set_input_string(&parser, []byte("x\n\ufeffvalue"))
	if !yaml_parser_update_buffer(&parser, 2) {
		t.Fatal(parser.problem)
	}
	skip(&parser)
	skip_line(&parser)
	parser.tokens_parsed = 1
	parser.tokens = append(parser.tokens, yaml_token_t{typ: yaml_SCALAR_TOKEN})
	parser.last_token = yaml_SCALAR_TOKEN
	if yaml_parser_scan_to_next_token(&parser) || !strings.Contains(parser.problem, "document start") {
		t.Fatalf("BOM after queued token accepted: %q", parser.problem)
	}
}
