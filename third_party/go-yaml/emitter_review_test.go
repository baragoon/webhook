package yaml

import (
	"strings"
	"testing"
)

func TestEmitterReviewClearsDocumentTagDirectives(t *testing.T) {
	e := newEncoder()
	defer e.destroy()
	e.init()

	directives := []yaml_tag_directive_t{{
		handle: []byte("!example!"),
		prefix: []byte("tag:example.org,2026:"),
	}}
	yaml_document_start_event_initialize(&e.event, nil, directives, true)
	e.emit()
	yaml_scalar_event_initialize(&e.event, nil, nil, []byte("value"), true, false, yaml_PLAIN_SCALAR_STYLE)
	e.emit()
	found := false
	for _, directive := range e.emitter.tag_directives {
		if string(directive.handle) == "!example!" && string(directive.prefix) == "tag:example.org,2026:" {
			found = true
		}
	}
	if !found {
		t.Fatalf("custom tag directive not active: %#v", e.emitter.tag_directives)
	}
	yaml_document_end_event_initialize(&e.event, true)
	e.emit()

	if len(e.emitter.tag_directives) != 0 {
		t.Fatalf("tag directives remain active: %#v", e.emitter.tag_directives)
	}
	for i, directive := range e.emitter.tag_directives[:cap(e.emitter.tag_directives)] {
		if directive.handle != nil || directive.prefix != nil {
			t.Fatalf("directive %d retained references after document end: %#v", i, directive)
		}
	}
}

func TestEmitterReviewPreservesNonspecificTag(t *testing.T) {
	input := []byte("! 12\n")
	var parser yaml_parser_t
	if !yaml_parser_initialize(&parser) {
		t.Fatal("could not initialize parser")
	}
	defer yaml_parser_delete(&parser)
	yaml_parser_set_input_string(&parser, input)

	var emitter yaml_emitter_t
	yaml_emitter_initialize(&emitter)
	defer yaml_emitter_delete(&emitter)
	var output []byte
	yaml_emitter_set_output_string(&emitter, &output)

	for {
		var event yaml_event_t
		if !yaml_parser_parse(&parser, &event) {
			t.Fatalf("could not parse input: %s", parser.problem)
		}
		typ := event.typ
		if !yaml_emitter_emit(&emitter, &event) {
			t.Fatalf("could not emit parser event: %s", emitter.problem)
		}
		yaml_event_delete(&event)
		if typ == yaml_STREAM_END_EVENT {
			break
		}
	}

	if !strings.Contains(string(output), "! 12") {
		t.Fatalf("output lost the explicit non-specific tag: %q", output)
	}
	var decoded interface{}
	if err := Unmarshal(output, &decoded); err != nil || decoded != "12" {
		t.Fatalf("round-trip decoded %#v, %v; output %q", decoded, err, output)
	}
}

func TestEmitterReviewRejectsInvalidUTF8TagWithoutPanic(t *testing.T) {
	e := newEncoder()
	defer e.destroy()
	e.init()
	yaml_document_start_event_initialize(&e.event, nil, nil, true)
	e.emit()
	yaml_scalar_event_initialize(&e.event, nil, []byte{0xc2}, []byte("value"), false, false, yaml_PLAIN_SCALAR_STYLE)

	if yaml_emitter_emit(&e.emitter, &e.event) {
		t.Fatal("invalid UTF-8 tag was accepted")
	}
	if e.emitter.problem == "" {
		t.Fatal("invalid UTF-8 tag did not set an emitter error")
	}
}

func TestEmitterRejectsInvalidUTF8Scalar(t *testing.T) {
	for _, value := range [][]byte{
		{0xc2},
		{0xed},
		{0xef, 0xbb},
		{0xf0, 0x9f, 0x98},
		{0xc2, 'x'},
	} {
		t.Run(string(value), func(t *testing.T) {
			e := newEncoder()
			defer e.destroy()
			e.init()
			yaml_document_start_event_initialize(&e.event, nil, nil, true)
			e.emit()
			yaml_scalar_event_initialize(&e.event, nil, nil, value, true, true, yaml_PLAIN_SCALAR_STYLE)
			if yaml_emitter_emit(&e.emitter, &e.event) || !strings.Contains(e.emitter.problem, "valid UTF-8") {
				t.Fatalf("invalid scalar accepted or unexpected error: %q", e.emitter.problem)
			}

			encoded, err := Marshal(string(value))
			if err != nil || !strings.Contains(string(encoded), "!!binary") {
				t.Fatalf("binary encoding = %q, %v", encoded, err)
			}
			var decoded string
			if err := Unmarshal(encoded, &decoded); err != nil || decoded != string(value) {
				t.Fatalf("binary round trip = %q, %v", decoded, err)
			}
		})
	}
}

