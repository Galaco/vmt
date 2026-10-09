package vmt

import (
	"strings"
	"testing"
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
