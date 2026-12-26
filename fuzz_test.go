package vmt

import (
	"strings"
	"testing"
)

func TestFromStream_NonNumericValueForNumberProperty(t *testing.T) {
	material := `"VertexLitGeneric"
{
	"$basetexture" "models/foo"
	"$translucent" "true"
	"$alpha" "half"
	"$model" "99999999999999999999"
	"$surfaceprop" "metal"
}`
	mat, err := FromStream(strings.NewReader(material), NewProperties())
	if err != nil {
		t.Fatal(err)
	}
	props := mat.(*Properties)
	if props.Translucent != 0 || props.Alpha != 0 || props.Model != 0 {
		t.Errorf("expected non-numeric values to leave number properties unset, got $translucent %d, $alpha %v, $model %d",
			props.Translucent, props.Alpha, props.Model)
	}
	// Properties after the bad values are still read
	if props.BaseTexture != "models/foo" || props.SurfaceProp != "metal" {
		t.Errorf("got $basetexture %q, $surfaceprop %q", props.BaseTexture, props.SurfaceProp)
	}
}

func FuzzFromStream(f *testing.F) {
	f.Add(`"LightmappedGeneric" { "$basetexture" "a/b" "$translucent" 1 "$alpha" ".5" }`)
	f.Add(`"VertexLitGeneric" { "$model" "x" "$alpha" "1e400" "$selfillum" "1.0" "Proxies" { "Sine" {} } }`)
	f.Add(`"patch" { "include" "materials/a.vmt" "insert" { "$envmap" "env" } }`)
	f.Add(`"UnlitGeneric" "leaf"`)
	f.Fuzz(func(t *testing.T, material string) {
		mat, err := FromStream(strings.NewReader(material), NewProperties())
		if err == nil && mat == nil {
			t.Fatal("no material and no error")
		}
	})
}
