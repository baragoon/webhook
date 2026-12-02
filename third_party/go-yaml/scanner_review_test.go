package yaml

import (
	"reflect"
	"strings"
	"testing"
)

func scannerReviewTokens(input string) ([]yaml_token_t, string) {
	var parser yaml_parser_t
	yaml_parser_initialize(&parser)
	defer yaml_parser_delete(&parser)
	yaml_parser_set_input_string(&parser, []byte(input))

	var tokens []yaml_token_t
	for {
		if !yaml_parser_fetch_more_tokens(&parser) {
			return tokens, parser.problem
		}
		token := *peek_token(&parser)
		tokens = append(tokens, token)
		skip_token(&parser)
		if token.typ == yaml_STREAM_END_TOKEN {
			return tokens, ""
		}
	}
}

func TestScannerReviewTagURIHashAndComment(t *testing.T) {
	tokens, problem := scannerReviewTokens("!<tag:example.org,2026:item#fragment> value")
	if problem != "" {
		t.Fatalf("scan tag URI with fragment: %s", problem)
	}
	var tag *yaml_token_t
	for i := range tokens {
		if tokens[i].typ == yaml_TAG_TOKEN {
			tag = &tokens[i]
			break
		}
	}
	if tag == nil || string(tag.suffix) != "tag:example.org,2026:item#fragment" {
		t.Fatalf("tag token = %#v", tag)
	}

	tokens, problem = scannerReviewTokens("!<tag:example.org,2026:item> # comment\nvalue")
	if problem != "" {
		t.Fatalf("scan comment after tag: %s", problem)
	}
	tag = nil
	tagIndex := -1
	for i := range tokens {
		if tokens[i].typ == yaml_TAG_TOKEN {
			tag = &tokens[i]
			tagIndex = i
			break
		}
	}
	if tag == nil || string(tag.suffix) != "tag:example.org,2026:item" {
		t.Fatalf("tag before separated comment = %#v", tag)
	}
	if tagIndex+3 != len(tokens) || tokens[tagIndex+1].typ != yaml_SCALAR_TOKEN ||
		string(tokens[tagIndex+1].value) != "value" || tokens[tagIndex+2].typ != yaml_STREAM_END_TOKEN {
		t.Fatalf("tokens after tag = %#v", tokens[tagIndex+1:])
	}
}

func TestScannerReviewBOMBoundaries(t *testing.T) {
	for _, input := range []string{
		"# leading comment\n\n\ufefffirst\n",
		"\ufeff---\nfirst\n",
		"\ufeff%YAML 1.1\n---\nfirst\n",
		"first\n\ufeff%YAML 1.1\n---\nsecond\n",
		"first\n...\n\ufeff%YAML 1.1\n---\nsecond\n",
		"first\n...\n\ufeff---\nsecond\n",
	} {
		if _, problem := scannerReviewTokens(input); problem != "" {
			t.Errorf("valid BOM boundary %q: %s", input, problem)
		}
	}

	for _, input := range []string{
		"%YAML 1.1\n\ufeff---\nfirst\n",
		"foo\ufeffbar",
	} {
		if _, problem := scannerReviewTokens(input); problem == "" {
			t.Errorf("invalid BOM placement accepted: %q", input)
		}
	}
	if _, problem := scannerReviewTokens("&anchor\n\ufeffvalue\n"); !strings.Contains(problem, "expected document start after byte order mark") {
		t.Errorf("BOM after anchor: got %q, want a document start error", problem)
	}
}

func TestScannerReviewBlockScalarIndentationAndMarkers(t *testing.T) {
	tests := []struct {
		input string
		want  interface{}
	}{
		{"---\n|\ntext\n", "text\n"},
		{"---\n|\n---\nnext\n", ""},
		{"- |\n  text\n    nested\n- done\n", []interface{}{"text\n  nested\n", "done"}},
		{"outer:\n  value: |\n    text\n  sibling: done\n", map[interface{}]interface{}{"outer": map[interface{}]interface{}{"value": "text\n", "sibling": "done"}}},
	}
	for _, tt := range tests {
		var got interface{}
		if err := Unmarshal([]byte(tt.input), &got); err != nil {
			t.Errorf("%q: %v", tt.input, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %#v, want %#v", tt.input, got, tt.want)
		}
	}
}

func TestScannerReviewCompactFlowMappingTokens(t *testing.T) {
	tokens, problem := scannerReviewTokens(`{"key":"value"}`)
	if problem != "" {
		t.Fatal(problem)
	}
	var got []yaml_token_type_t
	for _, token := range tokens {
		got = append(got, token.typ)
	}
	want := []yaml_token_type_t{
		yaml_STREAM_START_TOKEN,
		yaml_FLOW_MAPPING_START_TOKEN,
		yaml_KEY_TOKEN,
		yaml_SCALAR_TOKEN,
		yaml_VALUE_TOKEN,
		yaml_SCALAR_TOKEN,
		yaml_FLOW_MAPPING_END_TOKEN,
		yaml_STREAM_END_TOKEN,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("token types = %#v, want %#v", got, want)
	}

	var value map[string]string
	if err := Unmarshal([]byte(`{"key":"value"}`), &value); err != nil || value["key"] != "value" {
		t.Fatalf("decoded mapping = %#v, %v", value, err)
	}
}
