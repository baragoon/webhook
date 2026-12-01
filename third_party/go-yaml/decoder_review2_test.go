package yaml

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestReview2ArrayFailuresKeepSourceIndexes(t *testing.T) {
	array := [3]int{9, 9, 9}
	err := Unmarshal([]byte("[invalid, 2, invalid]\n"), &array)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("array error = %v, want TypeError", err)
	}
	if array != [3]int{9, 2, 9} {
		t.Fatalf("array = %#v, want source-indexed [9 2 9]", array)
	}

	slice := []int{9}
	err = Unmarshal([]byte("[invalid, 2, invalid, 3]\n"), &slice)
	if !errors.As(err, &typeErr) {
		t.Fatalf("slice error = %v, want TypeError", err)
	}
	if len(slice) != 2 || slice[0] != 2 || slice[1] != 3 {
		t.Fatalf("slice = %#v, want [2 3]", slice)
	}
}

func TestReview2Float32RejectsFiniteOverflow(t *testing.T) {
	var value float32
	err := Unmarshal([]byte("3.5e38\n"), &value)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("overflow error = %v, want TypeError", err)
	}

	if err := Unmarshal([]byte("3.4e38\n"), &value); err != nil {
		t.Fatalf("representable float32: %v", err)
	}
	if value != float32(3.4e38) {
		t.Fatalf("representable float32 = %v, want %v", value, float32(3.4e38))
	}

	if err := Unmarshal([]byte(".inf\n"), &value); err != nil {
		t.Fatalf("explicit infinity: %v", err)
	}
	if !math.IsInf(float64(value), 1) {
		t.Fatalf("explicit infinity = %v, want +Inf", value)
	}
}

func TestReview2InlineMapSkipsFailedValues(t *testing.T) {
	type config struct {
		Extra map[string]int `yaml:",inline"`
	}

	var value config
	err := Unmarshal([]byte("kept: 1\ninvalid: nope\nalso_kept: 2\n"), &value)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("inline map error = %v, want TypeError", err)
	}
	if len(value.Extra) != 2 || value.Extra["kept"] != 1 || value.Extra["also_kept"] != 2 {
		t.Fatalf("inline map = %#v, want only successfully decoded entries", value.Extra)
	}
	if _, ok := value.Extra["invalid"]; ok {
		t.Fatalf("failed inline value was retained: %#v", value.Extra)
	}
}

type reviewTextValue string

var reviewTextFatal = errors.New("fatal text error")

func (value *reviewTextValue) UnmarshalText(text []byte) error {
	switch string(text) {
	case "bad":
		return &TypeError{Errors: []string{"bad text value"}}
	case "fatal":
		return reviewTextFatal
	default:
		*value = reviewTextValue(text)
		return nil
	}
}

func TestTextTypeErrorPreservesPartialMap(t *testing.T) {
	for _, decode := range []func([]byte, interface{}) error{Unmarshal, UnmarshalStrict} {
		var got map[string]reviewTextValue
		err := decode([]byte("first: one\ninvalid: bad\nlast: two\n"), &got)
		var typeErr *TypeError
		if !errors.As(err, &typeErr) || !reflect.DeepEqual(typeErr.Errors, []string{"bad text value"}) {
			t.Fatalf("type error = %v", err)
		}
		want := map[string]reviewTextValue{"first": "one", "last": "two"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("partial map = %#v, want %#v", got, want)
		}
	}

	var keys map[reviewTextValue]string
	err := Unmarshal([]byte("first: one\nbad: invalid\nlast: two\n"), &keys)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) || !reflect.DeepEqual(keys, map[reviewTextValue]string{"first": "one", "last": "two"}) {
		t.Fatalf("partial map keys = %#v, %v", keys, err)
	}
}

func TestTextTypeErrorPreservesDuplicateHandling(t *testing.T) {
	var got map[string]reviewTextValue
	err := Unmarshal([]byte("key: first\nkey: bad\n"), &got)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) || !reflect.DeepEqual(got, map[string]reviewTextValue{"key": "first"}) {
		t.Fatalf("permissive duplicate = %#v, %v", got, err)
	}
	got = nil
	err = UnmarshalStrict([]byte("key: first\nkey: bad\n"), &got)
	if !errors.As(err, &typeErr) || !strings.Contains(err.Error(), "already set in map") ||
		!reflect.DeepEqual(got, map[string]reviewTextValue{"key": "first"}) {
		t.Fatalf("strict duplicate = %#v, %v", got, err)
	}
}

func TestTextNonTypeErrorRemainsFatal(t *testing.T) {
	var got map[string]reviewTextValue
	err := Unmarshal([]byte("first: one\ninvalid: fatal\nlast: two\n"), &got)
	if !errors.Is(err, reviewTextFatal) || len(got) != 0 {
		t.Fatalf("fatal text error = %#v, %v", got, err)
	}
}

