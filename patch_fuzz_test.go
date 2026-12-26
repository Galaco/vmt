package vmt

import "testing"

// FuzzFromFilesystemPatch resolves arbitrary patch materials against arbitrary included materials.
func FuzzFromFilesystemPatch(f *testing.F) {
	f.Add(`"patch" { "include" "materials/b.vmt" "insert" { "$envmap" "env" "Proxies" { "Sine" {} } } "replace" { "$alpha" ".5" "$basetexture" { "x" "y" } } }`,
		`"LightmappedGeneric" { "$basetexture" "b" "$alpha" 1 "Proxies" "leaf" }`)
	f.Add(`"patch" { "include" "materials/b.vmt" }`, `"patch" { "include" "materials/a.vmt" }`)
	f.Fuzz(func(t *testing.T, a, b string) {
		fs := mapFilesystem{"materials/a.vmt": a, "materials/b.vmt": b}
		_, _ = FromFilesystem("a", fs, NewProperties())
	})
}
