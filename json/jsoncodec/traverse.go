package jsoncodec

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Expect reads one token of the specified kind.
func Expect(d *jsontext.Decoder, kind jsontext.Kind) error {
	token, err := d.ReadToken()
	if err != nil {
		return err
	}
	if token.Kind() != kind {
		return &json.SemanticError{JSONPointer: d.StackPointer(), JSONKind: token.Kind(), Err: fmt.Errorf("expected %s", kind)}
	}
	return nil
}

// ReadNonNull decodes a value whose OpenAPI schema excludes null.
func ReadNonNull(d *jsontext.Decoder, dst any) error {
	if d.PeekKind() == 'n' {
		if _, err := d.ReadToken(); err != nil {
			return err
		}
		return &json.SemanticError{JSONPointer: d.StackPointer(), JSONKind: 'n', Err: fmt.Errorf("unexpected null")}
	}
	return json.UnmarshalDecode(d, dst)
}

// Object decodes the members of one JSON object.
func Object(d *jsontext.Decoder, member func(string) error) error {
	if err := Expect(d, '{'); err != nil {
		return err
	}
	for d.PeekKind() != '}' {
		name, err := d.ReadToken()
		if err != nil {
			return err
		}
		if err := member(name.String()); err != nil {
			return err
		}
	}
	return Expect(d, '}')
}

// Array decodes the elements of one JSON array.
func Array(d *jsontext.Decoder, element func() error) error {
	if err := Expect(d, '['); err != nil {
		return err
	}
	for d.PeekKind() != ']' {
		if err := element(); err != nil {
			return err
		}
	}
	return Expect(d, ']')
}

// Replay provides another view of a captured value for union discrimination.
func Replay(data jsontext.Value, d *jsontext.Decoder) *jsontext.Decoder {
	return jsontext.NewDecoder(bytes.NewReader(data), d.Options())
}

// Members visits map members in the order selected by the caller.
func Members[M ~map[string]V, V any](e *jsontext.Encoder, m M) iter.Seq2[string, V] {
	if deterministic, _ := json.GetOption(e.Options(), json.Deterministic); deterministic {
		return func(yield func(string, V) bool) {
			for _, key := range slices.Sorted(maps.Keys(m)) {
				if !yield(key, m[key]) {
					return
				}
			}
		}
	}
	return maps.All(m)
}

// DiscriminatorKind maps both boolean literals to a single schema kind.
func DiscriminatorKind(d *jsontext.Decoder) jsontext.Kind {
	kind := d.PeekKind()
	if kind == jsontext.KindFalse {
		return jsontext.KindTrue
	}
	return kind
}

// WriteInline appends members of an inlined union object. A property can also be
// described by the containing schema or by another union. The first emitted
// value for each name wins, so the result has unique names.
func WriteInline(e *jsontext.Encoder, value any, seen map[string]struct{}) error {
	raw, err := json.Marshal(value, e.Options())
	if err != nil {
		return err
	}
	d := jsontext.NewDecoder(bytes.NewReader(raw), e.Options())
	return Object(d, func(name string) error {
		if _, exists := seen[name]; exists {
			return d.SkipValue()
		}
		seen[name] = struct{}{}
		member, err := d.ReadValue()
		if err != nil {
			return err
		}
		if err := e.WriteToken(jsontext.String(name)); err != nil {
			return err
		}
		return e.WriteValue(member)
	})
}

// Names records which top-level members belong to at least one view of an
// object with an inlined union. Nested objects enforce their own schemas.
type Names map[string]struct{}

// Add records a recognized property when the caller requested strict decoding.
func (names Names) Add(name string) {
	if names != nil {
		names[name] = struct{}{}
	}
}

// RejectUnknown reports the caller's unknown-member policy.
func RejectUnknown(d *jsontext.Decoder) bool {
	reject, _ := json.GetOption(d.Options(), json.RejectUnknownMembers)
	return reject
}

// Unknown reports the current unrecognized member.
func Unknown(d *jsontext.Decoder) error {
	return &json.SemanticError{JSONPointer: d.StackPointer(), Err: json.ErrUnknownName}
}

// ProjectNames starts a shared name set if this object owns the strict check.
func ProjectNames(d *jsontext.Decoder, names Names) (Names, bool) {
	if names != nil || !RejectUnknown(d) {
		return names, false
	}
	return make(Names), true
}

// Check reports the first wire name unclaimed by every view.
func (names Names) Check(raw jsontext.Value, parent *jsontext.Decoder) error {
	d := Replay(raw, parent)
	return Object(d, func(name string) error {
		if _, ok := names[name]; !ok {
			return Unknown(d)
		}
		return d.SkipValue()
	})
}

// Rebase restores a captured value's position to errors from a replay decoder.
//
//nolint:gocritic // A deferred call updates the generated method's named error on return.
func Rebase(path jsontext.Pointer, offset int64, result *error) {
	switch err := (*result).(type) {
	case *json.SemanticError:
		rebased := *err
		rebased.JSONPointer = path + rebased.JSONPointer
		rebased.ByteOffset += offset
		*result = &rebased
	case *jsontext.SyntacticError:
		rebased := *err
		rebased.JSONPointer = path + rebased.JSONPointer
		rebased.ByteOffset += offset
		*result = &rebased
	}
}
