package yaml

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type valueHookKey struct {
	Name  string
	self  *valueHookKey
	calls *int
}

func (key valueHookKey) MarshalYAML() (interface{}, error) {
	(*key.calls)++
	return key.self, nil
}

func TestValueHookResultIsNotRedispatched(t *testing.T) {
	for _, pointer := range []bool{true, false} {
		t.Run(fmt.Sprintf("pointer=%t", pointer), func(t *testing.T) {
			calls := 0
			key := &valueHookKey{Name: "ok", calls: &calls}
			key.self = key
			var k interface{} = *key
			if pointer {
				k = key
			}
			data, err := Marshal(MapSlice{{Key: k, Value: 1}})
			if err != nil || calls != 1 || !strings.Contains(string(data), "name: ok") {
				t.Fatalf("mapping key %T = %q, calls = %d, error = %v", k, data, calls, err)
			}
		})
	}
}

type multiPointerHook struct {
	Name string
}

var multiPointerHookCalls int

func (key multiPointerHook) MarshalYAML() (interface{}, error) {
	multiPointerHookCalls++
	if multiPointerHookCalls > 1 {
		return nil, fmt.Errorf("hook called more than once")
	}
	pointer := &key
	return &pointer, nil
}

func TestHookResultSkipsEveryPointerIndirection(t *testing.T) {
	multiPointerHookCalls = 0
	data, err := Marshal(multiPointerHook{Name: "ok"})
	if err != nil || multiPointerHookCalls != 1 || !strings.Contains(string(data), "name: ok") {
		t.Fatalf("encoded = %q, calls = %d, error = %v", data, multiPointerHookCalls, err)
	}
}

type outerPointerHook struct {
	Name  string
	outer **outerPointerHook `yaml:"-"`
}

func (key *outerPointerHook) MarshalYAML() (interface{}, error) {
	return key.outer, nil
}

func TestHookResultCanReferenceHookInputPointer(t *testing.T) {
	key := &outerPointerHook{Name: "ok"}
	outer := &key
	key.outer = outer
	data, err := Marshal(outer)
	if err != nil || !strings.Contains(string(data), "name: ok") {
		t.Fatalf("encoded = %q, error = %v", data, err)
	}
}

type selfMapHook map[string]interface{}

func (key selfMapHook) MarshalYAML() (interface{}, error) {
	return key, nil
}

func TestHookInputMapAndRepresentationCycles(t *testing.T) {
	value := selfMapHook{"name": "ok"}
	if data, err := Marshal(value); err != nil || !strings.Contains(string(data), "name: ok") {
		t.Fatalf("encoded = %q, error = %v", data, err)
	}
	value["self"] = value
	if _, err := Marshal(value); err == nil || !strings.Contains(err.Error(), "cyclic value") {
		t.Fatalf("recursive representation error = %v", err)
	}
}

type replacementLabel string

func (label replacementLabel) MarshalYAML() (interface{}, error) {
	return strings.ToUpper(string(label)), nil
}

type replacementHook struct{}

func (replacementHook) MarshalYAML() (interface{}, error) {
	label := replacementLabel("value")
	return &label, nil
}

func TestDistinctReplacementHookRuns(t *testing.T) {
	data, err := Marshal(replacementHook{})
	if err != nil || string(data) != "VALUE\n" {
		t.Fatalf("encoded = %q, error = %v", data, err)
	}
}

type valueReplacementHook struct{}

func (valueReplacementHook) MarshalYAML() (interface{}, error) {
	return replacementLabel("value"), nil
}

var replacementError = errors.New("replacement hook failed")

type failingReplacement struct{}

func (failingReplacement) MarshalYAML() (interface{}, error) {
	return nil, replacementError
}

type valueErrorReplacementHook struct{}

func (valueErrorReplacementHook) MarshalYAML() (interface{}, error) {
	return failingReplacement{}, nil
}

func TestDistinctValueReplacementHookRuns(t *testing.T) {
	data, err := Marshal(valueReplacementHook{})
	if err != nil || string(data) != "VALUE\n" {
		t.Fatalf("encoded = %q, error = %v", data, err)
	}
	if _, err := Marshal(valueErrorReplacementHook{}); !errors.Is(err, replacementError) {
		t.Fatalf("replacement error = %v", err)
	}
}

type nestedValueHook struct{}

func (nestedValueHook) MarshalYAML() (interface{}, error) {
	return []interface{}{nestedValueHook{}}, nil
}

func TestNestedValueHooksAreBounded(t *testing.T) {
	if _, err := Marshal(nestedValueHook{}); err == nil || !strings.Contains(err.Error(), "excessive nested MarshalYAML") {
		t.Fatalf("nested hook error = %v", err)
	}
}

func TestOrdinaryValueCyclesAndSharedReferences(t *testing.T) {
	m := map[string]interface{}{}
	m["self"] = m
	if _, err := Marshal(m); err == nil || !strings.Contains(err.Error(), "cyclic value") {
		t.Fatalf("cyclic map error = %v", err)
	}
	s := make([]interface{}, 1)
	s[0] = s
	if _, err := Marshal(s); err == nil || !strings.Contains(err.Error(), "cyclic value") {
		t.Fatalf("cyclic slice error = %v", err)
	}
	type node struct {
		Next *node
	}
	n := &node{}
	n.Next = n
	if _, err := Marshal(n); err == nil || !strings.Contains(err.Error(), "cyclic value") {
		t.Fatalf("cyclic pointer error = %v", err)
	}
	shared := map[string]string{"value": "ok"}
	if _, err := Marshal([]interface{}{shared, shared}); err != nil {
		t.Fatalf("shared acyclic reference: %v", err)
	}
}