func TestEmitterReviewPreservesTagHandleValidation(t *testing.T) {
	emitter := &yaml_emitter_t{}
	emitter.tag_directives = append(emitter.tag_directives, default_tag_directives...)
	if !yaml_emitter_analyze_tag(emitter, []byte("!custom")) {
		t.Fatalf("could not analyze local shorthand: %s", emitter.problem)
	}
	if string(emitter.tag_data.handle) != "!" || string(emitter.tag_data.suffix) != "custom" {
		t.Fatalf("local shorthand parsed as handle %q and suffix %q", emitter.tag_data.handle, emitter.tag_data.suffix)
	}

	emitter.tag_data.handle = nil
	emitter.tag_data.suffix = nil
	directive := &yaml_tag_directive_t{
		handle: []byte("!bad handle!"),
		prefix: []byte("tag:example.org,2026:"),
	}
	if yaml_emitter_analyze_tag_directive(emitter, directive) {
		t.Fatal("invalid tag handle was accepted")
	}
}

func TestEmitterRejectsInvalidUTF8TagDirectivePrefix(t *testing.T) {
	for _, prefix := range [][]byte{{0xc2}, {'!', 0xef, 0xbb}, {'!', 0xff}} {
		emitter := &yaml_emitter_t{}
		directive := &yaml_tag_directive_t{handle: []byte("!e!"), prefix: prefix}
		if yaml_emitter_analyze_tag_directive(emitter, directive) || !strings.Contains(emitter.problem, "UTF-8") {
			t.Errorf("prefix %q: error = %q", prefix, emitter.problem)
		}
	}
}

func TestEmitterPreservesTagSuffixIdentity(t *testing.T) {
	const prefix = "tag:example.org,2024:"
	for _, tc := range []struct {
		tag  string
		want string
	}{
		{prefix + "a,b", "!<" + prefix + "a,b>"},
		{prefix + "a[b", "!<" + prefix + "a[b>"},
		{prefix + "a]b", "!<" + prefix + "a]b>"},
		{prefix + "plain", "!e!plain"},
		{"!a,b%2f#fragment", "!<!a,b%2f#fragment>"},
		{"!plain", "!plain"},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			for _, style := range []yaml_sequence_style_t{yaml_BLOCK_SEQUENCE_STYLE, yaml_FLOW_SEQUENCE_STYLE} {
				e := newEncoder()
				defer e.destroy()
				e.init()
				directives := []yaml_tag_directive_t{{handle: []byte("!e!"), prefix: []byte(prefix)}}
				yaml_document_start_event_initialize(&e.event, nil, directives, true)
				e.emit()
				yaml_sequence_start_event_initialize(&e.event, nil, nil, true, style)
				e.emit()
				yaml_scalar_event_initialize(&e.event, nil, []byte(tc.tag), []byte("value"), false, false, yaml_PLAIN_SCALAR_STYLE)
				e.emit()
				yaml_sequence_end_event_initialize(&e.event)
				e.emit()
				yaml_document_end_event_initialize(&e.event, true)
				e.emit()
				e.finish()

				if !strings.Contains(string(e.out), tc.want+" value") {
					t.Errorf("style %v: output %q does not contain %q before value", style, e.out, tc.want)
				}
				events, problem := parseReviewEvents(t, string(e.out))
				var parsedTag string
				for _, event := range events {
					if event.typ == yaml_SCALAR_EVENT && string(event.value) == "value" {
						parsedTag = string(event.tag)
					}
				}
				if problem != "" || parsedTag != tc.tag {
					t.Errorf("style %v: parsed tag %q, want %q; problem %q; output %q", style, parsedTag, tc.tag, problem, e.out)
				}
			}
		})
	}
}

func TestEmitterReviewTrailingNewlineInSingleQuotedScalar(t *testing.T) {
	e := newEncoder()
	defer e.destroy()
	e.init()
	yaml_document_start_event_initialize(&e.event, nil, nil, true)
	e.emit()
	yaml_sequence_start_event_initialize(&e.event, nil, nil, true, yaml_BLOCK_SEQUENCE_STYLE)
	e.emit()
	yaml_scalar_event_initialize(&e.event, nil, nil, []byte("line\n"), false, true, yaml_SINGLE_QUOTED_SCALAR_STYLE)
	e.emit()
	yaml_sequence_end_event_initialize(&e.event)
	e.emit()
	yaml_document_end_event_initialize(&e.event, true)
	e.emit()
	e.finish()

	if got, want := string(e.out), "- 'line\n\n  '\n"; got != want {
		t.Fatalf("output = %q; want correctly indented closing quote %q", got, want)
	}
	var decoded []string
	if err := Unmarshal(e.out, &decoded); err != nil || len(decoded) != 1 || decoded[0] != "line\n" {
		t.Fatalf("round-trip decoded %q, %v; output %q", decoded, err, e.out)
	}
}

