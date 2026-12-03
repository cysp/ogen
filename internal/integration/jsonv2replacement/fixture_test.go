//go:build go1.27 && goexperiment.jsonv2

package jsonv2replacement_test

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen"
	"github.com/ogen-go/ogen/_testdata/json-v2-replacement/api"
	"github.com/ogen-go/ogen/gen"
	ogenjson "github.com/ogen-go/ogen/json"
	"github.com/ogen-go/ogen/middleware"
	"github.com/ogen-go/ogen/ogenerrors"
)

const valid = `{"text":"hello","count":9007199254740993,"enabled":false}`

func TestRequiredZeroValues(t *testing.T) {
	data, err := jsonv2.Marshal(&api.Message{}, jsonv2.OmitZeroStructFields(true))
	require.NoError(t, err)
	require.JSONEq(t, `{"text":"","count":0,"enabled":false}`, string(data))
	data, err = jsonv2.Marshal(api.Message{}, jsonv2.OmitZeroStructFields(true), jsonv2.WithMarshalers(jsonv2.MarshalFunc(func(string) ([]byte, error) {
		return []byte(`"custom"`), nil
	})))
	require.NoError(t, err)
	require.JSONEq(t, `{"text":"custom","count":0,"enabled":false}`, string(data))
}

func TestModel(t *testing.T) {
	want := api.Message{Text: "hello", Count: 9007199254740993}
	encoded, err := jsonv2.Marshal(want)
	require.NoError(t, err)
	require.JSONEq(t, valid, string(encoded))

	// Assert the replacement's public method set independently of its output.
	var v any = &api.Message{}
	require.Implements(t, (*jsonv2.UnmarshalerFrom)(nil), v)
	require.Implements(t, (*jsonv2.MarshalerTo)(nil), v)
	require.NotImplements(t, (*json.Marshaler)(nil), v)
	require.NotImplements(t, (*json.Unmarshaler)(nil), v)
	require.NotImplements(t, (*ogenjson.Marshaler)(nil), v)
	require.NotImplements(t, (*ogenjson.Unmarshaler)(nil), v)

	var got api.Message
	require.NoError(t, jsonv2.Unmarshal([]byte(valid), &got))
	require.Equal(t, want, got)
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"text":"","count":0,"enabled":false,"extra":1}`), &got))
	require.Equal(t, api.Message{}, got)
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"text":"","count":"7","enabled":true}`), &got, jsonv2.StringifyNumbers(true)))
	require.EqualValues(t, 7, got.Count)
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"TEXT":"matched","count":0,"enabled":false}`), &got, jsonv2.MatchCaseInsensitiveNames(true)))
	require.Equal(t, "matched", got.Text)
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"text":null,"text":"last","count":0,"enabled":false}`), &got, jsontext.AllowDuplicateNames(true)))
	require.Equal(t, "last", got.Text)
	require.NoError(t, json.Unmarshal([]byte(`{"TEXT":"legacy","count":0,"enabled":false}`), &got))
	require.Equal(t, "legacy", got.Text)
	require.Error(t, json.Unmarshal([]byte(`{}`), &got))
	require.Error(t, jsonv2.Unmarshal([]byte(`{"text":"","count":0,"enabled":false,"extra":1}`), &got, jsonv2.RejectUnknownMembers(true)))

	for _, raw := range []string{
		`{}`, `null`, `[]`, `{"text":null,"count":1,"enabled":true}`,
		`{"TEXT":"x","count":1,"enabled":true}`, `{"text":"x","count":9223372036854775808,"enabled":true}`,
		`{"text":"x","text":"y","count":1,"enabled":true}`,
	} {
		t.Run(raw, func(t *testing.T) {
			got := want
			require.Error(t, jsonv2.Unmarshal([]byte(raw), &got))
			require.Equal(t, want, got)
		})
	}
}

type echoFunc func(context.Context, *api.Message) (*api.Message, error)

func (f echoFunc) Echo(ctx context.Context, msg *api.Message) (*api.Message, error) {
	return f(ctx, msg)
}

type doFunc func(*http.Request) (*http.Response, error)