func TestReview2CollectionTagsParticipateInKeyIdentity(t *testing.T) {
	doc := "? !first [item]\n: first\n" +
		"? !second [item]\n: second\n" +
		"? [!first [item]]\n: nested-first\n" +
		"? [!second [item]]\n: nested-second\n"
	var values MapSlice
	if err := UnmarshalStrict([]byte(doc), &values); err != nil {
		t.Fatalf("decode tagged collection keys: %v", err)
	}
	if len(values) != 4 {
		t.Fatalf("got %d entries, want four distinct tagged keys: %#v", len(values), values)
	}
	want := []interface{}{
		[]interface{}{"item"}, []interface{}{"item"},
		[]interface{}{[]interface{}{"item"}}, []interface{}{[]interface{}{"item"}},
	}
	for i, item := range values {
		if !reflect.DeepEqual(item.Key, want[i]) {
			t.Errorf("key %d = %#v, want %#v", i, item.Key, want[i])
		}
		key, ok := item.Key.([]interface{})
		if !ok {
			t.Fatalf("key %d = %T, want ordinary decoded sequence", i, item.Key)
		}
		if len(key) == 1 {
			if _, wrapped := key[0].(sourceYAMLCollectionKey); wrapped {
				t.Fatalf("nested decoded value exposes identity wrapper: %#v", key)
			}
		}
	}
	if _, err := Marshal(values); err == nil || !strings.Contains(err.Error(), "duplicate mapping key") {
		t.Fatalf("re-encoding projected tagged keys = %v", err)
	}
	values = nil
	err := UnmarshalStrict([]byte("? !same [item]\n: first\n? !same [item]\n: second\n"), &values)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) || !strings.Contains(err.Error(), "already set") {
		t.Fatalf("decode error = %v, want duplicate-key TypeError", err)
	}
	wantFirst := MapSlice{{Key: []interface{}{"item"}, Value: "first"}}
	if !reflect.DeepEqual(values, wantFirst) {
		t.Fatalf("decoded entries = %#v, want %#v", values, wantFirst)
	}
}

func TestReview2TaggedMappingKeyIdentity(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want int
		err  bool
	}{
		{
			name: "same root tag",
			doc:  "? !first {key: value}\n: one\n? !first {key: value}\n: two\n",
			want: 1,
			err:  true,
		},
		{
			name: "different root tags",
			doc:  "? !first {key: value}\n: one\n? !second {key: value}\n: two\n",
			want: 2,
		},
		{
			name: "same nested tag",
			doc:  "? {nested: !first {key: value}}\n: one\n? {nested: !first {key: value}}\n: two\n",
			want: 1,
			err:  true,
		},
		{
			name: "different nested tags",
			doc:  "? {nested: !first {key: value}}\n: one\n? {nested: !second {key: value}}\n: two\n",
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var values MapSlice
			err := UnmarshalStrict([]byte(tt.doc), &values)
			if (err != nil) != tt.err {
				t.Fatalf("decode error = %v, want error %t", err, tt.err)
			}
			if tt.err {
				var typeErr *TypeError
				if !errors.As(err, &typeErr) || !strings.Contains(err.Error(), "already set") {
					t.Fatalf("decode error = %v, want duplicate-key TypeError", err)
				}
			}
			if len(values) != tt.want {
				t.Fatalf("decoded %d entries, want %d: %#v", len(values), tt.want, values)
			}
		})
	}
}

func TestInvalidArrayMapKeysAreNotInserted(t *testing.T) {
	var values map[[1]int]string
	err := Unmarshal([]byte("? [0]\n: valid\n? [invalid]\n: bad\n"), &values)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) || !reflect.DeepEqual(values, map[[1]int]string{{0}: "valid"}) {
		t.Fatalf("values = %#v, error = %v", values, err)
	}
}

func TestSourceScalarKeysUseScalarIndex(t *testing.T) {
	var keys mapSliceKeys
	scalar := sourceYAMLScalarKey{Tag: yaml_INT_TAG, Value: 1}
	collection := sourceYAMLCollectionKey{Tag: yaml_SEQ_TAG, Value: []interface{}{scalar}}
	keys.add(scalar)
	keys.add(collection)
	if !keys.contains(scalar) || len(keys.scalars) != 1 || len(keys.complex) != 1 || !keys.contains(collection) {
		t.Fatalf("scalar keys = %#v, collection keys = %#v", keys.scalars, keys.complex)
	}
}

func TestNestedMappingKeyComparisonScales(t *testing.T) {
	nested := func(depth int) interface{} {
		var value interface{} = "leaf"
		for i := 0; i < depth; i++ {
			value = MapSlice{{Key: "key", Value: value}}
		}
		return value
	}
	measure := func(depth int) float64 {
		left, right := nested(depth), nested(depth)
		return testing.AllocsPerRun(1, func() {
			if !equivalentYAMLKey(left, right) {
				t.Fatal("equal nested mappings compared unequal")
			}
		})
	}
	shallow, deep := measure(32), measure(64)
	t.Logf("nested comparison allocations: %.0f at depth 32, %.0f at depth 64", shallow, deep)
	if deep > shallow*3 {
		t.Fatalf("nested comparison allocations grew from %.0f to %.0f", shallow, deep)
	}
}