func TestEmitterReviewEmptyScalarsRespectBlockAndFlowContexts(t *testing.T) {
	for _, style := range []yaml_sequence_style_t{yaml_BLOCK_SEQUENCE_STYLE, yaml_FLOW_SEQUENCE_STYLE} {
		e := newEncoder()
		e.init()
		yaml_document_start_event_initialize(&e.event, nil, nil, true)
		e.emit()
		yaml_sequence_start_event_initialize(&e.event, nil, nil, true, style)
		e.emit()
		yaml_scalar_event_initialize(&e.event, nil, nil, []byte("null"), true, false, yaml_ANY_SCALAR_STYLE)
		e.emit()
		yaml_scalar_event_initialize(&e.event, nil, nil, nil, true, false, yaml_ANY_SCALAR_STYLE)
		e.emit()
		yaml_scalar_event_initialize(&e.event, nil, nil, nil, false, true, yaml_SINGLE_QUOTED_SCALAR_STYLE)
		e.emit()
		yaml_scalar_event_initialize(&e.event, []byte("empty"), nil, nil, true, false, yaml_ANY_SCALAR_STYLE)
		e.emit()
		yaml_sequence_end_event_initialize(&e.event)
		e.emit()
		yaml_document_end_event_initialize(&e.event, true)
		e.emit()
		e.finish()

		var decoded []interface{}
		if err := Unmarshal(e.out, &decoded); err != nil {
			t.Fatalf("style %v: could not parse emitted sequence %q: %v", style, e.out, err)
		}
		if len(decoded) != 4 || decoded[0] != nil || decoded[1] != nil || decoded[2] != "" || decoded[3] != nil {
			t.Errorf("style %v: decoded %#v from %q, want [nil, nil, \"\", nil]", style, decoded, e.out)
		}
		e.destroy()
	}
}

func TestEmitterReviewEmptyMappingKeysAndValues(t *testing.T) {
	tests := []struct {
		name        string
		style       yaml_mapping_style_t
		quotedKey   bool
		quotedValue bool
		key         []byte
		value       []byte
		wantKey     interface{}
		wantValue   interface{}
		wantOutput  string
	}{
		{"block omitted key", yaml_BLOCK_MAPPING_STYLE, false, false, nil, []byte("value"), nil, "value", "? \n: value\n"},
		{"flow omitted key", yaml_FLOW_MAPPING_STYLE, false, false, nil, []byte("value"), nil, "value", "{: value}\n"},
		{"flow omitted value", yaml_FLOW_MAPPING_STYLE, false, false, []byte("key"), nil, "key", nil, "{key: }\n"},
		{"block quoted empty key and value", yaml_BLOCK_MAPPING_STYLE, true, true, nil, nil, "", "", "'': ''\n"},
		{"flow quoted empty key and value", yaml_FLOW_MAPPING_STYLE, true, true, nil, nil, "", "", "{'': ''}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEncoder()
			defer e.destroy()
			e.init()
			yaml_document_start_event_initialize(&e.event, nil, nil, true)
			e.emit()
			yaml_mapping_start_event_initialize(&e.event, nil, nil, true, tt.style)
			e.emit()

			if tt.quotedKey {
				yaml_scalar_event_initialize(&e.event, nil, nil, tt.key, false, true, yaml_SINGLE_QUOTED_SCALAR_STYLE)
			} else {
				yaml_scalar_event_initialize(&e.event, nil, nil, tt.key, true, false, yaml_ANY_SCALAR_STYLE)
			}
			e.emit()
			if tt.quotedValue {
				yaml_scalar_event_initialize(&e.event, nil, nil, tt.value, false, true, yaml_SINGLE_QUOTED_SCALAR_STYLE)
			} else {
				yaml_scalar_event_initialize(&e.event, nil, nil, tt.value, true, false, yaml_ANY_SCALAR_STYLE)
			}
			e.emit()
			yaml_mapping_end_event_initialize(&e.event)
			e.emit()
			yaml_document_end_event_initialize(&e.event, true)
			e.emit()
			e.finish()

			var decoded map[interface{}]interface{}
			if string(e.out) != tt.wantOutput {
				t.Fatalf("output = %q; want %q", e.out, tt.wantOutput)
			}
			if err := Unmarshal(e.out, &decoded); err != nil {
				t.Fatalf("could not parse output %q: %v", e.out, err)
			}
			if got, ok := decoded[tt.wantKey]; !ok || got != tt.wantValue {
				t.Fatalf("decoded %#v from %q; key %#v = %#v (present %t)", decoded, e.out, tt.wantKey, got, ok)
			}
		})
	}
}
