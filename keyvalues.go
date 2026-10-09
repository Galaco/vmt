package vmt

import (
	"reflect"
	"strconv"
	"strings"

	keyvalues "github.com/galaco/KeyValues"
)

// FromKeyValues builds a material from keyvalue definitions.
// Please note that `include` keys cannot be automatically resolved
// using this method of parsing.
func FromKeyValues(kvs *keyvalues.KeyValue, definition Material) (Material, error) {
	return unmarshalKeyvalues(kvs, definition)
}

func unmarshalKeyvalues(kvs *keyvalues.KeyValue, definition Material) (mat Material, err error) {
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

	root := *kvs

	fastMap, err := createKeyvalueFastMap(&root)
	if err != nil {
		return nil, err
	}
	// Properties are looked up by their lower case tag
	fastMap[strings.ToLower("__SHADER_NAME__")] = keyvalues.NewKeyValuePair("__SHADER_NAME__", root.Key(), keyvalues.ValueString)

	for i := 0; i < valueType.NumField(); i++ {
		tag, ok := defType.Field(i).Tag.Lookup("vmt")
		if !ok {
			continue
		}
		if kv, ok := fastMap[strings.ToLower(tag)]; ok {
			switch kv.Type() {
			case keyvalues.ValueInt, keyvalues.ValueFloat:
				// A number may be written with or without a decimal point, whatever type the property is.
				// Read it as the type it was written as, then store it as the property's type.
				number, text := 0.0, ""
				if kv.Type() == keyvalues.ValueInt {
					val, _ := kv.AsInt()
					number, text = float64(val), strconv.Itoa(int(val))
				} else {
					val, _ := kv.AsFloat()
					number, text = float64(val), strconv.FormatFloat(float64(val), 'f', -1, 32)
				}
				switch valueType.Field(i).Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					valueType.Field(i).SetInt(int64(number))
				case reflect.Float32, reflect.Float64:
					valueType.Field(i).SetFloat(number)
				case reflect.String:
					valueType.Field(i).SetString(text)
				}
			case keyvalues.ValueString:
				val, _ := kv.AsString()
				valueType.Field(i).SetString(val)
			default:
			}
		}
	}

	return definition, nil
}

func createKeyvalueFastMap(kvs *keyvalues.KeyValue) (map[string]*keyvalues.KeyValue, error) {
	if !kvs.HasChildren() {
		return nil, ErrorMaterialKeyValuesEmpty
	}

	children, err := kvs.Children()
	if err != nil {
		return nil, err
	}

	fastmap := make(map[string]*keyvalues.KeyValue)

	for _, c := range children {
		fastmap[strings.ToLower(c.Key())] = c
	}

	return fastmap, nil
}
