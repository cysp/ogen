package jsoncodec

import (
	"encoding"
	"encoding/base64"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

// EncodeExternal lets v2 select a caller codec or a method on the external type.
func EncodeExternal[T any](e *jsontext.Encoder, v T) error {
	return jsonv2.MarshalEncode(e, &v)
}

// DecodeExternal decodes an external value with the current v2 options.
func DecodeExternal[T any](d *jsontext.Decoder) (T, error) {
	var v T
	err := jsonv2.UnmarshalDecode(d, &v)
	return v, err
}

type textMarshaler[T any] interface {
	*T
	encoding.TextMarshaler
}

type textUnmarshaler[T any] interface {
	*T
	encoding.TextUnmarshaler
}

// EncodeText and DecodeText preserve the raw JSON representation of a
// text-marshaling external type used with a non-string OpenAPI schema.
func EncodeText[T any, P textMarshaler[T]](e *jsontext.Encoder, v T) error {
	b, err := P(&v).MarshalText()
	if err != nil {
		return err
	}
	return e.WriteValue(b)
}

// DecodeText passes the raw JSON value to an external text decoder.
func DecodeText[T any, P textUnmarshaler[T]](d *jsontext.Decoder) (T, error) {
	var v T
	b, err := d.ReadValue()
	if err == nil {
		err = P(&v).UnmarshalText(b)
	}
	return v, err
}

type binaryMarshaler[T any] interface {
	*T
	encoding.BinaryMarshaler
}

type binaryUnmarshaler[T any] interface {
	*T
	encoding.BinaryUnmarshaler
}

// EncodeBinary writes an external binary representation as a base64 JSON string.
func EncodeBinary[T any, P binaryMarshaler[T]](e *jsontext.Encoder, v T) error {
	b, err := P(&v).MarshalBinary()
	if err != nil {
		return err
	}
	return e.WriteToken(jsontext.String(base64.StdEncoding.EncodeToString(b)))
}

// DecodeBinary reads a base64 JSON string into an external binary type.
func DecodeBinary[T any, P binaryUnmarshaler[T]](d *jsontext.Decoder) (T, error) {
	var v T
	b, err := parseString(d, base64.StdEncoding.DecodeString)
	if err == nil {
		err = P(&v).UnmarshalBinary(b)
	}
	return v, err
}
