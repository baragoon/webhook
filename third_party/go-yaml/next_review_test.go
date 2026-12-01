package yaml

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTypeErrorExcerptPreservesUTF8(t *testing.T) {
	var value int
	err := Unmarshal([]byte("aaaaaa€longer"), &value)
	if err == nil || !utf8.ValidString(err.Error()) || !strings.Contains(err.Error(), "aaaaaa...") {
		t.Fatalf("type error = %v", err)
	}
}

func TestExplicitIntegerResolutionErrors(t *testing.T) {
	for _, tt := range []struct {
		input, want string
	}{
		{"!!int 18446744073709551616", "integer out of range"},
		{"!!int invalid", "cannot decode !!str `invalid` as a !!int"},
	} {
		var got interface{}
		if err := Unmarshal([]byte(tt.input), &got); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want %q", tt.input, err, tt.want)
		}
	}
}

func TestDeclaredFieldRejectsDistinctSourceKeys(t *testing.T) {
	type config struct {
		Value string `yaml:"1"`
	}
	var got config
	if err := Unmarshal([]byte("!!int 1: first\n!!str 1: second\n"), &got); err == nil || !strings.Contains(err.Error(), "distinct YAML keys") {
		t.Fatalf("distinct keys: %#v, %v", got, err)
	}
	if err := Unmarshal([]byte("1: first\n1: second\n"), &got); err != nil || got.Value != "second" {
		t.Fatalf("repeated key: %#v, %v", got, err)
	}
}

