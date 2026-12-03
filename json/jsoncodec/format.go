// Package jsoncodec implements OpenAPI wire formats for Go's streaming JSON codec.
package jsoncodec

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/ogen-go/ogen/conv"
)

// readString requires a JSON string. Unmarshaling directly into a Go string
// would also accept JSON null and silently produce an empty string.
func readString(d *jsontext.Decoder) (string, error) {
	t, err := d.ReadToken()
	if err != nil {
		return "", err
	}
	if t.Kind() != jsontext.KindString {
		return "", &jsonv2.SemanticError{
			ByteOffset: d.InputOffset(), JSONPointer: d.StackPointer(),
			JSONKind: t.Kind(), GoType: reflect.TypeFor[string](),
		}
	}
	return t.String(), nil
}

func parseString[T any](d *jsontext.Decoder, parse func(string) (T, error)) (T, error) {
	s, err := readString(d)
	if err != nil {
		var zero T
		return zero, err
	}
	return parse(s)
}

// EncodeTimeFormat encodes a time.Time using the given layout.
func EncodeTimeFormat(e *jsontext.Encoder, v time.Time, layout string) error {
	return e.WriteToken(jsontext.String(v.Format(layout)))
}

// DecodeTimeFormat decodes a time.Time using the given layout.
func DecodeTimeFormat(d *jsontext.Decoder, layout string) (time.Time, error) {
	return parseString(d, func(s string) (time.Time, error) { return time.Parse(layout, s) })
}

// EncodeUUIDOf encodes a UUID of any 16-byte UUID type.
func EncodeUUIDOf[T ~[16]byte](e *jsontext.Encoder, v T) error {
	return e.WriteToken(jsontext.String(conv.UUIDOfToString(v)))
}

// DecodeUUIDOf decodes a UUID of any 16-byte UUID type.
func DecodeUUIDOf[T ~[16]byte](d *jsontext.Decoder) (T, error) {
	return parseString(d, conv.ToUUIDOf[T])
}

// DecodeURI decodes the URI format.
func DecodeURI(d *jsontext.Decoder) (url.URL, error) {
	s, err := readString(d)
	if err != nil {
		return url.URL{}, err
	}
	u, err := url.ParseRequestURI(s)
	if err != nil {
		return url.URL{}, err
	}
	return *u, nil
}

// DecodeIPv4 decodes the IPv4 format.
func DecodeIPv4(d *jsontext.Decoder) (netip.Addr, error) {
	return decodeIPVersion(d, netip.Addr.Is4)
}

// DecodeIPv6 decodes the IPv6 format.
func DecodeIPv6(d *jsontext.Decoder) (netip.Addr, error) {
	return decodeIPVersion(d, netip.Addr.Is6)
}

func decodeIPVersion(d *jsontext.Decoder, valid func(netip.Addr) bool) (netip.Addr, error) {
	v, err := DecodeIP(d)
	if err == nil && !valid(v) {
		err = errors.New("wrong ip version")
	}
	return v, err
}

// EncodeDecimal encodes the Decimal format.
func EncodeDecimal(e *jsontext.Encoder, v decimal.Decimal) error {
	return e.WriteValue(jsontext.Value(v.String()))
}

// DecodeDecimal decodes the Decimal format.
func DecodeDecimal(d *jsontext.Decoder) (decimal.Decimal, error) {
	t, err := d.ReadToken()
	if err != nil {
		return decimal.Decimal{}, err
	}
	if t.Kind() != jsontext.KindNumber {
		return decimal.Decimal{}, &jsonv2.SemanticError{
			JSONKind: t.Kind(), JSONPointer: d.StackPointer(),
			GoType: reflect.TypeFor[decimal.Decimal](),
		}
	}
	return decimal.NewFromString(t.String())
}

// EncodeStringNumber and DecodeStringNumber implement the OpenAPI string representation of a Go number.
func EncodeStringNumber[T any](e *jsontext.Encoder, v T) error {
	return jsonv2.MarshalEncode(e, v, jsonv2.StringifyNumbers(true))
}

// DecodeStringNumber decodes the StringNumber format.
func DecodeStringNumber[T any](d *jsontext.Decoder) (T, error) {
	var v T
	if d.PeekKind() != jsontext.KindString {
		_, err := readString(d)
		return v, err
	}
	err := jsonv2.UnmarshalDecode(d, &v, jsonv2.StringifyNumbers(true))
	return v, err
}

// EncodeTime encodes the Time format.
func EncodeTime(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.TimeToString(v)))
}

// DecodeTime decodes the Time format.
func DecodeTime(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToTime)
}

// EncodeDate encodes the Date format.
func EncodeDate(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.DateToString(v)))
}

// DecodeDate decodes the Date format.
func DecodeDate(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToDate)
}

// EncodeDateTime encodes the DateTime format.
func EncodeDateTime(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.DateTimeToString(v)))
}

// DecodeDateTime decodes the DateTime format.
func DecodeDateTime(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToDateTime)
}

// EncodeHTTPDate encodes the HTTPDate format.
func EncodeHTTPDate(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.HTTPDateToString(v)))
}

// DecodeHTTPDate decodes the HTTPDate format.
func DecodeHTTPDate(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToHTTPDate)
}

// EncodeDuration encodes the Duration format.
func EncodeDuration(e *jsontext.Encoder, v time.Duration) error {
	return e.WriteToken(jsontext.String(conv.DurationToString(v)))
}

