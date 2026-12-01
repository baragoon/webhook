//go:build goexperiment.jsonv2

package yaml

import (
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"testing"
)

type fromNumber string

func (value *fromNumber) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	data, err := decoder.ReadValue()
	if err != nil {
		return err
	}
	if string(data) != "42" {
		return fmt.Errorf("expected number, got %s", data)
	}
	*value = fromNumber(data)
	return nil
}

func TestJSONV2FromHookReceivesNumber(t *testing.T) {
	var value fromNumber
	if err := Unmarshal([]byte("42"), &value); err != nil || value != "42" {
		t.Fatalf("value = %q, error = %v", value, err)
	}
}

func TestJSONV2StrictCasePreservesMergedField(t *testing.T) {
	var value struct {
		ID string `json:"id,case:strict"`
	}
	if err := Unmarshal([]byte("<<: {id: inherited}\nID: ignored\n"), &value); err != nil || value.ID != "inherited" {
		t.Fatalf("value = %#v, error = %v", value, err)
	}
}

type JSONV2Embedded struct {
	Value string `json:"foo"`
}

func TestJSONV2FoldedMatchUsesShallowerField(t *testing.T) {
	type target struct {
		JSONV2Embedded
		Other int `json:"FOO"`
	}

	var want, got target
	if err := json.Unmarshal([]byte(`{"fOo":42}`), &want); err != nil {
		t.Fatal(err)
	}
	if err := Unmarshal([]byte("fOo: 42\n"), &got); err != nil || got != want || got.Other != 42 {
		t.Fatalf("value = %#v, want %#v, error = %v", got, want, err)
	}
}

func TestJSONV1DecoderExperimentalTagCompatibility(t *testing.T) {
	type child struct {
		Value string `json:"value"`
	}
	type target struct {
		Quoted string `json:"'a,b'"`
		Child  child  `json:",inline"`
	}
	var want, got target
	jsonErr := json.Unmarshal([]byte(`{"a,b":"text","value":"nested"}`), &want)
	yamlErr := Unmarshal([]byte("'a,b': text\nvalue: nested\n"), &got)
	if jsonErr != nil || yamlErr != nil || want != (target{}) || got != want {
		t.Fatalf("YAML = %#v, %v; JSON = %#v, %v", got, yamlErr, want, jsonErr)
	}
}
