// Modified in the webhook project.
package yaml

import (
	"encoding"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// jsonNumber is the interface of the encoding/json.Number datatype.
// Repeating the interface here avoids a dependency on encoding/json, and also
// supports other libraries like jsoniter, which use a similar datatype with
// the same interface. Detecting this interface is useful when dealing with
// structures containing json.Number, which is a string under the hood. The
// encoder should prefer the use of Int64(), Float64() and string(), in that
// order, when encoding this type.
type jsonNumber interface {
	Float64() (float64, error)
	Int64() (int64, error)
	String() string
}

type encoder struct {
	emitter   yaml_emitter_t
	event     yaml_event_t
	out       []byte
	flow      bool
	inFlow    bool
	keyEvents []*[]yaml_event_t
	keyPath   map[keyReference]bool
	hookPath  map[keyReference]bool
	hookDepth int
	// doneInit holds whether the initial stream_start_event has been
	// emitted.
	doneInit bool
}

type keyReference struct {
	typ      reflect.Type
	pointer  uintptr
	len, cap int
}

func newEncoder() *encoder {
	e := &encoder{}
	yaml_emitter_initialize(&e.emitter)
	yaml_emitter_set_output_string(&e.emitter, &e.out)
	yaml_emitter_set_unicode(&e.emitter, true)
	return e
}

func newEncoderWithWriter(w io.Writer) *encoder {
	e := &encoder{}
	yaml_emitter_initialize(&e.emitter)
	yaml_emitter_set_output_writer(&e.emitter, w)
	yaml_emitter_set_unicode(&e.emitter, true)
	return e
}

func (e *encoder) init() {
	if e.doneInit {
		return
	}
	yaml_stream_start_event_initialize(&e.event, yaml_UTF8_ENCODING)
	e.emit()
	e.doneInit = true
}

func (e *encoder) finish() {
	e.emitter.open_ended = false
	yaml_stream_end_event_initialize(&e.event)
	e.emit()
}

func (e *encoder) destroy() {
	yaml_emitter_delete(&e.emitter)
}

func (e *encoder) emit() {
	if len(e.keyEvents) != 0 {
		events := e.keyEvents[len(e.keyEvents)-1]
		event := e.event
		event.value = append([]byte(nil), event.value...)
		event.tag = append([]byte(nil), event.tag...)
		*events = append(*events, event)
		yaml_event_delete(&e.event)
		return
	}
	// This will internally delete the e.event value.
	e.must(yaml_emitter_emit(&e.emitter, &e.event))
}

func (e *encoder) must(ok bool) {
	if !ok {
		if e.emitter.write_error != nil {
			fail(e.emitter.write_error)
		}
		msg := e.emitter.problem
		if msg == "" {
			msg = "unknown problem generating YAML content"
		}
		failf("%s", msg)
	}
}

func (e *encoder) marshalDoc(tag string, in reflect.Value) {
	e.init()
	yaml_document_start_event_initialize(&e.event, nil, nil, true)
	e.emit()
	e.marshal(tag, in)
	yaml_document_end_event_initialize(&e.event, true)
	e.emit()
}

func (e *encoder) marshal(tag string, in reflect.Value) {
	e.marshalValue(tag, in, false, nil)
}

func (e *encoder) marshalValue(tag string, in reflect.Value, skipMarshaler bool, hookInputs []keyReference) {
	for in.IsValid() && in.Kind() == reflect.Interface && !in.IsNil() {
		in = in.Elem()
	}
	if !in.IsValid() || in.Kind() == reflect.Ptr && in.IsNil() {
		e.nilv()
		return
	}
	if (in.Kind() == reflect.Ptr || in.Kind() == reflect.Map || in.Kind() == reflect.Slice) && !in.IsNil() {
		ref := keyReference{typ: in.Type(), pointer: uintptr(in.UnsafePointer())}
		if in.Kind() == reflect.Slice {
			ref.len, ref.cap = in.Len(), in.Cap()
		}
		if e.keyPath == nil {
			e.keyPath = make(map[keyReference]bool)
		}
		if e.keyPath[ref] {
			if len(e.keyEvents) != 0 {
				failf("cannot marshal cyclic mapping key")
			}
			failf("cannot marshal cyclic value")
		}
		e.keyPath[ref] = true
		defer delete(e.keyPath, ref)
		_, isMarshaler := in.Interface().(Marshaler)
		if !skipMarshaler && (in.Kind() == reflect.Ptr || isMarshaler) {
			hookInputs = append(hookInputs, ref)
		}
	}
	iface := in.Interface()
	skipChildMarshaler := skipMarshaler
	switch m := iface.(type) {
	case jsonNumber:
		integer, err := m.Int64()
		if err == nil {
			// In this case the json.Number is a valid int64
			in = reflect.ValueOf(integer)
			break
		}
		if unsigned, err := strconv.ParseUint(m.String(), 10, 64); err == nil {
			in = reflect.ValueOf(unsigned)
			break
		}
		float, err := m.Float64()
		if err == nil {
			// In this case the json.Number is a valid float64
			in = reflect.ValueOf(float)
			break
		}
		// fallback case - no number could be obtained
		in = reflect.ValueOf(m.String())
	case time.Time, *time.Time:
		// Although time.Time implements TextMarshaler,
		// we don't want to treat it as a string for YAML
		// purposes because YAML has special support for
		// timestamps.
	case Marshaler:
		if skipMarshaler {
			break
		}
		if e.hookDepth >= 1000 {
			failf("cannot marshal excessive nested MarshalYAML calls")
		}
		e.hookDepth++
		defer func() { e.hookDepth-- }()
		hookType := in.Type()
		for hookType.Kind() == reflect.Ptr {
			hookType = hookType.Elem()
		}
		if e.hookPath == nil {
			e.hookPath = make(map[keyReference]bool)
		}
		for _, ref := range hookInputs {
			if e.hookPath[ref] {
				if len(e.keyEvents) != 0 {
					failf("cannot marshal cyclic mapping key")
				}
				failf("cannot marshal cyclic value")
			}
		}
		for _, ref := range hookInputs {
			e.hookPath[ref] = true
			delete(e.keyPath, ref)
		}
		defer func() {
			for _, ref := range hookInputs {
				delete(e.hookPath, ref)
				e.keyPath[ref] = true
			}
		}()
		v, err := m.MarshalYAML()
		if err != nil {
			fail(err)
		}
		if v == nil {
			e.nilv()
			return
		}
		in = reflect.ValueOf(v)
		if in.Kind() == reflect.Ptr && in.IsNil() {
			e.nilv()
			return
		}
		resultType := in.Type()
		for resultType.Kind() == reflect.Ptr {
			resultType = resultType.Elem()
		}
		if resultType != hookType {
			e.marshalValue(tag, in, false, nil)
			return
		}
		if (in.Kind() == reflect.Ptr || in.Kind() == reflect.Map || in.Kind() == reflect.Slice) && !in.IsNil() {
			ref := keyReference{typ: in.Type(), pointer: uintptr(in.UnsafePointer())}
			if in.Kind() == reflect.Slice {
				ref.len, ref.cap = in.Len(), in.Cap()
			}
			skipChildMarshaler = in.Kind() == reflect.Ptr
			if e.keyPath == nil {
				e.keyPath = make(map[keyReference]bool)
			}
			if e.keyPath[ref] {
				if len(e.keyEvents) != 0 {
					failf("cannot marshal cyclic mapping key")
				}
				failf("cannot marshal cyclic value")
			}
			e.keyPath[ref] = true
			defer delete(e.keyPath, ref)
		}
	case encoding.TextMarshaler:
		text, err := m.MarshalText()
		if err != nil {
			fail(err)
		}
		in = reflect.ValueOf(string(text))
	case nil:
		e.nilv()
		return
	}
	switch in.Kind() {
	case reflect.Interface:
		e.marshalValue(tag, in.Elem(), skipChildMarshaler, hookInputs)
	case reflect.Map:
		e.mapv(tag, in)
	case reflect.Ptr:
		if in.Type() == ptrTimeType {
			e.timev(tag, in.Elem())
		} else {
			e.marshalValue(tag, in.Elem(), skipChildMarshaler, hookInputs)
		}
	case reflect.Struct:
		if in.Type() == timeType {
			e.timev(tag, in)
		} else {
			e.structv(tag, in)
		}
	case reflect.Slice, reflect.Array:
		if in.Kind() == reflect.Slice && in.Type().Elem() == mapItemType {
			e.itemsv(tag, in)
		} else {
			e.slicev(tag, in)
		}
	case reflect.String:
		e.stringv(tag, in)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if in.Type() == durationType {
			e.stringv(tag, reflect.ValueOf(time.Duration(in.Int()).String()))
		} else {
			e.intv(tag, in)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		e.uintv(tag, in)
	case reflect.Float32, reflect.Float64:
		e.floatv(tag, in)
	case reflect.Bool:
		e.boolv(tag, in)
	default:
		panic("cannot marshal type: " + in.Type().String())
	}
}

func (e *encoder) mapv(tag string, in reflect.Value) {
	e.mappingv(tag, func() {
		type entry struct {
			key, value reflect.Value
			encoded    interface{}
			events     []yaml_event_t
			order      string
			captured   bool
		}
		var entries []entry
		iter := in.MapRange()
		for iter.Next() {
			if cyclicKey(iter.Key()) {
				failf("cannot marshal cyclic mapping key")
			}
			entries = append(entries, entry{key: iter.Key(), value: iter.Value()})
		}
		capture := func(item *entry) {
			if item.captured {
				return
			}
			item.encoded, item.events = e.marshalMappingKey(item.key)
			var order strings.Builder
			for _, event := range item.events {
				fmt.Fprintf(&order, "%d:%q:%q:%q:%t:%t:%d;", event.typ, event.anchor, event.tag, event.value, event.implicit, event.quoted_implicit, event.style)
			}
			item.order = order.String()
			item.captured = true
		}
		sort.Slice(entries, func(i, j int) bool {
			keys := keyList{entries[i].key, entries[j].key}
			return keys.Less(0, 1)
		})
		var groups [][2]int
		for start := 0; start < len(entries); {
			end := start + 1
			for end < len(entries) {
				keys := keyList{entries[start].key, entries[end].key}
				if keys.Less(0, 1) || keys.Less(1, 0) {
					break
				}
				end++
			}
			if end-start > 1 {
				groups = append(groups, [2]int{start, end})
			}
			start = end
		}
		for _, bounds := range groups {
			group := entries[bounds[0]:bounds[1]]
			for i := range group {
				capture(&group[i])
			}
			sort.Slice(group, func(i, j int) bool {
				return group[i].order < group[j].order
			})
		}
		var keys mapSliceKeys
		for _, entry := range entries {
			if entry.captured {
				e.emitCapturedMappingKey(entry.encoded, entry.events, &keys)
			} else {
				e.emitMappingKey(entry.key, &keys)
			}
			e.marshal("", entry.value)
		}
	})
}

func cyclicKey(key reflect.Value) bool {
	seen := make(map[interface{}]bool)
	for key.IsValid() && (key.Kind() == reflect.Ptr || key.Kind() == reflect.Interface) && !key.IsNil() {
		if key.Kind() == reflect.Ptr {
			pointer := key.Interface()
			if seen[pointer] {
				return true
			}
			seen[pointer] = true
		}
		key = key.Elem()
	}
	return false
}

func (e *encoder) emitMappingKey(value reflect.Value, keys *mapSliceKeys) {
	key, events := e.marshalMappingKey(value)
	e.emitCapturedMappingKey(key, events, keys)
}

func (e *encoder) emitCapturedMappingKey(key interface{}, events []yaml_event_t, keys *mapSliceKeys) {
	if keys.contains(key) {
		failf("cannot marshal duplicate mapping key")
	}
	keys.add(key)
	if len(e.keyEvents) != 0 {
		parent := e.keyEvents[len(e.keyEvents)-1]
		*parent = append(*parent, events...)
		return
	}
	for _, event := range events {
		e.event = event
		e.emit()
	}
}

type encodedScalar struct {
	tag   string
	value interface{}
}

func (e *encoder) marshalMappingKey(key reflect.Value) (interface{}, []yaml_event_t) {
	var events []yaml_event_t
	e.keyEvents = append(e.keyEvents, &events)
	defer func() {
		last := len(e.keyEvents) - 1
		e.keyEvents[last] = nil
		e.keyEvents = e.keyEvents[:last]
	}()
	e.marshal("", key)
	pos := 0
	return encodedKey(events, &pos, e.inFlow), events
}

func encodedKey(events []yaml_event_t, pos *int, flow bool) interface{} {
	event := events[*pos]
	*pos++
	switch event.typ {
	case yaml_SCALAR_EVENT:
		tag := string(event.tag)
		value := interface{}(string(event.value))
		plain := yaml_scalar_style_t(event.style) == yaml_PLAIN_SCALAR_STYLE
		if plain && flow {
			var emitter yaml_emitter_t
			yaml_emitter_analyze_scalar(&emitter, event.value)
			plain = emitter.scalar_data.flow_plain_allowed
		}
		if tag != "" || plain {
			tag, value = resolve(tag, string(event.value))
		} else {
			tag = yaml_STR_TAG
		}
		if timestamp, ok := value.(time.Time); ok {
			value = timestamp.UTC()
		}
		return encodedScalar{tag, mappingKeyIdentity(value)}
	case yaml_SEQUENCE_START_EVENT:
		flow = flow || event.sequence_style() == yaml_FLOW_SEQUENCE_STYLE
		var sequence []interface{}
		for events[*pos].typ != yaml_SEQUENCE_END_EVENT {
			sequence = append(sequence, encodedKey(events, pos, flow))
		}
		*pos++
		return sequence
	case yaml_MAPPING_START_EVENT:
		flow = flow || event.mapping_style() == yaml_FLOW_MAPPING_STYLE
		var mapping MapSlice
		for events[*pos].typ != yaml_MAPPING_END_EVENT {
			mapping = append(mapping, MapItem{encodedKey(events, pos, flow), encodedKey(events, pos, flow)})
		}
		*pos++
		return mapping
	default:
		panic("unexpected YAML event in mapping key")
	}
}

func (e *encoder) itemsv(tag string, in reflect.Value) {
	e.mappingv(tag, func() {
		var keys mapSliceKeys
		for i := 0; i < in.Len(); i++ {
			item := in.Index(i).Interface().(MapItem)
			e.emitMappingKey(reflect.ValueOf(item.Key), &keys)
			e.marshal("", reflect.ValueOf(item.Value))
		}
	})
}

func (e *encoder) structv(tag string, in reflect.Value) {
	sinfo, err := getStructInfo(in.Type())
	if err != nil {
		panic(err)
	}
	e.mappingv(tag, func() {
		for _, info := range sinfo.FieldsList {
			var value reflect.Value
			if info.Inline == nil {
				value = in.Field(info.Num)
			} else {
				value = in.FieldByIndex(info.Inline)
			}
			if info.OmitEmpty && isZero(value) {
				continue
			}
			e.marshal("", reflect.ValueOf(info.Key))
			flow := e.flow
			e.flow = info.Flow
			e.marshal("", value)
			e.flow = flow
		}
		if sinfo.InlineMap != nil {
			m := in.FieldByIndex(sinfo.InlineMap)
			if m.Len() > 0 {
				e.flow = false
				keys := keyList(m.MapKeys())
				sort.Sort(keys)
				for _, k := range keys {
					if _, found := sinfo.FieldsMap[k.String()]; found {
						panic(fmt.Sprintf("Can't have key %q in inlined map; conflicts with struct field", k.String()))
					}
					e.marshal("", k)
					e.flow = false
					e.marshal("", m.MapIndex(k))
				}
			}
		}
	})
}

func (e *encoder) mappingv(tag string, f func()) {
	implicit := tag == ""
	style := yaml_BLOCK_MAPPING_STYLE
	if e.flow {
		e.flow = false
		style = yaml_FLOW_MAPPING_STYLE
	}
	previousFlow := e.inFlow
	e.inFlow = e.inFlow || style == yaml_FLOW_MAPPING_STYLE
	defer func() { e.inFlow = previousFlow }()
	yaml_mapping_start_event_initialize(&e.event, nil, []byte(tag), implicit, style)
	e.emit()
	f()
	yaml_mapping_end_event_initialize(&e.event)
	e.emit()
}

func (e *encoder) slicev(tag string, in reflect.Value) {
	implicit := tag == ""
	style := yaml_BLOCK_SEQUENCE_STYLE
	if e.flow {
		e.flow = false
		style = yaml_FLOW_SEQUENCE_STYLE
	}
	previousFlow := e.inFlow
	e.inFlow = e.inFlow || style == yaml_FLOW_SEQUENCE_STYLE
	defer func() { e.inFlow = previousFlow }()
	e.must(yaml_sequence_start_event_initialize(&e.event, nil, []byte(tag), implicit, style))
	e.emit()
	n := in.Len()
	for i := 0; i < n; i++ {
		e.marshal("", in.Index(i))
	}
	e.must(yaml_sequence_end_event_initialize(&e.event))
	e.emit()
}

// isBase60 returns whether s is in base 60 notation as defined in YAML 1.1.
//
// The base 60 float notation in YAML 1.1 is a terrible idea and is unsupported
// in YAML 1.2 and by this package, but these should be marshalled quoted for
// the time being for compatibility with other parsers.
func isBase60Float(s string) (result bool) {
	// Fast path.
	if s == "" {
		return false
	}
	c := s[0]
	if !(c == '+' || c == '-' || c >= '0' && c <= '9') || strings.IndexByte(s, ':') < 0 {
		return false
	}
	// Do the full match.
	return base60float.MatchString(s)
}

// From http://yaml.org/type/float.html, except the regular expression there
// is bogus. In practice parsers do not enforce the "\.[0-9_]*" suffix.
var base60float = regexp.MustCompile(`^[-+]?[0-9][0-9_]*(?::[0-5]?[0-9])+(?:\.[0-9_]*)?$`)

func (e *encoder) stringv(tag string, in reflect.Value) {
	var style yaml_scalar_style_t
	s := in.String()
	canUsePlain := true
	switch {
	case !utf8.ValidString(s):
		if tag == yaml_BINARY_TAG {
			failf("explicitly tagged !!binary data must be base64-encoded")
		}
		if tag != "" {
			failf("cannot marshal invalid UTF-8 data as %s", shortTag(tag))
		}
		// It can't be encoded directly as YAML so use a binary tag
		// and encode it as base64.
		tag = yaml_BINARY_TAG
		s = encodeBase64(s)
	case tag == "":
		// Check to see if it would resolve to a specific
		// tag when encoded unquoted. If it doesn't,
		// there's no need to quote it.
		rtag, _ := resolve("", s)
		canUsePlain = rtag == yaml_STR_TAG && !isBase60Float(s)
	}
	// Note: it's possible for user code to emit invalid YAML
	// if they explicitly specify a tag and a string containing
	// text that's incompatible with that tag.
	switch {
	case strings.Contains(s, "\n"):
		style = yaml_LITERAL_SCALAR_STYLE
	case canUsePlain:
		style = yaml_PLAIN_SCALAR_STYLE
	default:
		style = yaml_DOUBLE_QUOTED_SCALAR_STYLE
	}
	e.emitScalar(s, "", tag, style)
}

func (e *encoder) boolv(tag string, in reflect.Value) {
	var s string
	if in.Bool() {
		s = "true"
	} else {
		s = "false"
	}
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) intv(tag string, in reflect.Value) {
	s := strconv.FormatInt(in.Int(), 10)
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) uintv(tag string, in reflect.Value) {
	s := strconv.FormatUint(in.Uint(), 10)
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) timev(tag string, in reflect.Value) {
	t := in.Interface().(time.Time)
	if _, offset := t.Zone(); offset%60 != 0 {
		t = t.UTC()
	}
	text, err := t.MarshalText()
	if err != nil {
		failf("cannot marshal timestamp: %v", err)
	}
	s := string(text)
	if tag == "" && e.inFlow {
		var emitter yaml_emitter_t
		yaml_emitter_analyze_scalar(&emitter, []byte(s))
		if !emitter.scalar_data.flow_plain_allowed {
			tag = yaml_TIMESTAMP_TAG
		}
	}
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) floatv(tag string, in reflect.Value) {
	// Issue #352: When formatting, use the precision of the underlying value
	precision := 64
	if in.Kind() == reflect.Float32 && len(e.keyEvents) == 0 {
		precision = 32
	}

	s := strconv.FormatFloat(in.Float(), 'g', -1, precision)
	switch s {
	case "+Inf":
		s = ".inf"
	case "-Inf":
		s = "-.inf"
	case "NaN":
		s = ".nan"
	default:
		if len(e.keyEvents) != 0 && !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
	}
	e.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) nilv() {
	e.emitScalar("null", "", "", yaml_PLAIN_SCALAR_STYLE)
}

func (e *encoder) emitScalar(value, anchor, tag string, style yaml_scalar_style_t) {
	implicit := tag == ""
	e.must(yaml_scalar_event_initialize(&e.event, []byte(anchor), []byte(tag), []byte(value), implicit, implicit, style))
	e.emit()
}