// DecodeDuration decodes the Duration format.
func DecodeDuration(d *jsontext.Decoder) (time.Duration, error) {
	return parseString(d, conv.ToDuration)
}

// EncodeUUID encodes the UUID format.
func EncodeUUID(e *jsontext.Encoder, v uuid.UUID) error {
	return e.WriteToken(jsontext.String(conv.UUIDToString(v)))
}

// DecodeUUID decodes the UUID format.
func DecodeUUID(d *jsontext.Decoder) (uuid.UUID, error) {
	return parseString(d, conv.ToUUID)
}

// EncodeIP encodes the IP format.
func EncodeIP(e *jsontext.Encoder, v netip.Addr) error {
	return e.WriteToken(jsontext.String(conv.AddrToString(v)))
}

// DecodeIP decodes the IP format.
func DecodeIP(d *jsontext.Decoder) (netip.Addr, error) {
	return parseString(d, conv.ToAddr)
}

// EncodeIPv4 encodes the IPv4 format.
func EncodeIPv4(e *jsontext.Encoder, v netip.Addr) error {
	return e.WriteToken(jsontext.String(conv.AddrToString(v)))
}

// EncodeIPv6 encodes the IPv6 format.
func EncodeIPv6(e *jsontext.Encoder, v netip.Addr) error {
	return e.WriteToken(jsontext.String(conv.AddrToString(v)))
}

// EncodeMAC encodes the MAC format.
func EncodeMAC(e *jsontext.Encoder, v net.HardwareAddr) error {
	return e.WriteToken(jsontext.String(conv.MACToString(v)))
}

// DecodeMAC decodes the MAC format.
func DecodeMAC(d *jsontext.Decoder) (net.HardwareAddr, error) {
	return parseString(d, conv.ToMAC)
}

// EncodeURI encodes the URI format.
func EncodeURI(e *jsontext.Encoder, v url.URL) error {
	return e.WriteToken(jsontext.String(conv.URLToString(v)))
}

// EncodeStringDecimal encodes the StringDecimal format.
func EncodeStringDecimal(e *jsontext.Encoder, v decimal.Decimal) error {
	return e.WriteToken(jsontext.String(conv.DecimalToString(v)))
}

// DecodeStringDecimal decodes the StringDecimal format.
func DecodeStringDecimal(d *jsontext.Decoder) (decimal.Decimal, error) {
	return parseString(d, conv.ToDecimal)
}

// EncodeStringUnixSeconds encodes the StringUnixSeconds format.
func EncodeStringUnixSeconds(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.UnixSecondsToString(v)))
}

// DecodeStringUnixSeconds decodes the StringUnixSeconds format.
func DecodeStringUnixSeconds(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToUnixSeconds)
}

// EncodeStringUnixNano encodes the StringUnixNano format.
func EncodeStringUnixNano(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.UnixNanoToString(v)))
}

// DecodeStringUnixNano decodes the StringUnixNano format.
func DecodeStringUnixNano(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToUnixNano)
}

// EncodeStringUnixMicro encodes the StringUnixMicro format.
func EncodeStringUnixMicro(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.UnixMicroToString(v)))
}

// DecodeStringUnixMicro decodes the StringUnixMicro format.
func DecodeStringUnixMicro(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToUnixMicro)
}

// EncodeStringUnixMilli encodes the StringUnixMilli format.
func EncodeStringUnixMilli(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.String(conv.UnixMilliToString(v)))
}

// DecodeStringUnixMilli decodes the StringUnixMilli format.
func DecodeStringUnixMilli(d *jsontext.Decoder) (time.Time, error) {
	return parseString(d, conv.ToUnixMilli)
}

// EncodeUnixSeconds encodes the UnixSeconds format.
func EncodeUnixSeconds(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.Int(v.Unix()))
}

// DecodeUnixSeconds decodes the UnixSeconds format.
func DecodeUnixSeconds(d *jsontext.Decoder) (time.Time, error) {
	return parseUnix(d, conv.ToUnixSeconds)
}

// EncodeUnixNano encodes the UnixNano format.
func EncodeUnixNano(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.Int(v.UnixNano()))
}

// DecodeUnixNano decodes the UnixNano format.
func DecodeUnixNano(d *jsontext.Decoder) (time.Time, error) {
	return parseUnix(d, conv.ToUnixNano)
}

// EncodeUnixMicro encodes the UnixMicro format.
func EncodeUnixMicro(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.Int(v.UnixMicro()))
}

// DecodeUnixMicro decodes the UnixMicro format.
func DecodeUnixMicro(d *jsontext.Decoder) (time.Time, error) {
	return parseUnix(d, conv.ToUnixMicro)
}

// EncodeUnixMilli encodes the UnixMilli format.
func EncodeUnixMilli(e *jsontext.Encoder, v time.Time) error {
	return e.WriteToken(jsontext.Int(v.UnixMilli()))
}

// DecodeUnixMilli decodes the UnixMilli format.
func DecodeUnixMilli(d *jsontext.Decoder) (time.Time, error) {
	return parseUnix(d, conv.ToUnixMilli)
}

func parseUnix(d *jsontext.Decoder, parse func(string) (time.Time, error)) (time.Time, error) {
	t, err := d.ReadToken()
	if err != nil {
		return time.Time{}, err
	}
	if t.Kind() != jsontext.KindNumber {
		return time.Time{}, &jsonv2.SemanticError{JSONKind: t.Kind(), JSONPointer: d.StackPointer(), GoType: reflect.TypeFor[time.Time]()}
	}
	return parse(t.String())
}
