package vmt

import "errors"

var (
	ErrorMaterialKeyValuesEmpty = errors.New("material contains empty key value(s)")
	// ErrorPatchMissingInclude is returned for a patch material without an "include" key naming its base material.
	ErrorPatchMissingInclude = errors.New("patch material has no include")
	// ErrorPatchTooDeep is returned when patch materials include one another too deeply, or in a cycle.
	ErrorPatchTooDeep = errors.New("patch materials are nested too deeply")
)