func (f doFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

type closeCount struct {
	io.Reader
	calls int
}

func (c *closeCount) Close() error { c.calls++; return nil }

func TestGeneratedClientAndServer(t *testing.T) {
	server, err := api.NewServer(echoFunc(func(_ context.Context, m *api.Message) (*api.Message, error) {
		m.Text += "!"
		return m, nil
	}), api.WithMiddleware(func(req middleware.Request, next middleware.Next) (middleware.Response, error) {
		raw, err := io.ReadAll(req.Raw.Body)
		require.NoError(t, err)
		require.Equal(t, string(req.RawBody), string(raw))
		require.JSONEq(t, valid, string(raw))
		return next(req)
	}))
	require.NoError(t, err)
	calls := 0
	client, err := api.NewClient("http://example.org", api.WithClient(doFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "POST", r.Method)
		require.Equal(t, "/echo", r.URL.Path)
		body := &closeCount{Reader: r.Body}
		r.Body = body
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, r)
		require.Equal(t, 1, body.calls)
		require.Equal(t, 200, rec.Code)
		return rec.Result(), nil
	})))
	require.NoError(t, err)
	want := api.Message{Text: "hello", Count: 9007199254740993}
	got, err := client.Echo(t.Context(), &want)
	require.NoError(t, err)
	want.Text += "!"
	require.Equal(t, &want, got)
	_, err = client.Echo(t.Context(), nil)
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestDecodeBodyErrors(t *testing.T) {
	raw := valid + " {}"
	var reported error
	server, err := api.NewServer(echoFunc(func(context.Context, *api.Message) (*api.Message, error) {
		t.Fatal("invalid body reached handler")
		return nil, nil
	}), api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
		reported = err
		w.WriteHeader(ogenerrors.ErrorCode(err))
	}))
	require.NoError(t, err)
	req := httptest.NewRequest("POST", "/echo", strings.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	require.Equal(t, 400, rec.Code)
	var decErr *ogenerrors.DecodeBodyError
	require.ErrorAs(t, reported, &decErr)
	require.Equal(t, raw, string(decErr.Body))

	body := &closeCount{Reader: strings.NewReader(raw)}
	client, err := api.NewClient("http://example.org", api.WithClient(doFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: body}, nil
	})))
	require.NoError(t, err)
	_, err = client.Echo(t.Context(), &api.Message{})
	require.ErrorAs(t, err, &decErr)
	require.Equal(t, "application/json", decErr.ContentType)
	require.Equal(t, raw, string(decErr.Body))
	require.Equal(t, 1, body.calls)
}

type failingWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (w *failingWriter) Write([]byte) (int, error) { w.writes++; return 0, io.ErrClosedPipe }

func TestResponseCommit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response *api.Message
		code     int
	}{
		{"nil", nil, 500}, {"invalid UTF-8", &api.Message{Text: string([]byte{0xff})}, 500}, {"write fails", &api.Message{}, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			s, err := api.NewServer(echoFunc(func(context.Context, *api.Message) (*api.Message, error) { return tc.response, nil }), api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
				calls++
				require.Empty(t, w.Header().Get("Content-Type"))
				w.WriteHeader(500)
			}))
			require.NoError(t, err)
			w := &failingWriter{ResponseRecorder: httptest.NewRecorder()}
			r := httptest.NewRequest("POST", "/echo", strings.NewReader(valid))
			r.Header.Set("Content-Type", "application/json")
			s.ServeHTTP(w, r)
			require.Equal(t, tc.code, w.Code)
			if tc.code == 200 {
				require.Zero(t, calls)
				require.Equal(t, 1, w.writes)
			} else {
				require.Equal(t, 1, calls)
				require.Zero(t, w.writes)
			}
		})
	}
}

func TestScope(t *testing.T) {
	data, err := os.ReadFile("../../../_testdata/json-v2-replacement/openapi.yml")
	require.NoError(t, err)
	for _, tc := range []struct{ old, new, want string }{
		{"[text, count, enabled]", "[text, count]", "ordinary required scalar"},
		{"{type: string}", "{type: string, nullable: true}", "ordinary required scalar"},
		{"operationId: echo", "operationId: echo\n      parameters: [{in: query, name: q, schema: {type: string}}]", "without parameters"},
		{"'200':", "'204':", "buffered 200"},
		{"text", "unmarshalJSONFrom", "conflicts with"},
		{"text", "marshalJSONTo", "conflicts with"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			spec, err := ogen.Parse([]byte(strings.ReplaceAll(string(data), tc.old, tc.new)))
			require.NoError(t, err)
			_, err = gen.NewGenerator(spec, gen.Options{Generator: gen.GenerateOptions{GoVersion: "1.27", Features: &gen.FeatureOptions{Enable: gen.FeatureSet{"experimental/json_v2_replacement": {}}}}})
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func BenchmarkMessage(b *testing.B) {
	data := []byte(valid)
	msg := api.Message{Text: "hello", Count: 9007199254740993}
	b.Run("marshal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := jsonv2.Marshal(&msg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("unmarshal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var dst api.Message
			if err := jsonv2.Unmarshal(data, &dst); err != nil {
				b.Fatal(err)
			}
		}
	})
}
