# YAML support for the Go language

Introduction
------------

The yaml package enables Go programs to comfortably encode and decode YAML
values. It was developed within [Canonical](https://www.canonical.com) as
part of the [juju](https://juju.ubuntu.com) project, and is based on a
pure Go port of the well-known [libyaml](http://pyyaml.org/wiki/LibYAML)
C library to parse and generate YAML data quickly and reliably.

Compatibility
-------------

The yaml package supports most of YAML 1.1 and 1.2, including support for
anchors, tags, map merging, etc. Unmarshal reads only the first document;
later input is not fully validated, although read-ahead may report errors
beyond that document. Use repeated calls to Decoder.Decode for multi-document
streams. Base-60
integers and floats from YAML 1.1 are not supported since they're a poor
design and are gone in YAML 1.2.
Documents after the first must start with an explicit `---` marker unless
the preceding document ended with `...`.
If a document has a `%YAML` version directive, only `%YAML 1.1` is accepted;
all other explicit versions, including `%YAML 1.2`, are rejected.
Multiline plain flow keys are accepted, as in YAML 1.2.2 Example 9.4, despite
the specification's single-line restriction for implicit keys. They remain
subject to the 1024-character key limit.
For explicitly declared `%YAML 1.1` documents, `!!int` values must follow
YAML 1.1 integer syntax; without a version directive, explicitly tagged
decimal integers with leading zeroes are parsed as decimal, while untagged
integers retain the legacy compatibility behavior.
`UnmarshalForJSONWithLegacyIntegers`, used by the hook loader, also preserves
legacy base-zero parsing for explicitly tagged integers and legacy U+0085,
U+2028, and U+2029 line-break handling in unversioned documents.
For explicitly versioned YAML 1.1, directives before `%YAML 1.1` must use
ASCII line breaks because the version is not yet known to the scanner.
`MapSlice` decodes keys into ordinary Go values, which can discard YAML tags
or spellings. Distinct source keys may therefore become identical and fail
duplicate-key checks on re-encoding. This fork has no lossless document API.

Installation and usage
----------------------

The upstream import path is *go.yaml.in/yaml/v2*. This fork is included as
`github.com/baragoon/webhook/third_party/go-yaml`.

To install the upstream module from an existing Go module, run:

    go get go.yaml.in/yaml/v2

API documentation
-----------------

Upstream API documentation: <https://pkg.go.dev/go.yaml.in/yaml/v2>

The application uses this fork directly. From the repository root, run:

    go test ./...

This runs both the application's tests and the fork's tests.

U+0085 is a line break in explicitly versioned YAML 1.1 documents; in
unversioned documents it remains scalar or comment content.

For an unversioned document followed by directives for another document,
insert an explicit `...` document end before the directives. This is required
even when the stream was previously interpreted as YAML 1.1.

API stability
-------------

The package API for yaml v2 will remain stable as described in [gopkg.in](https://gopkg.in).


License
-------

Go source not derived from libyaml is licensed under Apache License 2.0; see
[LICENSE](LICENSE). Libyaml-derived files retain the original libyaml license; see
[LICENSE.libyaml](LICENSE.libyaml).


Example
-------

```Go
package main

import (
        "fmt"
        "log"

        "go.yaml.in/yaml/v2"
)

var data = `
a: Easy!
b:
  c: 2
  d: [3, 4]
`

// Note: struct fields must be public in order for unmarshal to
// correctly populate the data.
type T struct {
        A string
        B struct {
                RenamedC int   `yaml:"c"`
                D        []int `yaml:",flow"`
        }
}

func main() {
        t := T{}
    
        err := yaml.Unmarshal([]byte(data), &t)
        if err != nil {
                log.Fatalf("error: %v", err)
        }
        fmt.Printf("--- t:\n%v\n\n", t)
    
        d, err := yaml.Marshal(&t)
        if err != nil {
                log.Fatalf("error: %v", err)
        }
        fmt.Printf("--- t dump:\n%s\n\n", string(d))
    
        m := make(map[interface{}]interface{})
    
        err = yaml.Unmarshal([]byte(data), &m)
        if err != nil {
                log.Fatalf("error: %v", err)
        }
        fmt.Printf("--- m:\n%v\n\n", m)
    
        d, err = yaml.Marshal(&m)
        if err != nil {
                log.Fatalf("error: %v", err)
        }
        fmt.Printf("--- m dump:\n%s\n\n", string(d))
}
```

This example will generate the following output:

```
--- t:
{Easy! {2 [3 4]}}

--- t dump:
a: Easy!
b:
  c: 2
  d: [3, 4]


--- m:
map[a:Easy! b:map[c:2 d:[3 4]]]

--- m dump:
a: Easy!
b:
  c: 2
  d:
  - 3
  - 4
```
