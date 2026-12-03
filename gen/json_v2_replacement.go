package gen

import (
	"go/version"
	"regexp"
	"strings"

	"github.com/go-faster/errors"

	"github.com/ogen-go/ogen/gen/ir"
)

// Field names in this prototype must be representable by the ordinary struct
// tags ogen already generates. In particular, "-" and "," are special in v2.
var plainJSONName = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)

func (g *Generator) checkJSONV2Replacement() error {
	if version.Compare("go"+strings.TrimPrefix(g.opt.GoVersion, "go"), "go1.27") < 0 {
		return errors.New("requires target Go 1.27 or newer with JSON v2 enabled")
	}
	if len(g.operations) != 1 || len(g.webhooks) != 0 || g.errType != nil || g.features.Has(DebugExampleTests) {
		return errors.New("requires one operation without webhooks, a default error response or generated example tests")
	}
	op := g.operations[0]
	if !strings.EqualFold(op.Spec.HTTPMethod, "POST") || len(op.Params) != 0 || len(op.Security.Securities) != 0 {
		return errors.New("requires a POST without parameters or security")
	}
	if op.Request == nil || !op.Request.Spec.Required || len(op.Request.Contents) != 1 {
		return errors.New("requires exactly one required request body")
	}
	body := op.Request.Contents["application/json"]
	if body.Type == nil || body.Encoding != ir.EncodingJSON || body.JSONStreaming || body.Type != op.Request.Type {
		return errors.New("requires a buffered application/json request")
	}
	out := op.ListResponseTypes(false)
	if len(out) != 1 || out[0].Type != body.Type || out[0].Encoding != ir.EncodingJSON ||
		out[0].ContentType != "application/json" || out[0].StatusCode != 200 ||
		out[0].RawResponse || out[0].JSONStreaming || out[0].WithStatusCode || out[0].WithHeaders {
		return errors.New("requires one buffered 200 application/json response using the request model")
	}
	t := body.Type
	if !t.IsStruct() || t.Tuple || len(t.Fields) == 0 || t.Schema == nil || t.Schema.Nullable ||
		t.Validators.Object.Set() || len(t.AllowedProps) != 0 {
		return errors.New("requires one non-empty, flat object without extra models or validation constraints")
	}
	for _, f := range t.Fields {
		if f.Name == "UnmarshalJSONFrom" || f.Name == "MarshalJSONTo" {
			return errors.Errorf("%s.%s conflicts with a v2 JSON method", t.Name, f.Name)
		}
		if f.Inline != ir.InlineNone || f.Spec == nil || !f.Spec.Required || !f.Type.IsPrimitive() ||
			!plainJSONName.MatchString(f.Tag.JSON) || len(f.Tag.ExtraTags) != 0 || f.Const().Set || f.Default().Set {
			return errors.Errorf("%s.%s: requires an ordinary required scalar field", t.Name, f.Name)
		}
		switch f.Type.Primitive {
		case ir.Bool, ir.Int, ir.Int32, ir.Int64, ir.String:
		default:
			return errors.Errorf("%s.%s: unsupported scalar %s", t.Name, f.Name, f.Type.Primitive)
		}
		s := f.Spec.Schema
		if s == nil || s.Nullable {
			return errors.Errorf("%s.%s: requires a non-nullable scalar", t.Name, f.Name)
		}
		if s.Format != "" && !(s.Format == "int32" && f.Type.Primitive == ir.Int32) &&
			!(s.Format == "int64" && f.Type.Primitive == ir.Int64) {
			return errors.Errorf("%s.%s: unsupported formatted scalar", t.Name, f.Name)
		}
	}
	if t.NeedValidation() || len(g.tstorage.types) != 1 {
		return errors.New("unsupported additional types or validation constraints")
	}
	return nil
}
