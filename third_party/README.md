# Local YAML forks

The local forks are based on `go.yaml.in/yaml/v2` v2.4.2 and
`sigs.k8s.io/yaml` v1.6.0. They contain compatibility fixes not yet available
in those upstream releases. Both forks are packages within the webhook module,
so versioned installation does not depend on local module replacements.

Both local forks require Go 1.27.4 or newer.
Its strict decoder checks overridden merge defaults for duplicate keys and
invalid merge operands, but only decodes effective values into destination
types. Its encoder rejects map keys that produce the same YAML key.
Anchor and alias names may end in `:`. If both `key` and `key:` are defined,
use `{*key : value}` to distinguish the shorter alias in a mapping.
Its JSON conversion fork retains original timestamp key spellings through
the go-yaml fork's string-timestamp-key decoding mode. During unmarshalling,
it also uses merge priority to select explicit values over defaults that
match the same JSON struct field, without collapsing keys in map destinations.

Known limitations of the JSON conversion fork:

- For map keys implementing `encoding.TextUnmarshaler`, strict unmarshalling
  can miss collisions between different spellings that decode to the same key.
  When both values decode successfully to the same key, an explicit value
  wins, but an inherited value can cause a decode error before it is applied.
  Avoid using equivalent custom keys with different spellings, including in merges.
- When unmarshalling into an existing destination with aliased sequence
  elements, conversion can use stale destination types if an earlier decoded
  field changes a shared value. Avoid sharing mutable destination values across
  fields when unmarshalling.

Run the application and fork regression tests from the repository root with:

```sh
go test ./...
```
