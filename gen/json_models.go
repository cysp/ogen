package gen

import "github.com/ogen-go/ogen/gen/ir"

// jsonModel identifies object views whose properties are decoded from the same
// JSON object. Ordinary structs can reject unknown names immediately.
type jsonModel struct {
	*ir.Type
	Projects bool
}

func jsonModels(types map[string]*ir.Type) map[string]jsonModel {
	projected := map[*ir.Type]bool{}
	var mark func(*ir.Type)
	mark = func(t *ir.Type) {
		if projected[t] {
			return
		}
		switch {
		case t.IsStruct() && !t.Tuple, t.IsMap():
			projected[t] = true
		case t.IsSum() && (t.JSON().Sum().Fields() || t.JSON().Sum().Discriminator()):
			projected[t] = true
			for _, v := range t.SumOf {
				mark(v)
			}
		}
	}
	for _, t := range types {
		for _, f := range t.JSON().SumProps() {
			mark(t)
			mark(f.Type)
		}
		if t.IsSum() && t.JSON().Sum().Discriminator() {
			mark(t)
		}
	}
	result := make(map[string]jsonModel, len(types))
	for name, t := range types {
		result[name] = jsonModel{Type: t, Projects: projected[t]}
	}
	return result
}
