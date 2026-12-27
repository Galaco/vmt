[![Go Reference](https://pkg.go.dev/badge/github.com/galaco/vmt.svg)](https://pkg.go.dev/github.com/galaco/vmt)
[![Go report card](https://goreportcard.com/badge/github.com/galaco/vmt)](https://goreportcard.com/report/github.com/galaco/vmt)
[![CI](https://github.com/galaco/vmt/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/galaco/vmt/actions/workflows/ci.yml)

# vmt

> Vmt is a parser for Valve Material Format (`.vmt`) files.

Vmt's in Source can be a little painful; large number of possible parameters, many being
specific to a particular shader. This package exists to reduce the pain of parsing materials.

You can use either the `Properties` struct provided, or a custom definition to only get the properties desired. Properties must
be correctly typed in whatever definition is used. 

If there are parameters missing from the standard `Properties` definition, please submit a PR to add them.


**For now, nested properties are unsupported (e.g. `Proxies`).**

### Usage:
There are 3 ways to read material definitions using this package:

##### From a github.com/galaco/filesystem
This is the recommended solution, as it is the only method of resolving a patch material
(one whose shader is `patch`), which names the material it is based on with its `include` key.
As in the engine, keys in the patch's `insert` block are set on the included material, keys in
its `replace` block overwrite only keys the included material already has, and patches may be
chained up to 10 deep.
```go
var fs *filesystem.Filesystem // create this elsewhere
result := vmt.NewProperties()
mat,err := vmt.FromFilesystem("metal/metal_01.vmt", fs, result)
```

##### From a stream
```go
stream,_ := os.Open("metal/metal_01.vmt")
result := vmt.NewProperties()
mat,err := vmt.FromStream(stream, result)
```

##### From existing github.com/galaco/KeyValues/v2
`kv` may be the document returned by `keyvalues.Reader.Read`, or the material's root block.
```go
var kv *keyvalues.KeyValue // create this elsewhere
result := vmt.NewProperties()
mat,err := vmt.FromKeyValues(kv, result)
```


##### Material Definitions
If you've ever used the build-in json package, this should be familiar. See the `Properties` struct in this package for the default material. However, you can define your own definition below:
```go
package foo

type CustomShader struct {
    MyProperty string `vmt:"$myproperty"`
}
```