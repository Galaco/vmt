package vmt

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	keyvalues "github.com/galaco/KeyValues/v2"
)

func TestFromStream_NumbersMatchPropertyTypes(t *testing.T) {
	material := `"VertexLitGeneric"
{
	"$basetexture" "models/foo"
	"$translucent" 1
	"$alpha" "1"
	"$nocull" 1
	"$alphatest" "1"
	"$alphatestreference" ".3"
}`
	mat, err := FromStream(strings.NewReader(material), NewProperties())
	if err != nil {
		t.Fatal(err)
	}
	props := mat.(*Properties)

	if props.Translucent != 1 {
		t.Errorf("expected $translucent 1, got %d", props.Translucent)
	}
	// An int written for a float property
	if props.Alpha != 1 {
		t.Errorf("expected $alpha 1, got %v", props.Alpha)
	}
	// Numbers written for string properties
	if props.NoCull != "1" {
		t.Errorf("expected $nocull %q, got %q", "1", props.NoCull)
	}
	if props.AlphaTest != "1" {
		t.Errorf("expected $alphatest %q, got %q", "1", props.AlphaTest)
	}
	if props.AlphaTestReference != 0.3 {
		t.Errorf("expected $alphatestreference 0.3, got %v", props.AlphaTestReference)
	}
	if props.BaseTexture != "models/foo" {
		t.Errorf("expected $basetexture models/foo, got %q", props.BaseTexture)
	}
}

func TestFromStream_BlendedBumpmaps(t *testing.T) {
	material := `"WorldVertexTransition"
{
	"$basetexture" "de_dust/groundsand03"
	"$bumpmap" "de_dust/groundsand03_normal"
	"$basetexture2" "de_dust/groundsand_path"
	"$bumpmap2" "de_dust/groundsand_path_normal"
	"$ssbump" 1
}`
	mat, err := FromStream(strings.NewReader(material), NewProperties())
	if err != nil {
		t.Fatal(err)
	}
	props := mat.(*Properties)

	if props.ShaderName != "WorldVertexTransition" {
		t.Errorf("expected shader WorldVertexTransition, got %q", props.ShaderName)
	}
	if props.Bumpmap != "de_dust/groundsand03_normal" {
		t.Errorf("expected $bumpmap de_dust/groundsand03_normal, got %q", props.Bumpmap)
	}
	if props.Bumpmap2 != "de_dust/groundsand_path_normal" {
		t.Errorf("expected $bumpmap2 de_dust/groundsand_path_normal, got %q", props.Bumpmap2)
	}
	if props.SSBump != "1" {
		t.Errorf("expected $ssbump %q, got %q", "1", props.SSBump)
	}
}

func TestFromStream_DecimalWrittenForStringProperty(t *testing.T) {
	material := `"LightmappedGeneric"
{
	"$nocull" "1.0"
	"$selfillum" "1.0"
	"$alphatestreference" "1"
	"Proxies"
	{
		"AnimatedTexture" { "animatedtextureframenumvar" "$frame" }
	}
}`
	mat, err := FromStream(strings.NewReader(material), NewProperties())
	if err != nil {
		t.Fatal(err)
	}
	props := mat.(*Properties)
	// Numbers are normalised, so "1.0" reads the same as "1" for flag properties.
	if props.NoCull != "1" {
		t.Errorf("expected $nocull %q, got %q", "1", props.NoCull)
	}
	if props.Selfillum != 1 {
		t.Errorf("expected $selfillum 1, got %d", props.Selfillum)
	}
	if props.AlphaTestReference != 1 {
		t.Errorf("expected $alphatestreference 1, got %v", props.AlphaTestReference)
	}
}

func TestFromKeyValues_AcceptsDocumentOrMaterialRoot(t *testing.T) {
	doc, err := keyvalues.NewReader(strings.NewReader(`"UnlitGeneric" { "$basetexture" "dev/dev_01" }`)).Read()
	if err != nil {
		t.Fatal(err)
	}
	material, err := doc.Find("UnlitGeneric")
	if err != nil {
		t.Fatal(err)
	}
	for name, kv := range map[string]*keyvalues.KeyValue{"document": doc, "material": material} {
		t.Run(name, func(t *testing.T) {
			mat, err := FromKeyValues(kv, NewProperties())
			if err != nil {
				t.Fatal(err)
			}
			props := mat.(*Properties)
			if props.ShaderName != "UnlitGeneric" || props.BaseTexture != "dev/dev_01" {
				t.Errorf("got shader %q, $basetexture %q", props.ShaderName, props.BaseTexture)
			}
		})
	}
}

func TestFromStream_Empty(t *testing.T) {
	for name, material := range map[string]string{
		"no material":    ``,
		"empty material": `"LightmappedGeneric" {}`,
		"leaf":           `"LightmappedGeneric" "foo"`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := FromStream(strings.NewReader(material), NewProperties()); !errors.Is(err, ErrorMaterialKeyValuesEmpty) {
				t.Errorf("expected ErrorMaterialKeyValuesEmpty, got %v", err)
			}
		})
	}
}

type mapFilesystem map[string]string

func (fs mapFilesystem) GetFile(path string) (io.Reader, error) {
	if data, ok := fs[path]; ok {
		return strings.NewReader(data), nil
	}
	return nil, fmt.Errorf("%s: not found", path)
}

func TestFromFilesystem_ResolvesInclude(t *testing.T) {
	fs := mapFilesystem{
		"materials/maps/de_test/glass.vmt": `"patch"
{
	"include" "materials/glass/base.vmt"
	"$alpha" "0.5"
}`,
		"materials/glass/base.vmt": `"LightmappedGeneric"
{
	"$basetexture" "glass/window"
	"$alpha" "1"
	"$translucent" 1
}`,
	}
	mat, err := FromFilesystem("maps/de_test/glass", fs, NewProperties())
	if err != nil {
		t.Fatal(err)
	}
	props := mat.(*Properties)
	if props.ShaderName != "LightmappedGeneric" {
		t.Errorf("expected shader LightmappedGeneric, got %q", props.ShaderName)
	}
	if props.BaseTexture != "glass/window" || props.Translucent != 1 {
		t.Errorf("included values missing: $basetexture %q, $translucent %d", props.BaseTexture, props.Translucent)
	}
	// Patch only adds keys the included material lacks.
	if props.Alpha != 1 {
		t.Errorf("expected $alpha 1 from the included material, got %v", props.Alpha)
	}
}
