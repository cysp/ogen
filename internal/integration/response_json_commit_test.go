package integration_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_http_responses"
)

type responseCommitHandler struct {
	api.UnimplementedHandler
	message string
}

func (h responseCommitHandler) Combined(context.Context, api.CombinedParams) (api.CombinedRes, error) {
	return &api.CombinedOK{Ok: h.message}, nil
}

func (responseCommitHandler) StreamJSON(context.Context, api.StreamJSONParams) (api.StreamJSONRes, error) {
	return &api.QueryData{1, 2}, nil
}

type failingJSONWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (w *failingJSONWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, io.ErrClosedPipe
}

func TestResponseJSONCommit(t *testing.T) {
	t.Run("encode before committing buffered response", func(t *testing.T) {
		calls := 0
		s, err := api.NewServer(responseCommitHandler{message: string([]byte{0xff})}, api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
			require.Error(t, err)
			require.Empty(t, w.Header().Get("Content-Type"))
			calls++
			w.WriteHeader(http.StatusInternalServerError)
		}))
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/combined?type=200", nil))
		require.Equal(t, http.StatusInternalServerError, rec.Code)
		require.Equal(t, 1, calls)
	})
	for _, tc := range []struct{ name, method, path string }{
		{"buffered", http.MethodGet, "/combined?type=200"},
		{"streamed", http.MethodPost, "/streamJSON?count=2"},
	} {
		t.Run(tc.name+" write fails after commit", func(t *testing.T) {
			calls := 0
			s, err := api.NewServer(responseCommitHandler{message: "ok"}, api.WithErrorHandler(func(context.Context, http.ResponseWriter, *http.Request, error) {
				calls++
			}))
			require.NoError(t, err)
			rec := &failingJSONWriter{ResponseRecorder: httptest.NewRecorder()}
			s.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, 1, rec.writes)
			require.Zero(t, calls)
		})
	}
}
