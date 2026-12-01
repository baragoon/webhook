package yaml

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestByteInputDefersLookaheadError(t *testing.T) {
	p := newParser([]byte{'a', 'b', 0xff})
	defer p.destroy()
	if !yaml_parser_update_buffer(&p.parser, 1) {
		t.Fatalf("buffered character rejected: %s", p.parser.problem)
	}

	if p.parser.buffer[p.parser.buffer_pos] != 'a' {
		t.Fatalf("first character = %q", p.parser.buffer[p.parser.buffer_pos])
	}
	if yaml_parser_update_buffer(&p.parser, 3) || !strings.Contains(p.parser.problem, "invalid leading UTF-8 octet") {
		t.Fatalf("pending error = %q", p.parser.problem)
	}

	p2 := newParser([]byte{'a', 'b', 0xff})
	defer p2.destroy()
	if yaml_parser_update_buffer(&p2.parser, 3) || !strings.Contains(p2.parser.problem, "invalid leading UTF-8 octet") {
		t.Fatalf("insufficient lookahead error = %q", p2.parser.problem)
	}
}

func TestBlockScalarNeedsOnlyDocumentMarkerLookahead(t *testing.T) {
	sentinel := errors.New("after marker")
	d := NewDecoder(&dataAndErrorReader{data: []byte("|\nvalue\n...\n"), err: sentinel})
	var value string
	if err := d.Decode(&value); err != nil || value != "value\n" {
		t.Fatalf("document = %q, %v", value, err)
	}
	if err := d.Decode(&value); err == nil || !strings.Contains(err.Error(), sentinel.Error()) {
		t.Fatalf("next decode error = %v", err)
	}
}

func TestReaderErrorAfterUnterminatedDocumentEnd(t *testing.T) {
	sentinel := errors.New("after document")
	for _, tt := range []struct {
		doc  string
		want interface{}
	}{
		{"[one, two]\n...", []interface{}{"one", "two"}},
		{"|\n  value\n...", "value\n"},
		{"---\n...", nil},
	} {
		for _, reader := range []io.Reader{
			&dataAndErrorReader{data: []byte(tt.doc), err: sentinel},
			iotest.OneByteReader(&dataAndErrorReader{data: []byte(tt.doc), err: sentinel}),
		} {
			decoder := NewDecoder(reader)
			var got interface{}
			if err := decoder.Decode(&got); err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("%T %q: document = %#v, %v", reader, tt.doc, got, err)
			}
			if err := decoder.Decode(&got); err == nil || !strings.Contains(err.Error(), sentinel.Error()) {
				t.Fatalf("%T %q: next error = %v", reader, tt.doc, err)
			}
		}
	}
}

func TestReaderErrorDoesNotCompleteInvalidMarker(t *testing.T) {
	sentinel := errors.New("after incomplete data")
	for _, doc := range [][]byte{
		[]byte("---\na: 1\n... \xc2"),
		[]byte("---\na: 1\n... \xff"),
		[]byte("---\na: 1\n... invalid"),
	} {
		decoder := NewDecoder(&dataAndErrorReader{data: doc, err: sentinel})
		var got interface{}
		if err := decoder.Decode(&got); err == nil {
			t.Errorf("%q: accepted incomplete or invalid marker: %#v", doc, got)
		}
	}

}

func TestReaderErrorAfterUTF16DocumentEnd(t *testing.T) {
	sentinel := errors.New("after UTF-16 document")
	data := []byte{0xff, 0xfe}
	for _, c := range []byte("---\na: 1\n...") {
		data = append(data, c, 0)
	}
	decoder := NewDecoder(&dataAndErrorReader{data: data, err: sentinel})
	var got map[string]int
	if err := decoder.Decode(&got); err != nil || !reflect.DeepEqual(got, map[string]int{"a": 1}) {
		t.Fatalf("document = %#v, %v", got, err)
	}
	if err := decoder.Decode(&got); err == nil || !strings.Contains(err.Error(), sentinel.Error()) {
		t.Fatalf("next error = %v", err)
	}
}
