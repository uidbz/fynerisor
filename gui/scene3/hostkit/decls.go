package hostkit

import (
	"encoding/json"
	"errors"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/gui/scene3"
	"github.com/uidbz/fynerisor/scene"
)

// DocDecls returns the standard data-only document helpers a page may use:
//
//	scene.parse(json) -> Doc
//	scene.encode(doc) -> string
//	scene.new()       -> Doc
//
// They operate on the v3 Doc record, never on live widgets. Event wiring ("on")
// and editor-only fields are host state, so encoding a Doc does not serialise
// them. Hosts that use a different namespace can omit this helper and declare
// their own functions.
func DocDecls() []risor3.Decl {
	return []risor3.Decl{
		risor3.Function{
			Name: "scene.parse",
			Type: "(json: string) => Doc !",
			Impl: func(_ *risor3.Call, args []any) (any, error) {
				text, _ := args[0].(string)
				doc, err := scene.Decode([]byte(text))
				if err != nil {
					return nil, err
				}
				return scene3.DocData(doc), nil
			},
		},
		risor3.Function{
			Name: "scene.encode",
			// The parameter is `any` rather than Doc: the risor go/v3 checker
			// recurses forever on the recursive Doc type when it is passed as
			// a host-function argument. The implementation still requires a
			// Doc record.
			Type: "(doc: any) => string !",
			Impl: func(_ *risor3.Call, args []any) (any, error) {
				value, ok := args[0].(map[string]any)
				if !ok {
					return nil, errors.New("scene.encode: expected a Doc record")
				}
				data, err := json.Marshal(value)
				if err != nil {
					return nil, err
				}
				doc, err := scene.Decode(data)
				if err != nil {
					return nil, err
				}
				out, err := scene.Encode(doc)
				if err != nil {
					return nil, err
				}
				return string(out), nil
			},
		},
		risor3.Function{
			Name: "scene.new",
			Type: "() => Doc",
			Impl: func(_ *risor3.Call, _ []any) (any, error) {
				doc := &scene.Document{
					Format: scene.Format,
					Title:  "Untitled scene",
					Root: &scene.Node{
						ID: "root", Type: "free",
						Props: map[string]any{
							"designW": 1600.0, "designH": 900.0, "scale": "fit",
						},
					},
				}
				return scene3.DocData(doc), nil
			},
		},
	}
}