func TestDeclaredFieldMergeRejectsDistinctSourceKeys(t *testing.T) {
	type config struct {
		Value string `yaml:"1"`
	}
	for _, decode := range []func([]byte, interface{}) error{Unmarshal, UnmarshalStrict} {
		for _, doc := range []string{
			"!!int 1: explicit\n<<: { !!str 1: inherited }\n",
			"!!str 1: explicit\n<<: { !!int 1: inherited }\n",
		} {
			var got config
			if err := decode([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "distinct YAML keys") {
				t.Errorf("%q: %#v, %v", doc, got, err)
			}
		}
		var got config
		if err := decode([]byte("1: explicit\n<<: {1: inherited}\n"), &got); err != nil || got.Value != "explicit" {
			t.Errorf("same source key: %#v, %v", got, err)
		}
	}
}

func TestStructMergeUsesSourceKeyIdentity(t *testing.T) {
	type config struct {
		First  string `yaml:"01"`
		Second string `yaml:"1"`
		Other  string `yaml:"other"`
	}
	doc := "01: explicit\n<<: {1: inherited, other: retained}\n"
	for _, decode := range []func([]byte, interface{}) error{Unmarshal, UnmarshalStrict} {
		var got config
		if err := decode([]byte(doc), &got); err != nil || got.First != "explicit" || got.Second != "" || got.Other != "retained" {
			t.Errorf("decoded = %#v, error = %v", got, err)
		}
		var inline struct {
			Extra map[string]string `yaml:",inline"`
		}
		if err := decode([]byte(doc), &inline); err != nil || !reflect.DeepEqual(inline.Extra, map[string]string{"01": "explicit", "other": "retained"}) {
			t.Errorf("inline = %#v, error = %v", inline, err)
		}
	}
	var strict struct {
		First string `yaml:"01"`
		Other string `yaml:"other"`
	}
	if err := UnmarshalStrict([]byte(doc), &strict); err != nil || strict.First != "explicit" || strict.Other != "retained" {
		t.Errorf("unknown spelling of shadowed key = %#v, %v", strict, err)
	}
}

func TestShadowedMergeKeysDoNotOccupyDestinations(t *testing.T) {
	doc := "01: first\n'1': second\n<<: {1: shadowed}\n"
	for _, decode := range []func([]byte, interface{}) error{Unmarshal, UnmarshalStrict} {
		var declared struct {
			First  string `yaml:"01"`
			Second string `yaml:"1"`
		}
		if err := decode([]byte(doc), &declared); err != nil || declared.First != "first" || declared.Second != "second" {
			t.Errorf("declared = %#v, %v", declared, err)
		}
		var inline struct {
			Extra map[string]string `yaml:",inline"`
		}
		if err := decode([]byte(doc), &inline); err != nil || !reflect.DeepEqual(inline.Extra, map[string]string{"01": "first", "1": "second"}) {
			t.Errorf("inline = %#v, %v", inline, err)
		}
	}
}

func TestNestedTimestampKeyIdentitySpelling(t *testing.T) {
	doc := "? {2001-01-01T00:00:00Z: value}\n: first\n? {2000-12-31T19:00:00-05:00: value}\n: second\n"
	var got MapSlice
	want := MapSlice{
		{Key: MapSlice{{Key: "2001-01-01T00:00:00Z", Value: "value"}}, Value: "first"},
		{Key: MapSlice{{Key: "2000-12-31T19:00:00-05:00", Value: "value"}}, Value: "second"},
	}
	if err := UnmarshalWithStringTimestampKeys([]byte(doc), &got, true); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("timestamp spellings: %#v, %v", got, err)
	}
	got = nil
	if err := UnmarshalStrict([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "already set") {
		t.Fatalf("ordinary timestamp identities: %#v, %v", got, err)
	}
}

func TestDuplicateKeyErrorUsesSourceKey(t *testing.T) {
	for _, out := range []interface{}{new(map[string]int), new(struct {
		Value int `yaml:"value"`
	})} {
		err := UnmarshalStrict([]byte("value: 1\nvalue: 2\n"), out)
		if err == nil || !strings.Contains(err.Error(), `key "value" already set`) || strings.Contains(err.Error(), "sourceYAML") {
			t.Errorf("duplicate diagnostic = %v", err)
		}
	}
}

func TestDuplicateKeyErrorUsesKeyLine(t *testing.T) {
	doc := "? value\n: first\n? value\n: second\n"
	for _, out := range []interface{}{new(map[string]string), new(MapSlice), new(struct {
		Value string `yaml:"value"`
	}), new(struct {
		Extra map[string]string `yaml:",inline"`
	})} {
		err := UnmarshalStrict([]byte(doc), out)
		if err == nil || !strings.Contains(err.Error(), "line 3: key") {
			t.Errorf("%T duplicate error = %v", out, err)
		}
	}
	var sameLine map[string]string
	err := UnmarshalStrict([]byte("value: first\nvalue: second\n"), &sameLine)
	if err == nil || !strings.Contains(err.Error(), "line 2: key") {
		t.Fatalf("same-line duplicate error = %v", err)
	}
}

func TestPermissiveStringMapNullKeyIdentity(t *testing.T) {
	var got map[string]string
	if err := Unmarshal([]byte("~: first\nnull: second\n"), &got); err != nil || !reflect.DeepEqual(got, map[string]string{"": "second"}) {
		t.Fatalf("null keys = %#v, %v", got, err)
	}
	for _, doc := range []string{"~: first\n'': second\n", "'': first\nnull: second\n"} {
		got = nil
		if err := Unmarshal([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "distinct YAML keys") {
			t.Errorf("%q = %#v, %v", doc, got, err)
		}
	}
}

func TestReservedDirectiveAndBOM(t *testing.T) {
	var value string
	for _, directive := range []string{"%FOO:BAR", "%FOO/BAR"} {
		if err := Unmarshal([]byte(directive+" example\n---\nvalue\n"), &value); err != nil || value != "value" {
			t.Fatalf("reserved directive %s = %q, %v", directive, value, err)
		}
	}
	if err := Unmarshal([]byte("%FOO bar\n\ufeff---\nvalue\n"), &value); err == nil || !strings.Contains(err.Error(), "after directive") {
		t.Fatalf("BOM after directive = %v", err)
	}
}

func TestBOMInsideAnchorName(t *testing.T) {
	for _, doc := range []string{
		"a: &build\ufeffblue value\n",
		"a: &build value\nb: *build\ufeffblue\n",
	} {
		var got interface{}
		if err := Unmarshal([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "BOM in anchor or alias name") {
			t.Errorf("accepted BOM in anchor or alias %q: %#v, %v", doc, got, err)
		}
	}
	var got map[string]string
	if err := Unmarshal([]byte("a: &build:blue value\nb: *build:blue\n"), &got); err != nil || got["b"] != "value" {
		t.Fatalf("punctuated anchor = %#v, %v", got, err)
	}
}

func TestNELFollowsDocumentVersion(t *testing.T) {
	var value string
	if err := Unmarshal([]byte("|\n  first\u0085second\n"), &value); err != nil || value != "first\u0085second\n" {
		t.Fatalf("literal = %q, %v", value, err)
	}

	var mapping map[string]int
	doc := "%YAML 1.1\n---\na: 1 # comment\u0085b: 2\n"
	if err := Unmarshal([]byte(doc), &mapping); err != nil || !reflect.DeepEqual(mapping, map[string]int{"a": 1, "b": 2}) {
		t.Fatalf("YAML 1.1 comment = %#v, %v", mapping, err)
	}
	doc = "%YAML 1.1\u0085---\u0085a: 1\u0085b: 2\u0085"
	mapping = nil
	if err := NewDecoder(strings.NewReader(doc)).Decode(&mapping); err != nil || !reflect.DeepEqual(mapping, map[string]int{"a": 1, "b": 2}) {
		t.Fatalf("YAML 1.1 NEL lines = %#v, %v", mapping, err)
	}
	if err := Unmarshal([]byte("%YAML 1.1\n---\n|\n  first\u0085  second\n"), &value); err != nil || value != "first\nsecond\n" {
		t.Fatalf("YAML 1.1 literal = %q, %v", value, err)
	}
	decoder := NewDecoder(strings.NewReader("%YAML 1.1\r\n---\r\nfirst\r\n...\r\n---\r\nfirst\u0085second\n"))
	if err := decoder.Decode(&value); err != nil || value != "first" {
		t.Fatalf("YAML 1.1 CRLF = %q, %v", value, err)
	}
	if err := decoder.Decode(&value); err != nil || value != "first\u0085second" {
		t.Fatalf("unversioned NEL = %q, %v", value, err)
	}
}

type inlinePrivate struct {
	Extra map[string]string `yaml:",inline"`
}

func TestOmitEmptyChecksPrivateInlineFields(t *testing.T) {
	type nested struct {
		inlinePrivate `yaml:",inline"`
	}
	type outer struct {
		Nested nested `yaml:"nested,omitempty"`
	}
	for _, tt := range []struct {
		value outer
		want  bool
	}{
		{outer{}, false},
		{outer{Nested: nested{inlinePrivate{Extra: map[string]string{"key": "value"}}}}, true},
	} {
		data, err := Marshal(tt.value)
		if err != nil || strings.Contains(string(data), "nested:") != tt.want {
			t.Errorf("marshal = %q, %v; want nested=%t", data, err, tt.want)
		}
	}
}

func TestOmitEmptySkipsIgnoredPrivateInlineField(t *testing.T) {
	type nested struct {
		inlinePrivate `yaml:"-,inline"`
	}
	type outer struct {
		Nested nested `yaml:"nested,omitempty"`
	}
	value := outer{Nested: nested{inlinePrivate{Extra: map[string]string{"key": "value"}}}}
	data, err := Marshal(value)
	if err != nil || strings.Contains(string(data), "nested:") {
		t.Fatalf("marshal = %q, %v", data, err)
	}
}

func TestOmitEmptySkipsIgnoredExportedFields(t *testing.T) {
	type nested struct {
		Ignored        string `yaml:"-"`
		IgnoredOptions string `yaml:"-,omitempty"`
		Visible        string `yaml:"visible,omitempty"`
	}
	type outer struct {
		Nested nested `yaml:"nested,omitempty"`
	}
	for _, tt := range []struct {
		value nested
		want  string
	}{
		{nested{Ignored: "ignored", IgnoredOptions: "ignored"}, "{}\n"},
		{nested{Ignored: "ignored", IgnoredOptions: "ignored", Visible: "value"}, "nested:\n  visible: value\n"},
	} {
		data, err := Marshal(outer{Nested: tt.value})
		if err != nil || string(data) != tt.want {
			t.Errorf("marshal = %q, %v; want %q", data, err, tt.want)
		}
	}
}

func TestYAMLFieldTagBareInlineFallback(t *testing.T) {
	field := reflect.StructField{Tag: reflect.StructTag(",inline")}
	if got := yamlFieldTag(field); got != ",inline" {
		t.Fatalf("tag = %q, want %q", got, ",inline")
	}
}

func TestExcludedPrivateFieldsSkipTagValidation(t *testing.T) {
	type privateStruct struct{ Visible string }
	type privateMap map[string]string
	type config struct {
		privateStruct `yaml:",invalid"`
		privateMap    `yaml:",inline,invalid"`
		Value         string `yaml:"value"`
	}
	value := config{privateStruct: privateStruct{Visible: "hidden"}, Value: "kept"}
	data, err := Marshal(value)
	if err != nil || string(data) != "value: kept\n" {
		t.Fatalf("marshal = %q, %v", data, err)
	}
	var decoded config
	if err := Unmarshal(data, &decoded); err != nil || decoded.Value != "kept" {
		t.Fatalf("unmarshal = %#v, %v", decoded, err)
	}

	type invalidPrivateInline struct {
		privateStruct `yaml:",inline,invalid"`
	}
	type invalidExported struct {
		Value string `yaml:",invalid"`
	}
	for _, value := range []interface{}{invalidPrivateInline{}, invalidExported{}} {
		if _, err := getStructInfo(reflect.TypeOf(value)); err == nil || !strings.Contains(err.Error(), `Unsupported flag "invalid"`) {
			t.Errorf("%T: expected unsupported flag error, got %v", value, err)
		}
	}
}

func TestExactDecimalSourceKeyIdentity(t *testing.T) {
	doc := "18446744073709551616: first\n18446744073709551617: second\n"
	for _, decode := range []func([]byte, interface{}) error{Unmarshal, UnmarshalStrict} {
		var got map[interface{}]string
		if err := decode([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "distinct YAML keys") {
			t.Fatalf("rounded keys = %#v, %v", got, err)
		}
	}
	var keys MapSlice
	doc = "? [18446744073709551616]\n: first\n? [18446744073709551617]\n: second\n"
	if err := UnmarshalStrict([]byte(doc), &keys); err != nil || len(keys) != 2 {
		t.Fatalf("nested decimal keys = %#v, %v", keys, err)
	}
	doc = "? [1.50]\n: first\n? [15e-1]\n: second\n"
	if err := UnmarshalStrict([]byte(doc), &keys); err == nil || !strings.Contains(err.Error(), "already set") {
		t.Fatalf("equivalent decimal keys = %#v, %v", keys, err)
	}
}

func TestExplicitFloatIntegerResolutionInKeyIdentity(t *testing.T) {
	for _, doc := range []string{
		"!!float 012: first\n!!float 10: second\n",
		"? [!!float 012]\n: first\n? [!!float 10]\n: second\n",
	} {
		var got MapSlice
		if err := UnmarshalStrict([]byte(doc), &got); err != nil || len(got) != 2 || got[0].Value != "first" || got[1].Value != "second" {
			t.Errorf("%q = %#v, %v", doc, got, err)
		}
	}
	for _, doc := range []string{
		"!!float 012: first\n!!float 12.0: second\n",
		"? [!!float 012]\n: first\n? [!!float 12.0]\n: second\n",
	} {
		var got MapSlice
		if err := UnmarshalStrict([]byte(doc), &got); err == nil || !strings.Contains(err.Error(), "already set") {
			t.Errorf("equivalent keys %q = %#v, %v", doc, got, err)
		}
	}
}

func TestStrictStringMapUsesCanonicalIntegerKeys(t *testing.T) {
	var got map[string]string
	if err := UnmarshalStrict([]byte("01: first\n1: second\n"), &got); err == nil {
		t.Fatalf("accepted equivalent integer keys: %#v", got)
	}
	got = nil
	if err := UnmarshalStrict([]byte("1: first\n'01': second\n"), &got); err != nil || !reflect.DeepEqual(got, map[string]string{"1": "first", "01": "second"}) {
		t.Fatalf("integer and string keys = %#v, %v", got, err)
	}
	got = nil
	if err := Unmarshal([]byte("01: first\n1: second\n"), &got); err != nil || !reflect.DeepEqual(got, map[string]string{"01": "first", "1": "second"}) {
		t.Fatalf("permissive string keys = %#v, %v", got, err)
	}
}

func TestScannerIndentTabsForCommentsAndBlankLines(t *testing.T) {
	var got map[string]int
	if err := Unmarshal([]byte("a: 1\n\t# comment\n \t\nb: 2\n"), &got); err != nil || !reflect.DeepEqual(got, map[string]int{"a": 1, "b": 2}) {
		t.Fatalf("comments and blank lines = %#v, %v", got, err)
	}
	var invalid interface{}
	if err := Unmarshal([]byte("a:\n\tb: 1\n"), &invalid); err == nil {
		t.Fatal("accepted tab-indented content")
	}
}

func TestBlockScalarBOMRequiresDocumentPrefix(t *testing.T) {
	var got string
	if err := Unmarshal([]byte("|\ntext\n\ufeffnot-a-document\n"), &got); err == nil {
		t.Fatalf("accepted invalid BOM prefix: %q", got)
	}
}

func TestBlockScalarTabsAndBOM(t *testing.T) {
	for _, style := range []string{"|", ">"} {
		var got string
		if err := Unmarshal([]byte(style+"\n\tcontent\n"), &got); err != nil || got != "\tcontent\n" {
			t.Errorf("%s root tab = %q, %v", style, got, err)
		}
		var nested interface{}
		if err := Unmarshal([]byte("value: "+style+"\n\tcontent\n"), &nested); err == nil {
			t.Errorf("%s accepted tab as nested indentation", style)
		}
		if err := Unmarshal([]byte(style+"\ncontent\ufefftext\n"), &got); err == nil || !strings.Contains(err.Error(), "byte order mark") {
			t.Errorf("%s accepted BOM in content: %q, %v", style, got, err)
		}
	}
}

func TestAnchorNamesCanEndInColon(t *testing.T) {
	doc := "first: &a 1\nsecond: &a: 2\none: *a\ntwo: *a:\nmap: {*a: : value}\n"
	var got struct {
		One int            `yaml:"one"`
		Two int            `yaml:"two"`
		Map map[int]string `yaml:"map"`
	}
	if err := Unmarshal([]byte(doc), &got); err != nil || got.One != 1 || got.Two != 2 || got.Map[2] != "value" {
		t.Fatalf("anchor names = %#v, %v", got, err)
	}
	doc = "value: &team:key 3\nmap: {*team:key: matched}\n"
	var other struct {
		Map map[int]string `yaml:"map"`
	}
	if err := Unmarshal([]byte(doc), &other); err != nil || other.Map[3] != "matched" {
		t.Fatalf("internal colon alias = %#v, %v", other, err)
	}
}

func TestIgnoredTagWithOptions(t *testing.T) {
	type config struct {
		Ignored string `yaml:"-,omitempty"`
		Name    string `yaml:"name,omitempty"`
	}
	value := config{Ignored: "hidden", Name: "shown"}
	data, err := Marshal(value)
	if err != nil || strings.Contains(string(data), "hidden") || !strings.Contains(string(data), "name: shown") {
		t.Fatalf("encoded = %q, %v", data, err)
	}
	var decoded config
	if err := Unmarshal([]byte("-: ignored\nname: accepted\n"), &decoded); err != nil || decoded.Ignored != "" || decoded.Name != "accepted" {
		t.Fatalf("decoded = %#v, %v", decoded, err)
	}
}

func TestDocumentVersionResets(t *testing.T) {
	d := NewDecoder(strings.NewReader("%YAML 1.1\n---\n!!int 012\n...\n---\n!!int 012\n"))
	for _, want := range []int{10, 12} {
		var got int
		if err := d.Decode(&got); err != nil || got != want {
			t.Fatalf("decoded %d, %v; want %d", got, err, want)
		}
	}
}