func TestStrictNestedMappingKeyEquality(t *testing.T) {
	left := strings.Repeat("{k: ", 24) + "{a: 1, b: 2}" + strings.Repeat("}", 24)
	right := strings.Repeat("{k: ", 24) + "{b: 2, a: 1}" + strings.Repeat("}", 24)
	var got MapSlice
	err := UnmarshalStrict([]byte("? "+left+"\n: first\n? "+right+"\n: second\n"), &got)
	var typeErr *TypeError
	if !errors.As(err, &typeErr) || !strings.Contains(err.Error(), "already set in map") || len(got) != 1 || got[0].Value != "first" {
		t.Fatalf("nested duplicate = %#v, %v", got, err)
	}
	distinct := strings.Repeat("{k: ", 24) + "{a: 1, b: 3}" + strings.Repeat("}", 24)
	got = nil
	if err := UnmarshalStrict([]byte("? "+left+"\n: first\n? "+distinct+"\n: second\n"), &got); err != nil || len(got) != 2 {
		t.Fatalf("distinct nested keys = %#v, %v", got, err)
	}
}

func TestFingerprintCachePreservesPointerCycleContext(t *testing.T) {
	type node struct {
		Label string
		Link  interface{}
	}
	graph := func(label string) MapSlice {
		value := &node{Label: label}
		shared := MapSlice{{Key: "self", Value: value}}
		value.Link = shared
		return MapSlice{{Key: "shared", Value: shared}, {Key: "pointer", Value: value}}
	}
	if !equivalentYAMLKey(graph("same"), graph("same")) || equivalentYAMLKey(graph("first"), graph("second")) {
		t.Fatal("cyclic mapping comparison did not preserve equality")
	}
}

func TestCompoundKeyIdentityReusesNestedIdentity(t *testing.T) {
	p := newParser([]byte("[[original]]"))
	defer p.destroy()
	outer := p.parse().children[0]
	inner := outer.children[0]
	d := newDecoder(true)
	d.mapType = reflect.TypeOf(MapSlice{})
	out := reflect.ValueOf(new(interface{})).Elem()
	if !d.unmarshalKey(outer, out) {
		t.Fatal("could not decode key")
	}
	if !reflect.DeepEqual(out.Interface(), []interface{}{[]interface{}{"original"}}) {
		t.Fatalf("decoded key = %#v", out.Interface())
	}
	if _, ok := d.sourceIdentities[sourceIdentityCacheKey{node: outer, mapType: d.mapType}]; !ok {
		t.Fatal("outer identity was not captured during decoding")
	}
	if _, ok := d.sourceIdentities[sourceIdentityCacheKey{node: inner, mapType: d.mapType}]; !ok {
		t.Fatal("nested identity was not captured during decoding")
	}
	identity := d.mappingNodeKeyIdentity(inner, out, false)

	// If the enclosing identity is rebuilt from the subtree, it sees this change.
	inner.children[0].value = "changed"
	delete(d.sourceIdentities, sourceIdentityCacheKey{node: outer, mapType: d.mapType})
	enclosing := d.mappingNodeKeyIdentity(outer, out, false).(sourceYAMLCollectionKey)
	items := enclosing.Value.([]interface{})
	if len(items) != 1 || !equivalentYAMLKey(items[0], identity) {
		t.Fatalf("nested identity = %#v, want cached %#v", items, identity)
	}
}

var compoundKeyHookCalls int

type compoundKeyHook string

func (key *compoundKeyHook) UnmarshalYAML(unmarshal func(interface{}) error) error {
	compoundKeyHookCalls++
	var value string
	if err := unmarshal(&value); err != nil {
		return err
	}
	*key = compoundKeyHook(value)
	return nil
}

func TestCompoundKeyIdentityDoesNotRepeatCustomUnmarshal(t *testing.T) {
	compoundKeyHookCalls = 0
	var values map[[1]compoundKeyHook]string
	if err := UnmarshalStrict([]byte("? [item]\n: result\n"), &values); err != nil {
		t.Fatal(err)
	}
	if values[[1]compoundKeyHook{"item"}] != "result" || compoundKeyHookCalls != 1 {
		t.Fatalf("values = %#v, hook calls = %d", values, compoundKeyHookCalls)
	}
}

func TestReview2StrictStructChecksSourceDuplicatesBeforeLookup(t *testing.T) {
	type config struct {
		Value int `yaml:"value"`
	}

	var value config
	err := UnmarshalStrict([]byte("unknown: 1\nunknown: 2\n"), &value)
	if err == nil || !strings.Contains(err.Error(), "already set") {
		t.Fatalf("duplicate unknown key error = %v, want duplicate-key error", err)
	}

	err = UnmarshalStrict([]byte("01: first\n1: second\n"), &value)
	if err == nil || !strings.Contains(err.Error(), "already set") {
		t.Fatalf("equivalent integer keys error = %v, want duplicate-key error before field lookup", err)
	}

	err = UnmarshalStrict([]byte("!first value: 1\n!second value: 2\n"), &value)
	if err == nil || !strings.Contains(err.Error(), "field value already set") {
		t.Fatalf("keys resolving to the same field error = %v, want doneFields duplicate error", err)
	}
}
