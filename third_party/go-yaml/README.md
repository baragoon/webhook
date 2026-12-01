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
use repeated calls to Decoder.Decode for multi-document streams. Base-60
floats from YAML 1.1 are purposefully not supported since they're a poor
design and are gone in YAML 1.2.
Documents after the first must start with an explicit `---` marker.
Documents explicitly declaring `%YAML 1.2` are rejected by the parser.
For explicitly declared `%YAML 1.1` documents, `!!int` values must follow
YAML 1.1 integer syntax; without a version directive, the compatibility
fallback for decimal integers with leading zeroes is retained.

Installation and usage
----------------------

The import path for the package is *go.yaml.in/yaml/v2*.

To install the upstream module from an existing Go module, run:

    go get go.yaml.in/yaml/v2

API documentation
-----------------

Upstream API documentation: <https://pkg.go.dev/go.yaml.in/yaml/v2>

The local fork is incomplete until the follow-up staging changes are added,
so it cannot be tested on its own yet. To test the application from the
repository root in the meantime, run:

    go test ./...

This command does not test the staged fork.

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
