package yaml

import (
	"reflect"
	"strings"
	"testing"
)

func TestDocumentStartMarkers(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		documents int
		wantError bool
	}{
		{"empty stream", "", 0, false},
		{"initial implicit", "first\n", 1, false},
		{"explicit documents", "---\nfirst\n...\n---\nsecond\n", 2, false},
		{"implicit then explicit", "first\n...\n---\nsecond\n", 2, false},
		{"extra end markers", "first\n...\n...\n---\nsecond\n", 2, false},
		{"explicit then implicit", "---\nfirst\n...\nsecond\n", 2, false},
		{"implicit then implicit", "first\n...\nsecond\n", 2, false},
		{"extra end then implicit", "first\n...\n...\nsecond\n", 2, false},
		{"reserved directive without start", "first\n...\n%FOO bar\nsecond\n", 1, true},
		{"reserved directive with start", "first\n...\n%FOO bar\n---\nsecond\n", 2, false},
		{"bare without end", "{first: one}\n{second: two}\n", 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var parser yaml_parser_t
			yaml_parser_initialize(&parser)
			defer yaml_parser_delete(&parser)
			yaml_parser_set_input_string(&parser, []byte(tt.input))

			documents := 0
			for {
				var event yaml_event_t
				if !yaml_parser_parse(&parser, &event) {
					if !tt.wantError || parser.problem != "did not find expected <document start>" {
						t.Fatalf("unexpected parser error: %s", parser.problem)
					}
					break
				}
				if event.typ == yaml_DOCUMENT_START_EVENT {
					documents++
				}
				if event.typ == yaml_STREAM_END_EVENT {
					if tt.wantError {
						t.Fatal("expected parser error")
					}
					break
				}
			}

			if documents != tt.documents {
				t.Errorf("got %d documents, want %d", documents, tt.documents)
			}
		})
	}
}
func TestDirectiveRequiresExplicitPreviousDocumentEnd(t *testing.T) {
	for _, directive := range []string{"%FOO bar", "%YAML 1.1", "%TAG !e! tag:example.com,2020:"} {
		for _, end := range []string{"", "...\n"} {
			decoder := NewDecoder(strings.NewReader("{first: 1}\n" + end + directive + "\n---\nsecond\n"))
			var value interface{}
			if err := decoder.Decode(&value); err != nil || !reflect.DeepEqual(value, map[interface{}]interface{}{"first": 1}) {
				t.Fatalf("%q %q first = %#v, %v", directive, end, value, err)
			}
			err := decoder.Decode(&value)
			if end == "" {
				if err == nil || !strings.Contains(err.Error(), "explicit document end") {
					t.Errorf("%q without end: %v", directive, err)
				}
			} else if err != nil || value != "second" {
				t.Errorf("%q with end = %#v, %v", directive, value, err)
			}
		}
	}
}

func TestYAML11AllowsDirectivesWithoutPreviousEnd(t *testing.T) {
	for _, directive := range []string{"%FOO bar", "%YAML 1.1", "%TAG !e! tag:example.com,2020:"} {
		for _, first := range []string{"{first: 1}", "first"} {
			doc := "%YAML 1.1\n---\n" + first + "\n" + directive + "\n---\nsecond\n"
			decoder := NewDecoder(strings.NewReader(doc))
			var value interface{}
			if err := decoder.Decode(&value); err != nil {
				t.Fatalf("%q: first = %#v, %v", doc, value, err)
			}
			if first == "first" && value != "first" || first != "first" && !reflect.DeepEqual(value, map[interface{}]interface{}{"first": 1}) {
				t.Fatalf("%q: first = %#v", doc, value)
			}
			if err := decoder.Decode(&value); err != nil || value != "second" {
				t.Fatalf("%q: second = %#v, %v", doc, value, err)
			}
		}
	}
}

func TestDirectiveGuardResetsAfterYAML11Document(t *testing.T) {
	doc := "%YAML 1.1\n---\n{first: 1}\n---\n{second: 2}\n%FOO bar\n---\nthird\n"
	decoder := NewDecoder(strings.NewReader(doc))
	var value map[string]int
	for _, want := range []map[string]int{{"first": 1}, {"second": 2}} {
		value = nil
		if err := decoder.Decode(&value); err != nil || !reflect.DeepEqual(value, want) {
			t.Fatalf("got %#v, %v; want %#v", value, err, want)
		}
	}
	if err := decoder.Decode(&value); err == nil || !strings.Contains(err.Error(), "explicit document end") {
		t.Fatalf("unversioned document followed by directive: %v", err)
	}
}
