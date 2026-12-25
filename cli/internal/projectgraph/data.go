package projectgraph

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
)

var (
	propertyRefType = reflect.TypeFor[resources.PropertyRef]()
	wordBoundary    = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// impliedFields names the field behind a dependency that a provider computes
// from a value instead of from a reference. A transformation depends on the
// libraries its code imports.
var impliedFields = map[string]string{
	"transformation": "code",
}

// dataWalker turns a resource's in-memory form into plain JSON values and
// records the field path of every reference it passes.
type dataWalker struct {
	relative func(string) string
	// fields maps a referenced URN to the set of paths that reference it.
	fields map[string]map[string]struct{}
}

// resourceData returns a resource's data as a JSON object, with each reference
// replaced by the URN it points at, and the fields that hold those references.
//
// Newer providers keep a typed struct in RawData and leave Data empty; the
// others fill Data only.
func resourceData(r *resources.Resource, relative func(string) string) (map[string]any, map[string]map[string]struct{}, error) {
	w := &dataWalker{relative: relative, fields: make(map[string]map[string]struct{})}

	var source any = r.Data()
	if r.RawData() != nil {
		source = r.RawData()
	}

	value, err := w.walk(reflect.ValueOf(source), "")
	if err != nil {
		return nil, nil, fmt.Errorf("reading data of %s: %w", r.URN(), err)
	}

	data, ok := value.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("reading data of %s: expected an object, got %T", r.URN(), value)
	}
	return data, w.fields, nil
}

func (w *dataWalker) walk(v reflect.Value, path string) (any, error) {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}
	if !v.IsValid() {
		return nil, nil
	}

	if v.Type() == propertyRefType {
		urn := v.Interface().(resources.PropertyRef).URN
		if w.fields[urn] == nil {
			w.fields[urn] = make(map[string]struct{})
		}
		w.fields[urn][path] = struct{}{}
		return urn, nil
	}

	// secret.String masks itself when marshalled and hides its state in
	// unexported fields, so a type's own JSON form always wins over reflection.
	if marshaler, ok := v.Interface().(json.Marshaler); ok {
		raw, err := marshaler.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", path, err)
		}
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("field %s: %w", path, err)
		}
		return out, nil
	}

	switch v.Kind() {
	case reflect.Struct:
		return w.walkStruct(v, path)
	case reflect.Map:
		out := make(map[string]any, v.Len())
		for _, key := range v.MapKeys() {
			name := fmt.Sprint(key.Interface())
			value, err := w.walk(v.MapIndex(key), join(path, name))
			if err != nil {
				return nil, err
			}
			out[name] = value
		}
		return out, nil
	case reflect.Slice, reflect.Array:
		// Elements share the path of their list, so an edge is labelled
		// "events.properties.id" whichever event the property sits on.
		out := make([]any, 0, v.Len())
		for i := range v.Len() {
			value, err := w.walk(v.Index(i), path)
			if err != nil {
				return nil, err
			}
			out = append(out, value)
		}
		return out, nil
	default:
		return v.Interface(), nil
	}
}

func (w *dataWalker) walkStruct(v reflect.Value, path string) (any, error) {
	out := make(map[string]any, v.NumField())
	for i := range v.NumField() {
		field := v.Type().Field(i)
		if !field.IsExported() {
			continue
		}

		// A path field stays out of the apply diff through its "-" tags, but
		// belongs here, relative to the project so machines agree on it.
		if name := field.Tag.Get("projectpath"); name != "" {
			if file := v.Field(i).String(); file != "" {
				out[name] = w.relative(file)
			}
			continue
		}

		name, options := fieldName(field)
		if name == "-" || (strings.Contains(options, "omitempty") && v.Field(i).IsZero()) {
			continue
		}

		value, err := w.walk(v.Field(i), join(path, name))
		if err != nil {
			return nil, err
		}
		out[name] = value
	}
	return out, nil
}

// fieldName picks the name users write in YAML. Resource structs without tags
// get the snake_case form, which is the convention for spec keys.
//
// It applies to struct fields only. Resources that fill Data instead keep the
// keys of that map, which can be internal state names: see Node.Data.
func fieldName(field reflect.StructField) (name, options string) {
	for _, tag := range []string{"mapstructure", "json"} {
		name, options, _ = strings.Cut(field.Tag.Get(tag), ",")
		if name != "" {
			return name, options
		}
	}
	return strings.ToLower(wordBoundary.ReplaceAllString(field.Name, "${1}_${2}")), ""
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
