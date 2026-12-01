package yaml

import (
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestScannerReviewZeroBlockIndentRemainsResolved(t *testing.T) {
	input := "|\ntext\n  indented\nmore\n"
	var got string
	if err := Unmarshal([]byte(input), &got); err != nil {
		t.Fatalf("unmarshal block scalar: %v", err)
	}
	want := "text\n  indented\nmore\n"
	if got != want {
		t.Fatalf("scalar = %q, want %q", got, want)
	}
}

func TestScannerReviewVerbatimTagEscapeSpelling(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`!<tag:example.org,%2f%C3%A9> value`, "tag:example.org,%2f%C3%A9"},
		{`!example%2f%C3%A9 value`, "example%2f%C3%A9"},
		{`!<tag:example.org,%FF> value`, "tag:example.org,%FF"},
		{`!tag%C0%AF value`, "tag%C0%AF"},
		{`!tag%ED%A0%80 value`, "tag%ED%A0%80"},
		{`!tag%F4%90%80%80 value`, "tag%F4%90%80%80"},
		{`!tag%C3 value`, "tag%C3"},
	}
	for _, tt := range tests {
		tokens, problem := scannerReviewTokens(tt.input)
		if problem != "" {
			t.Errorf("%q: %s", tt.input, problem)
			continue
		}
		var tag *yaml_token_t
		for i := range tokens {
			if tokens[i].typ == yaml_TAG_TOKEN {
				tag = &tokens[i]
				break
			}
		}
		if tag == nil || string(tag.suffix) != tt.want {
			t.Errorf("%q: tag = %#v, want suffix %q", tt.input, tag, tt.want)
		}
	}
}

func TestScannerReviewVerbatimTagEscapesMustBeValid(t *testing.T) {
	for _, input := range []string{
		`!<tag:example.org,%2> value`,
		`!<tag:example.org,%GG> value`,
		`!tag%2X value`,
		`!tag% value`,
	} {
		if _, problem := scannerReviewTokens(input); problem == "" {
			t.Errorf("invalid tag URI escape accepted: %q", input)
		}
	}
}

func TestRepeatedDocumentPrefixBOM(t *testing.T) {
	for _, count := range []int{1, 3} {
		d := NewDecoder(strings.NewReader(strings.Repeat("\ufeff", count) + "---\nvalue\n"))
		var got string
		if err := d.Decode(&got); err != nil || got != "value" {
			t.Fatalf("%d BOMs: %q, %v", count, got, err)
		}
		if err := d.Decode(&got); err != io.EOF {
			t.Fatalf("%d BOMs: second decode = %v, want EOF", count, err)
		}
	}
}

func TestFlowPlainScalarPercentContinuation(t *testing.T) {
	tests := []struct {
		doc    string
		first  interface{}
		second interface{}
	}{
		{"---\n{ matches\n% : 20 }\n...\n---\n# Empty\n...\n", map[interface{}]interface{}{"matches %": 20}, nil},
		{"{first\nsecond: value}\n...\n---\nsecond\n", map[interface{}]interface{}{"first second": "value"}, "second"},
		{"[alpha\n%YAML 1.1, other]\n...\n%YAML 1.1\n---\nsecond\n", []interface{}{"alpha %YAML 1.1", "other"}, "second"},
	}
	for _, tt := range tests {
		for _, reader := range []io.Reader{strings.NewReader(tt.doc), iotest.OneByteReader(strings.NewReader(tt.doc))} {
			decoder := NewDecoder(reader)
			var first, second interface{}
			if err := decoder.Decode(&first); err != nil || !reflect.DeepEqual(first, tt.first) {
				t.Errorf("%q: first = %#v, %v; want %#v", tt.doc, first, err, tt.first)
			}
			if err := decoder.Decode(&second); err != nil || !reflect.DeepEqual(second, tt.second) {
				t.Errorf("%q: second = %#v, %v; want %#v", tt.doc, second, err, tt.second)
			}
			if err := decoder.Decode(&second); err != io.EOF {
				t.Errorf("%q: third decode = %v, want EOF", tt.doc, err)
			}
		}
	}
}

func TestMultilineFlowKeyLimits(t *testing.T) {
	for _, doc := range []string{
		"{first\nsecond\n: value}\n",
		"{\"" + "first\nsecond" + "\": value}\n",
		"{" + strings.Repeat("a", 1024) + "\nsecond: value}\n",
	} {
		var got interface{}
		if err := Unmarshal([]byte(doc), &got); err == nil {
			t.Errorf("accepted invalid key in %q: %#v", doc, got)
		}
	}
}

func TestScannerReviewDottedAnchors(t *testing.T) {
	var got map[string]interface{}
	if err := Unmarshal([]byte("first: &version.1/name [ok]\nsecond: *version.1/name\n"), &got); err != nil {
		t.Fatal(err)
	}
	want := []interface{}{"ok"}
	if !reflect.DeepEqual(got["first"], want) || !reflect.DeepEqual(got["second"], want) {
		t.Fatalf("anchor and alias differ: %#v", got)
	}
}

func TestCompactFlowAliasKeyUsesFullAnchorWhenAvailable(t *testing.T) {
	for _, tt := range []struct {
		doc  string
		key  string
		want string
	}{
		{"a: &key base\nresult: {*key:compact}\n", "base", "compact"},
		{"a: &key base\nb: &key:compact full\nresult: {*key:compact: value}\n", "full", "value"},
		{"a: &key base\nb: &key:deep longer\nresult: {*key:deep:compact}\n", "longer", "compact"},
		{"a: &café base\nresult: {*café:compact}\n", "base", "compact"},
		{"a: &key base\nb: &key:compact full\nresult: {*key:compact}\n", "full", ""},
	} {
		var got struct {
			Result map[string]string `yaml:"result"`
		}
		err := NewDecoder(iotest.OneByteReader(strings.NewReader(tt.doc))).Decode(&got)
		value, exists := got.Result[tt.key]
		if err != nil || !exists || value != tt.want || len(got.Result) != 1 {
			t.Errorf("%q = %#v, %v", tt.doc, got.Result, err)
		}
	}
}

func TestScannerReviewShorthandTagCommas(t *testing.T) {
	for _, input := range []string{"!tag,more value", "!h!tag,more value"} {
		if _, problem := scannerReviewTokens(input); problem == "" {
			t.Errorf("accepted unescaped comma in %q", input)
		}
	}
	for _, input := range []string{"!tag%2Cmore value", "!<tag:example.org,2026:item> value", "[!tag value, other]"} {
		if _, problem := scannerReviewTokens(input); problem != "" {
			t.Errorf("%q: %s", input, problem)
		}
	}
}

func TestScannerReviewBlockScalarDocumentMarkers(t *testing.T) {
	for _, marker := range []string{"---", "..."} {
		for _, suffix := range []string{"", "\n"} {
			decoder := NewDecoder(strings.NewReader("|\ntext\n" + marker + suffix))
			var got string
			if err := decoder.Decode(&got); err != nil || got != "text\n" {
				t.Errorf("%q%s: first document = %q, %v", marker, suffix, got, err)
			}

			err := decoder.Decode(&got)
			if marker == "..." && err != io.EOF {
				t.Errorf("end marker: got %v, want EOF", err)
			}
			if marker == "---" && (err != nil || got != "") {
				t.Errorf("start marker: second document = %q, %v", got, err)
			}
		}
	}
	var got string
	if err := Unmarshal([]byte("|\ntext\n  ---\n  ...\n"), &got); err != nil || got != "text\n  ---\n  ...\n" {
		t.Errorf("indented markers = %q, %v", got, err)
	}
}
