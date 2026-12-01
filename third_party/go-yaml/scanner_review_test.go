package yaml

import (
	"reflect"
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
	for _, token := range tokens {
		if token.typ == yaml_TAG_TOKEN && string(token.suffix) != "tag:example.org,2026:item" {
			t.Fatalf("tag before separated comment = %q", token.suffix)
		}
	}
}

func TestScannerReviewBOMBoundaries(t *testing.T) {
	for _, input := range []string{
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
}

func TestScannerReviewBlockScalarIndentationAndMarkers(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"---\n|\ntext\n", "text\n"},
		{"---\n|\n---\nnext\n", ""},
		{"- |\n  text\n    nested\n- done\n", "text\n  nested\n"},
		{"outer:\n  value: |\n    text\n  sibling: done\n", "text\n"},
	}
	for _, tt := range tests {
		var got interface{}
		if err := Unmarshal([]byte(tt.input), &got); err != nil {
			t.Errorf("%q: %v", tt.input, err)
			continue
		}
		switch value := got.(type) {
		case string:
			if value != tt.want {
				t.Errorf("%q: scalar = %q, want %q", tt.input, value, tt.want)
			}
		case []interface{}:
			if len(value) != 2 || value[0] != tt.want {
				t.Errorf("%q: sequence = %#v", tt.input, value)
			}
		case map[interface{}]interface{}:
			if value["outer"].(map[interface{}]interface{})["value"] != tt.want {
				t.Errorf("%q: mapping = %#v", tt.input, value)
			}
		default:
			t.Errorf("%q: unexpected result %#v", tt.input, got)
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
