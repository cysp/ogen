package jsoncodec

import "encoding/json/jsontext"

// MarshalFunc encodes a value whose OpenAPI representation depends on its
// use site, such as a slice of dates or an integer carried in a JSON string.
type MarshalFunc func(*jsontext.Encoder) error

// MarshalJSONTo implements json.MarshalerTo.
func (f MarshalFunc) MarshalJSONTo(e *jsontext.Encoder) error { return f(e) }
