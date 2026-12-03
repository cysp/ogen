package ogenerrors

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"net/http"

	"github.com/go-faster/errors"

	ht "github.com/ogen-go/ogen/http"
	"github.com/ogen-go/ogen/validate"
)

// ErrorHandler is an error handler.
type ErrorHandler func(ctx context.Context, w http.ResponseWriter, r *http.Request, err error)

// ErrorCode returns HTTP code for given error.
//
// The default code is http.StatusInternalServerError.
func ErrorCode(err error) (code int) {
	code = http.StatusInternalServerError

	var (
		ctError *validate.InvalidContentTypeError
		ogenErr Error
	)
	switch {
	case errors.Is(err, ht.ErrNotImplemented):
		code = http.StatusNotImplemented
	case errors.As(err, &ctError):
		// Takes precedence over Error.
		code = http.StatusUnsupportedMediaType
	case errors.As(err, &ogenErr):
		code = ogenErr.Code()
	}

	return code
}

// DefaultErrorHandler is the default error handler.
func DefaultErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	code := ErrorCode(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	// An arbitrary Go error may contain invalid UTF-8.
	_ = jsonv2.MarshalWrite(w, struct {
		Message string `json:"error_message"`
	}{err.Error()}, jsontext.AllowInvalidUTF8(true))
}
