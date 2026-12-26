package vmt

import (
	"reflect"
	"strconv"
	"strings"

	keyvalues "github.com/galaco/KeyValues/v2"
)

// shaderNameKey is the custom key that maps a property to the material's
// shader name: the key of its root block.
const shaderNameKey = "__SHADER_NAME__"

// FromKeyValues builds a material from keyvalue definitions.
// kvs may be the material's root block (e.g. "LightmappedGeneric"), or
// a document returned by keyvalues.Reader.Read, in which case its first
// top-level block is used, as the engine does.
// Please note that `include` keys cannot be automatically resolved
// using this method of parsing.
func FromKeyValues(kvs *keyvalues.KeyValue, definition Material) (Material, error) {
	root, err := materialRoot(kvs)
	if err != nil {
		return nil, err
	}
	return unmarshalKeyvalues(root, definition)
}

// materialRoot returns the material's root block. A document root, as
// returned by keyvalues.Reader.Read, has an empty key and holds the
// top-level nodes of the file; the engine only reads the first of them.
func materialRoot(kvs *keyvalues.KeyValue) (*keyvalues.KeyValue, error) {
	if kvs == nil {
		return nil, ErrorMaterialKeyValuesEmpty
	}
	if kvs.Key() == "" && kvs.Parent() == nil && kvs.IsBlock() {
		children := kvs.Children()
		if len(children) == 0 {
			return nil, ErrorMaterialKeyValuesEmpty
		}
		kvs = children[0]
	}
	if !kvs.IsBlock() || len(kvs.Children()) == 0 {
		return nil, ErrorMaterialKeyValuesEmpty
	}
	return kvs, nil
}

func unmarshalKeyvalues(root *keyvalues.KeyValue, definition Material) (mat Material, err error) {
	mat = definition
	defer func() {
		if r := recover(); r != nil {
			if je, ok := r.(error); ok {
				err = je
			} else {
				panic(r)
			}
		}
	}()
	defType := reflect.TypeOf(definition).Elem()
	valueType := reflect.ValueOf(definition).Elem()

	fastMap := createKeyvalueFastMap(root)
	// Properties are looked up by their lower case tag
	fastMap[strings.ToLower(shaderNameKey)] = keyvalues.NewKeyValue(shaderNameKey, root.Key())

	for i := 0; i < valueType.NumField(); i++ {
		tag, ok := defType.Field(i).Tag.Lookup("vmt")
		if !ok {
			continue
		}
		kv, ok := fastMap[strings.ToLower(tag)]
		if !ok {
			continue
		}
		// Blocks, such as Proxies, are not supported.
		text, err := kv.AsString()
		if err != nil {
			continue
		}
		if tag == shaderNameKey {
			valueType.Field(i).SetString(text)
			continue
		}
		// A number may be written with or without a decimal point, whatever type the property is.
		// Read it as the type it was written as, then store it as the property's type.
		number, isNumber := 0.0, true
		switch {
		case isFloat(text):
			val, _ := strconv.ParseFloat(text, 32)
			number, text = val, strconv.FormatFloat(val, 'f', -1, 32)
		case isInt(text):
			val, _ := strconv.Atoi(text)
			number, text = float64(val), strconv.Itoa(val)
		default:
			isNumber = false
		}
		if !isNumber {
			// The engine reads a number property that isn't a number as 0, so leave it unset rather than failing
			// the whole material.
			if valueType.Field(i).Kind() == reflect.String {
				valueType.Field(i).SetString(text)
			}
			continue
		}
		switch valueType.Field(i).Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			valueType.Field(i).SetInt(int64(number))
		case reflect.Float32, reflect.Float64:
			valueType.Field(i).SetFloat(number)
		case reflect.String:
			valueType.Field(i).SetString(text)
		}
	}

	return definition, nil
}

// isFloat reports whether a value is written as a decimal number.
func isFloat(val string) bool {
	_, err := strconv.ParseFloat(val, 32)
	return err == nil && strings.Contains(val, ".")
}

// isInt reports whether a value is written as an integer.
func isInt(val string) bool {
	_, err := strconv.Atoi(val)
	return err == nil
}

func createKeyvalueFastMap(kvs *keyvalues.KeyValue) map[string]*keyvalues.KeyValue {
	fastmap := make(map[string]*keyvalues.KeyValue)
	for _, c := range kvs.Children() {
		fastmap[strings.ToLower(c.Key())] = c
	}
	return fastmap
}
