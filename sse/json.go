package sse

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"time"
)

// JSONData returns the event payload for an OpenAPI JSON Schema. A schema
// accepting strings can also receive unquoted SSE text.
func (e Event) JSONData(acceptsString bool) (jsontext.Value, error) {
	data := jsontext.Value(e.Data)
	if acceptsString && !data.IsValid() {
		return jsonv2.Marshal(e.Data)
	}
	return data, nil
}

type jsonEnvelope struct {
	ID    string         `json:"id"`
	Event string         `json:"event"`
	Data  jsontext.Value `json:"data"`
	Retry *int64         `json:"retry,omitzero"`
}

// JSONEnvelope returns the full event object consumed by a generated event
// schema. The SSE reconnection delay is expressed in milliseconds.
func (e Event) JSONEnvelope(acceptsString bool) ([]byte, error) {
	data, err := e.JSONData(acceptsString)
	if err != nil {
		return nil, err
	}
	envelope := jsonEnvelope{ID: e.ID, Event: e.Type, Data: data}
	if e.Retry != nil {
		millis := e.Retry.Milliseconds()
		envelope.Retry = &millis
	}
	return jsonv2.Marshal(envelope)
}

// ParseJSONEnvelope turns a generated model's JSON object into an SSE event.
// String data is sent verbatim. Objects, arrays and other values retain their
// JSON representation in the data field.
func ParseJSONEnvelope(data []byte) (Event, error) {
	var envelope jsonEnvelope
	if err := jsonv2.Unmarshal(data, &envelope); err != nil {
		return Event{}, err
	}
	raw := Event{ID: envelope.ID, Type: envelope.Event}
	if envelope.Retry != nil {
		retry := time.Duration(*envelope.Retry) * time.Millisecond
		raw.Retry = &retry
	}
	switch envelope.Data.Kind() {
	case 0, 'n':
	case '"':
		if err := jsonv2.Unmarshal(envelope.Data, &raw.Data); err != nil {
			return Event{}, err
		}
	default:
		raw.Data = string(envelope.Data)
	}
	return raw, nil
}
