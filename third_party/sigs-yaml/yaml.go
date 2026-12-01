/*
Copyright 2021 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Modified in the webhook project.
package yaml

import (
	"bytes"
	"encoding"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"

	"github.com/baragoon/webhook/third_party/go-yaml"
)

// Marshal marshals obj into JSON using stdlib json.Marshal, and then converts JSON to YAML using JSONToYAML (see that method for more reference)
func Marshal(obj interface{}) ([]byte, error) {
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return nil, fmt.Errorf("error marshaling into JSON: %w", err)
	}

	return JSONToYAML(jsonBytes)
}

// JSONOpt is a decoding option for decoding from JSON format.
type JSONOpt func(*json.Decoder) *json.Decoder

// Unmarshal first converts the given YAML to JSON, and then unmarshals the JSON into obj. Options for the
// standard library json.Decoder can be optionally specified, e.g. to decode untyped numbers into json.Number instead of float64, or to disallow unknown fields (but for that purpose, see also UnmarshalStrict). obj must be a non-nil pointer.
// Only the first YAML document is decoded; later input is not fully validated,
// although read-ahead may report errors beyond the first document.
//
// Important notes about the Unmarshal logic:
//
//   - Decoding is case-insensitive, unlike the rest of Kubernetes API machinery, as this is using the stdlib json library. This might be confusing to users.
//   - This decodes any number (although it is an integer) into a float64 if the type of obj is unknown, e.g. *map[string]interface{}, *interface{}, or *[]interface{}. This means integers above +/- 2^53 will lose precision when round-tripping. Make a JSONOpt that calls d.UseNumber() to avoid this.
//   - Duplicate fields, including in-case-sensitive matches, are ignored in an undefined order. Note that the YAML specification forbids duplicate fields, so this logic is more permissive than it needs to. See UnmarshalStrict for an alternative.
//   - Unknown fields, i.e. serialized data that do not map to a field in obj, are ignored. Use d.DisallowUnknownFields() or UnmarshalStrict to override.
//   - As per the YAML 1.1 specification, which yaml.v2 used underneath implements, literal 'yes' and 'no' strings without quotation marks will be converted to true/false implicitly.
//   - YAML non-string keys, e.g. ints, bools and floats, are converted to strings implicitly during the YAML to JSON conversion process.
//   - There are no compatibility guarantees for returned error values.
func Unmarshal(yamlBytes []byte, obj interface{}, opts ...JSONOpt) error {
	return unmarshal(yamlBytes, obj, false, false, opts...)
}

// UnmarshalWithLegacyFloatStrings preserves ghodss/yaml's float-to-string
// conversion, tagged integer parsing, and line-break handling for applications
// migrating YAML configurations. Like Unmarshal, it decodes only the first
// document and does not fully validate later input.
func UnmarshalWithLegacyFloatStrings(yamlBytes []byte, obj interface{}) error {
	return unmarshal(yamlBytes, obj, false, true)
}

// UnmarshalStrict is similar to Unmarshal (please read its documentation for reference), with the following exceptions:
//
//   - Duplicate fields in an object yield an error. This is according to the YAML specification.
//   - If obj, or any of its recursive children, is a struct, presence of fields in the serialized data unknown to the struct will yield an error.
func UnmarshalStrict(yamlBytes []byte, obj interface{}, opts ...JSONOpt) error {
	opts = append(append([]JSONOpt(nil), opts...), DisallowUnknownFields)
	return unmarshal(yamlBytes, obj, true, false, opts...)
}

func unmarshalYAML(data []byte, obj interface{}) error {
	return yaml.UnmarshalForJSON(data, obj, false)
}

func unmarshalYAMLStrict(data []byte, obj interface{}) error {
	return yaml.UnmarshalForJSON(data, obj, true)
}

func unmarshalYAMLLegacy(data []byte, obj interface{}) error {
	return yaml.UnmarshalForJSONWithLegacyIntegers(data, obj, false)
}

// unmarshal unmarshals the given YAML byte stream into the given interface,
// optionally performing the unmarshalling strictly
func unmarshal(yamlBytes []byte, obj interface{}, strict, legacyFloatStrings bool, opts ...JSONOpt) error {
	jsonTarget := reflect.ValueOf(obj)
	var selfReferences []reflect.Value

	unmarshalFn := unmarshalYAML
	if strict {
		unmarshalFn = unmarshalYAMLStrict
	} else if legacyFloatStrings {
		unmarshalFn = unmarshalYAMLLegacy
	}
	jsonBytes, err := yamlToJSONTarget(yamlBytes, &jsonTarget, unmarshalFn, strict, legacyFloatStrings, &selfReferences)
	if err != nil {
		return fmt.Errorf("error converting YAML to JSON: %w", err)
	}

	// Some JSON decoders recurse indefinitely on an interface containing a
	// pointer to itself. Temporarily replace it with a typed nil pointer, which
	// decodes as an empty interface and lets us recognize untouched values.
	originals := make(map[uintptr]interface{}, len(selfReferences))
	for _, v := range selfReferences {
		ptr := v.Addr().Pointer()
		if _, ok := originals[ptr]; !ok {
			originals[ptr] = v.Interface()
			v.Set(reflect.Zero(v.Elem().Type()))
		}
	}
	defer func() {
		for _, v := range selfReferences {
			original := reflect.ValueOf(originals[v.Addr().Pointer()])
			if !v.IsNil() && v.Elem().Type() == original.Type() && v.Elem().IsNil() {
				v.Set(original)
			}
		}
	}()
	err = jsonUnmarshal(bytes.NewReader(jsonBytes), obj, opts...)
	if err != nil {
		return fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	return nil
}

// jsonUnmarshal unmarshals the JSON byte stream from the given reader into the
// object, optionally applying decoder options prior to decoding.  We are not
// using json.Unmarshal directly as we want the chance to pass in non-default
// options.
func jsonUnmarshal(reader io.Reader, obj interface{}, opts ...JSONOpt) error {
	d := json.NewDecoder(reader)
	for _, opt := range opts {
		d = opt(d)
	}
	if err := d.Decode(obj); err != nil {
		return fmt.Errorf("while decoding JSON: %w", err)
	}
	return nil
}

// JSONToYAML converts JSON to YAML. Notable implementation details:
//
//   - Duplicate fields, are case-sensitively ignored in an undefined order.
//   - The sequence indentation style is compact, which means that the "- " marker for a YAML sequence will be on the same indentation level as the sequence field name.
//   - Unlike Unmarshal, all integers, up to 64 bits, are preserved during this round-trip.
func JSONToYAML(j []byte) ([]byte, error) {
	// Convert the JSON to an object.
	var jsonObj interface{}

	// We are using yaml.Unmarshal here (instead of json.Unmarshal) because the
	// Go JSON library doesn't try to pick the right number type (int, float,
	// etc.) when unmarshalling to interface{}, it just picks float64
	// universally. go-yaml does go through the effort of picking the right
	// number type, so we can preserve number type throughout this process.
	err := yaml.Unmarshal(j, &jsonObj)
	if err != nil {
		return nil, err
	}

	// Marshal this object into YAML.
	yamlBytes, err := yaml.Marshal(jsonObj)
	if err != nil {
		return nil, err
	}

	return yamlBytes, nil
}

// YAMLToJSON converts YAML to JSON. Since JSON is a subset of YAML,
// passing JSON through this method should be a no-op.
// Only the first YAML document is converted; later input is not fully
// validated, although read-ahead may report errors beyond the first document.
//
// Some things YAML can do that are not supported by JSON:
//   - In YAML you can have binary and null keys in your maps. These are invalid
//     in JSON, and therefore int, bool and float keys are converted to strings implicitly.
//   - Binary data in YAML with the !!binary tag is not supported. If you want to
//     use binary data with this library, encode the data as base64 as usual but do
//     not use the !!binary tag in your YAML. This will ensure the original base64
//     encoded data makes it all the way through to the JSON.
//   - And more... read the YAML specification for more details.
//
// Notable about the implementation:
//
// - Duplicate fields are case-sensitively ignored in an undefined order. Note that the YAML specification forbids duplicate fields, so this logic is more permissive than it needs to. See YAMLToJSONStrict for an alternative.
// - As per the YAML 1.1 specification, which yaml.v2 used underneath implements, literal 'yes' and 'no' strings without quotation marks will be converted to true/false implicitly.
// - Unlike Unmarshal, all integers, up to 64 bits, are preserved during this round-trip.
// - There are no compatibility guarantees for returned error values.
func YAMLToJSON(y []byte) ([]byte, error) {
	return yamlToJSONTarget(y, nil, unmarshalYAML, false, false, nil)
}

// YAMLToJSONStrict is like YAMLToJSON but enables strict YAML decoding,
// returning an error on any duplicate field names.
func YAMLToJSONStrict(y []byte) ([]byte, error) {
	return yamlToJSONTarget(y, nil, unmarshalYAMLStrict, true, false, nil)
}

func yamlToJSONTarget(yamlBytes []byte, jsonTarget *reflect.Value, unmarshalFn func([]byte, interface{}) error, strict, legacyFloatStrings bool, selfReferences *[]reflect.Value) ([]byte, error) {
	// Convert the YAML to an object.
	var yamlObj interface{}
	err := unmarshalFn(yamlBytes, &yamlObj)
	if err != nil {
		return nil, err
	}

	// YAML objects are not completely compatible with JSON objects (e.g. you
	// can have non-string keys in YAML). So, convert the YAML-compatible object
	// to a JSON-compatible object, failing with an error if irrecoverable
	// incompatibilties happen along the way.
	jsonObj, err := convertToJSONableObject(yamlObj, jsonTarget, strict, legacyFloatStrings, selfReferences)
	if err != nil {
		return nil, err
	}

	// Convert this object to JSON and return the data.
	jsonBytes, err := json.Marshal(jsonObj)
	if err != nil {
		return nil, err
	}
	return jsonBytes, nil
}

type orderedJSONEntry struct {
	key   string
	value interface{}
}

type orderedJSONObject []orderedJSONEntry

func (object orderedJSONObject) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, entry := range object {
		if i > 0 {
			out.WriteByte(',')
		}
		key, err := json.Marshal(entry.key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(entry.value)
		if err != nil {
			return nil, err
		}
		out.Write(key)
		out.WriteByte(':')
		out.Write(value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

func convertToJSONableObject(yamlObj interface{}, jsonTarget *reflect.Value, strict, legacyFloatStrings bool, selfReferences *[]reflect.Value) (interface{}, error) {
	var err error

	if yamlObj == nil {
		return nil, nil
	}
	// Resolve jsonTarget to a concrete value (i.e. not a pointer or an
	// interface). We pass decodingNull as false because we're not actually
	// decoding into the value, we're just checking if the ultimate target is a
	// string.
	if jsonTarget != nil {
		hasHook, pointerValue, err := indirect(*jsonTarget, false)
		if err != nil {
			return nil, err
		}
		// We have a JSON or Text Umarshaler at this level, so we can't be trying
		// to decode into a string.
		if hasHook {
			jsonTarget = nil
		} else {
			if selfReferences != nil && pointerValue.Kind() == reflect.Interface && !pointerValue.IsNil() {
				p := pointerValue.Elem()
				if p.Kind() == reflect.Ptr && !p.IsNil() && p.Elem() == pointerValue {
					if !pointerValue.CanSet() {
						return nil, fmt.Errorf("cannot decode into unsettable self-referential interface")
					}
					*selfReferences = append(*selfReferences, pointerValue)
				}
			}
			jsonTarget = &pointerValue
		}
	}

	// If yamlObj is a number or a boolean, check if jsonTarget is a string -
	// if so, coerce.  Else return normal.
	// If yamlObj is a map or array, find the field that each key is
	// unmarshaling to, and when you recurse pass the reflect.Value for that
	// field back into this function.
	switch typedYAMLObj := yamlObj.(type) {
	case map[interface{}]interface{}:
		// JSON does not support arbitrary keys in a map, so we must convert
		// these keys to strings.
		//
		// From my reading of go-yaml v2 (specifically the resolve function),
		// keys can only have the types string, int, int64, float64, binary
		// (unsupported), or null (unsupported).
		strMap := make(map[string]interface{})
		var fields []field
		if jsonTarget != nil && (*jsonTarget).Kind() == reflect.Struct {
			fields = cachedTypeFields((*jsonTarget).Type())
		}
		type matchedField struct {
			key      string
			priority int
		}
		var matchedFields map[int]matchedField
		var integerKeys map[interface{}]matchedField
		var textKeys bool
		seenJSONKeys := make(map[string]int)
		if fields != nil {
			matchedFields = make(map[int]matchedField)
		}
		if jsonTarget != nil && (*jsonTarget).Kind() == reflect.Map {
			keyType := (*jsonTarget).Type().Key()
			textType := reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
			textKeys = reflect.PointerTo(keyType).Implements(textType)
			if !textKeys {
				switch keyType.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
					reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
					integerKeys = make(map[interface{}]matchedField)
				}
			}
		}
		type entry struct {
			key, value interface{}
			priority   int
		}
		entries := make([]entry, 0, len(typedYAMLObj))
		hasMerged := false
		for key, value := range typedYAMLObj {
			item := entry{key: key, value: value}
			if merged, ok := key.(yaml.JSONMergeKey); ok {
				item.key, item.priority = merged.Key, merged.Priority
				hasMerged = true
			}
			entries = append(entries, item)
		}
		if hasMerged {
			sort.SliceStable(entries, func(i, j int) bool { return entries[i].priority < entries[j].priority })
		}
		for _, item := range entries {
			k, v := item.key, item.value
			// Resolve the key to a string first.
			var keyString string
			switch typedKey := k.(type) {
			case string:
				keyString = typedKey
			case int:
				keyString = strconv.Itoa(typedKey)
			case int64:
				// go-yaml will only return an int64 as a key if the system
				// architecture is 32-bit and the key's value is between 32-bit
				// and 64-bit. Otherwise the key type will simply be int.
				keyString = strconv.FormatInt(typedKey, 10)
			case float64:
				// Stolen from go-yaml to use the same conversion to string as
				// the go-yaml library uses to convert float to string when
				// Marshaling.
				bits := 64
				if legacyFloatStrings {
					bits = 32
				}
				s := strconv.FormatFloat(typedKey, 'g', -1, bits)
				switch s {
				case "+Inf":
					s = ".inf"
				case "-Inf":
					s = "-.inf"
				case "NaN":
					s = ".nan"
				}
				keyString = s
			case bool:
				if typedKey {
					keyString = "true"
				} else {
					keyString = "false"
				}
			default:
				return nil, fmt.Errorf("unsupported map key of type: %s, key: %+#v, value: %+#v",
					reflect.TypeOf(k), k, v)
			}
			if previous, exists := seenJSONKeys[keyString]; exists {
				if previous < item.priority {
					continue
				}
				if strict {
					return nil, fmt.Errorf("duplicate JSON key %q after YAML key conversion", keyString)
				}
			}
			seenJSONKeys[keyString] = item.priority
			if integerKeys != nil {
				keyType := (*jsonTarget).Type().Key()
				var parsed interface{}
				if keyType.Kind() >= reflect.Int && keyType.Kind() <= reflect.Int64 {
					if value, parseErr := strconv.ParseInt(keyString, 10, keyType.Bits()); parseErr == nil {
						parsed = value
					}
				} else if value, parseErr := strconv.ParseUint(keyString, 10, keyType.Bits()); parseErr == nil {
					parsed = value
				}
				if parsed != nil {
					if previous, exists := integerKeys[parsed]; exists {
						if previous.priority < item.priority {
							continue
						}
						if strict {
							return nil, fmt.Errorf("duplicate integer map key %q and %q", previous.key, keyString)
						}
					}
					integerKeys[parsed] = matchedField{key: keyString, priority: item.priority}
				}
			}

			// jsonTarget should be a struct or a map. If it's a struct, find
			// the field it's going to map to and pass its reflect.Value. If
			// it's a map, find the element type of the map and pass the
			// reflect.Value created from that type. If it's neither, just pass
			// nil - JSON conversion will error for us if it's a real issue.
			if jsonTarget != nil {
				t := *jsonTarget
				if t.Kind() == reflect.Struct {
					keyBytes := []byte(keyString)
					// Find the field that the JSON library would use.
					var f *field
					fieldIndex := -1
					for i := range fields {
						ff := &fields[i]
						if bytes.Equal(ff.nameBytes, keyBytes) {
							f = ff
							fieldIndex = i
							break
						}
						// Do case-insensitive comparison.
						if f == nil && !ff.caseStrict && ff.equalFold(ff.nameBytes, keyBytes) {
							f = ff
							fieldIndex = i
						}
					}
					if f != nil {
						if previous, exists := matchedFields[fieldIndex]; exists {
							if previous.priority < item.priority {
								continue
							}
							if strict {
								return nil, fmt.Errorf("duplicate struct field %q matched by keys %q and %q", f.name, previous.key, keyString)
							}
						}
						matchedFields[fieldIndex] = matchedField{key: keyString, priority: item.priority}
						// Find the reflect.Value of the most preferential
						// struct field.
						jtf := fieldByIndex(t, f.index)
						strMap[keyString], err = convertToJSONableObject(v, &jtf, strict, legacyFloatStrings, selfReferences)
						if err != nil {
							return nil, err
						}
						continue
					}
				} else if t.Kind() == reflect.Map {
					// Create a zero value of the map's element type to use as
					// the JSON target.
					jtv := reflect.New(t.Type().Elem()).Elem()
					strMap[keyString], err = convertToJSONableObject(v, &jtv, strict, legacyFloatStrings, selfReferences)
					if err != nil {
						return nil, err
					}
					continue
				}
			}
			strMap[keyString], err = convertToJSONableObject(v, nil, strict, legacyFloatStrings, selfReferences)
			if err != nil {
				return nil, err
			}
		}
		if textKeys && hasMerged {
			keys := make([]string, 0, len(strMap))
			for key := range strMap {
				keys = append(keys, key)
			}
			sort.Slice(keys, func(i, j int) bool {
				if seenJSONKeys[keys[i]] != seenJSONKeys[keys[j]] {
					return seenJSONKeys[keys[i]] > seenJSONKeys[keys[j]]
				}
				return keys[i] < keys[j]
			})
			object := make(orderedJSONObject, 0, len(keys))
			for _, key := range keys {
				object = append(object, orderedJSONEntry{key: key, value: strMap[key]})
			}
			return object, nil
		}
		return strMap, nil
	case []interface{}:
		// We need to recurse into arrays in case there are any
		// map[interface{}]interface{}'s inside and to convert any
		// numbers to strings.

		// If jsonTarget is a slice (which it really should be), find the
		// thing it's going to map to. If it's not a slice, just pass nil
		// - JSON conversion will error for us if it's a real issue.
		var jsonSliceElemValue *reflect.Value
		var existing reflect.Value
		arrayLen := -1
		if jsonTarget != nil {
			t := *jsonTarget
			if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
				// By default slices point to nil, but we need a reflect.Value
				// pointing to a value of the slice type, so we create one here.
				ev := reflect.Indirect(reflect.New(t.Type().Elem()))
				jsonSliceElemValue = &ev
				if t.Kind() == reflect.Array {
					arrayLen = t.Len()
					existing = t
				} else {
					existing = t.Slice(0, t.Cap())
				}
			}
		}

		// Make and use a new array.
		arr := make([]interface{}, len(typedYAMLObj))
		for i, v := range typedYAMLObj {
			target := jsonSliceElemValue
			if arrayLen >= 0 && i >= arrayLen {
				target = nil
			} else if existing.IsValid() && i < existing.Len() {
				element := existing.Index(i)
				target = &element
			}
			arr[i], err = convertToJSONableObject(v, target, strict, legacyFloatStrings, selfReferences)
			if err != nil {
				return nil, err
			}
		}
		return arr, nil
	default:
		// If the target type is a string and the YAML type is a number,
		// convert the YAML type to a string.
		if jsonTarget != nil && (*jsonTarget).Kind() == reflect.String {
			// Based on my reading of go-yaml, it may return int, int64,
			// float64, or uint64.
			var s string
			switch typedVal := typedYAMLObj.(type) {
			case int:
				s = strconv.FormatInt(int64(typedVal), 10)
			case int64:
				s = strconv.FormatInt(typedVal, 10)
			case float64:
				bits := 64
				if legacyFloatStrings {
					bits = 32
				}
				s = strconv.FormatFloat(typedVal, 'g', -1, bits)
			case uint64:
				s = strconv.FormatUint(typedVal, 10)
			case bool:
				if typedVal {
					s = "true"
				} else {
					s = "false"
				}
			}
			if len(s) > 0 {
				yamlObj = interface{}(s)
			}
		}
		return yamlObj, nil
	}
}

// JSONObjectToYAMLObject converts an in-memory JSON object into a YAML in-memory MapSlice,
// without going through a byte representation. A nil or empty map[string]interface{} input is
// converted to an empty map, i.e. yaml.MapSlice(nil).
//
// interface{} slices stay interface{} slices. map[string]interface{} becomes yaml.MapSlice.
//
// int64 and float64 are down casted following the logic of github.com/go-yaml/yaml:
// - float64s are down-casted as far as possible without data-loss to int, int64, uint64.
// - int64s are down-casted to int if possible without data-loss.
//
// Big int/int64/uint64 do not lose precision as in the json-yaml roundtripping case.
//
// string, bool and any other types are unchanged.
func JSONObjectToYAMLObject(j map[string]interface{}) yaml.MapSlice {
	if len(j) == 0 {
		return nil
	}
	ret := make(yaml.MapSlice, 0, len(j))
	for k, v := range j {
		ret = append(ret, yaml.MapItem{Key: k, Value: jsonToYAMLValue(v)})
	}
	return ret
}

func jsonToYAMLValue(j interface{}) interface{} {
	switch j := j.(type) {
	case map[string]interface{}:
		if j == nil {
			return interface{}(nil)
		}
		return JSONObjectToYAMLObject(j)
	case []interface{}:
		if j == nil {
			return interface{}(nil)
		}
		ret := make([]interface{}, len(j))
		for i := range j {
			ret[i] = jsonToYAMLValue(j[i])
		}
		return ret
	case float64:
		// replicate the logic in https://github.com/go-yaml/yaml/blob/51d6538a90f86fe93ac480b35f37b2be17fef232/resolve.go#L151
		if j >= -0x1p63 && j < 0x1p63 && j == float64(int64(j)) {
			i64 := int64(j)
			if i := int(i64); i64 == int64(i) {
				return i
			}
			return i64
		}
		if j >= 0 && j < 0x1p64 && j == float64(uint64(j)) {
			return uint64(j)
		}
		return j
	case int64:
		if i := int(j); j == int64(i) {
			return i
		}
		return j
	}
	return j
}

// DisallowUnknownFields configures the JSON decoder to error out if unknown
// fields come along, instead of dropping them by default.
func DisallowUnknownFields(d *json.Decoder) *json.Decoder {
	d.DisallowUnknownFields()
	return d
}
