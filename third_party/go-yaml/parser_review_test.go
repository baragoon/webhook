package yaml

import (
	"strings"
	"testing"
)

func parseReviewEvents(t *testing.T, input string) ([]yaml_event_t, string) {
	t.Helper()

	var parser yaml_parser_t
	yaml_parser_initialize(&parser)
	defer yaml_parser_delete(&parser)
	yaml_parser_set_input_string(&parser, []byte(input))

	var events []yaml_event_t
	for {
		var event yaml_event_t
		if !yaml_parser_parse(&parser, &event) {
			return events, parser.problem
		}
		events = append(events, event)
		if event.typ == yaml_STREAM_END_EVENT {
			return events, ""
		}
	}
}

func TestLocalTagEscapeFollowsDocumentVersion(t *testing.T) {
	input := "%YAML 1.1\n---\n!local%21tag first\n...\n---\n!local%21tag second\n"
	events, problem := parseReviewEvents(t, input)
	if problem != "" {
		t.Fatal(problem)
	}

	var tags []string
	for _, event := range events {
		if event.typ == yaml_SCALAR_EVENT {
			tags = append(tags, string(event.tag))
		}
	}
	if len(tags) != 2 || tags[0] != "!local!tag" || tags[1] != "!local%21tag" {
		t.Fatalf("tags = %#v", tags)
	}
	input = "%YAML 1.1\n%TAG !e! tag:example.com,2020:\n---\n!e!local%21tag value\n"
	events, problem = parseReviewEvents(t, input)
	if problem != "" {
		t.Fatal(problem)
	}
	for _, event := range events {
		if event.typ == yaml_SCALAR_EVENT {
			if string(event.tag) != "tag:example.com,2020:local%21tag" {
				t.Fatalf("named tag = %q", event.tag)
			}
			return
		}
	}
	t.Fatal("missing tagged scalar")
}

func TestPrimaryTagEscapeWithGlobalPrefix(t *testing.T) {
	doc := "%YAML 1.1\n%TAG ! tag:example.com,2020:\n---\n!local%21tag value\n"
	events, problem := parseReviewEvents(t, doc)
	if problem != "" {
		t.Fatal(problem)
	}
	for _, event := range events {
		if event.typ == yaml_SCALAR_EVENT {
			if string(event.tag) != "tag:example.com,2020:local!tag" {
				t.Fatalf("primary tag = %q", event.tag)
			}
			return
		}
	}
	t.Fatal("missing tagged scalar")
}

func TestParserReviewInitialDocumentEndMarkers(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		startImplicit bool
	}{
		{name: "bare initial", input: "value\n", startImplicit: true},
		{name: "explicit initial", input: "---\nvalue\n", startImplicit: false},
		{name: "bare after initial end marker", input: "...\nvalue\n", startImplicit: true},
		{name: "explicit after initial end marker", input: "...\n---\nvalue\n", startImplicit: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, problem := parseReviewEvents(t, tt.input)
			if problem != "" {
				t.Fatalf("parser error: %s", problem)
			}
			documents, scalars := 0, 0
			for _, event := range events {
				if event.typ == yaml_DOCUMENT_START_EVENT {
					documents++
					if event.implicit != tt.startImplicit {
						t.Fatalf("document start implicit = %t, want %t", event.implicit, tt.startImplicit)
					}
				}
				if event.typ == yaml_SCALAR_EVENT {
					scalars++
					if string(event.value) != "value" {
						t.Errorf("scalar = %q", event.value)
					}
				}
			}
			if documents != 1 || scalars != 1 {
				t.Fatalf("got %d documents and %d scalars, want one each", documents, scalars)
			}
		})
	}
}

func TestParserReviewTagDirectiveIndexScopeAndOverrides(t *testing.T) {
	input := "%TAG !! tag:example:first:\n---\n!!item first\n...\n" +
		"---\n!!int 12\n"
	events, problem := parseReviewEvents(t, input)
	if problem != "" {
		t.Fatalf("parser error: %s", problem)
	}

	var tags []string
	for _, event := range events {
		if event.typ == yaml_SCALAR_EVENT && len(event.tag) != 0 {
			tags = append(tags, string(event.tag))
		}
	}
	want := []string{"tag:example:first:item", "tag:yaml.org,2002:int"}
	if len(tags) != len(want) {
		t.Fatalf("tagged scalar tags = %q, want %q", tags, want)
	}
	for i := range want {
		if tags[i] != want[i] {
			t.Fatalf("tagged scalar tags = %q, want %q", tags, want)
		}
	}

	var parser yaml_parser_t
	yaml_parser_initialize(&parser)
	defer yaml_parser_delete(&parser)
	yaml_parser_set_input_string(&parser, []byte("%TAG !! tag:example:custom:\n---\n!!item value\n"))
	for {
		var event yaml_event_t
		if !yaml_parser_parse(&parser, &event) {
			t.Fatalf("parser error: %s", parser.problem)
		}
		if event.typ == yaml_DOCUMENT_START_EVENT {
			if len(parser.tag_directives) != 2 {
				t.Fatalf("parser directives = %#v, want explicit !! followed by default !", parser.tag_directives)
			}
			if string(parser.tag_directives[0].handle) != "!!" ||
				string(parser.tag_directives[0].prefix) != "tag:example:custom:" ||
				string(parser.tag_directives[1].handle) != "!" {
				t.Fatalf("parser directives = %#v, want explicit !! override before default !", parser.tag_directives)
			}
		}
		if event.typ == yaml_STREAM_END_EVENT {
			break
		}
	}
}

func TestParserReviewTagDirectiveDuplicatesAreDocumentScoped(t *testing.T) {
	input := "%TAG !e! tag:example:first:\n%TAG !e! tag:example:duplicate:\n---\nvalue\n"
	_, problem := parseReviewEvents(t, input)
	if !strings.Contains(problem, "found duplicate %TAG directive") {
		t.Fatalf("duplicate directive error = %q, want duplicate %%TAG error", problem)
	}
}
