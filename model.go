package isaacus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
)

// BaseModel is embedded in every response type. It records which fields the API
// sent, so that a null field can be told apart from a missing one, and keeps the
// fields this version of the package does not know.
type BaseModel struct{ state *modelState }

type modelState struct {
	set   map[string]struct{}
	extra map[string]json.RawMessage
}

// FieldsSet returns the JSON names of the fields the API sent, sorted.
func (m BaseModel) FieldsSet() []string {
	if m.state == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(m.state.set))
}

// HasField reports whether the API sent the field with the given JSON name, even
// if its value was null.
func (m BaseModel) HasField(name string) bool {
	if m.state == nil {
		return false
	}
	_, ok := m.state.set[name]
	return ok
}

// Extra returns the fields the API sent that the type does not declare.
func (m BaseModel) Extra() map[string]json.RawMessage {
	if m.state == nil {
		return nil
	}
	return maps.Clone(m.state.extra)
}

var baseModelType = reflect.TypeFor[BaseModel]()

type modelField struct {
	index    int
	name     string
	optional bool
}

type modelInfo struct {
	fields []modelField
	// complete is shared by every value that has all fields and no others, so that
	// a large document does not hold a set of field names for each span.
	complete *modelState
}

var modelInfos sync.Map // reflect.Type -> *modelInfo

// modelInfoOf returns nil if t is not a struct that embeds BaseModel.
func modelInfoOf(t reflect.Type) *modelInfo {
	if t.Kind() != reflect.Struct {
		return nil
	}
	if info, ok := modelInfos.Load(t); ok {
		return info.(*modelInfo)
	}
	var info *modelInfo
	if f, ok := t.FieldByName("BaseModel"); ok && f.Anonymous && f.Type == baseModelType {
		info = &modelInfo{complete: &modelState{set: map[string]struct{}{}}}
		for i := range t.NumField() {
			name, opts, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
			if name == "" {
				continue
			}
			info.fields = append(info.fields, modelField{i, name, opts == "omitempty"})
			info.complete.set[name] = struct{}{}
		}
	}
	stored, _ := modelInfos.LoadOrStore(t, info)
	return stored.(*modelInfo)
}

func unmarshalModel[T any](data []byte, dst *T, base *BaseModel) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil { // null
		return nil
	}
	v := reflect.ValueOf(dst).Elem()
	info := modelInfoOf(v.Type())
	found := 0
	for _, f := range info.fields {
		value, ok := raw[f.name]
		if !ok {
			continue
		}
		found++
		if err := json.Unmarshal(value, v.Field(f.index).Addr().Interface()); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
	}
	if found == len(info.fields) && len(raw) == found {
		base.state = info.complete
		return nil
	}
	state := &modelState{set: make(map[string]struct{}, len(raw))}
	for name := range raw {
		state.set[name] = struct{}{}
	}
	for _, f := range info.fields {
		delete(raw, f.name)
	}
	state.extra = raw
	base.state = state
	return nil
}

// marshalModel writes the declared fields in order, leaving out an optional field
// that is empty and that the API did not send, then the undeclared ones.
func marshalModel(m any, base BaseModel) ([]byte, error) {
	v := reflect.ValueOf(m)
	var buf bytes.Buffer
	buf.WriteByte('{')
	write := func(name string, value any) error {
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		key, err := encodeJSON(name)
		if err != nil {
			return err
		}
		encoded, err := encodeJSON(value)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(encoded)
		return nil
	}
	for _, f := range modelInfoOf(v.Type()).fields {
		field := v.Field(f.index)
		if f.optional && field.IsZero() && !base.HasField(f.name) {
			continue
		}
		if !f.optional && field.Kind() == reflect.Slice && field.IsNil() {
			field = reflect.MakeSlice(field.Type(), 0, 0)
		}
		if err := write(f.name, field.Interface()); err != nil {
			return nil, err
		}
	}
	if base.state != nil {
		for _, name := range slices.Sorted(maps.Keys(base.state.extra)) {
			if err := write(name, base.state.extra[name]); err != nil {
				return nil, err
			}
		}
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// ToJSON returns a response as indented JSON, as the Python package's
// `model.to_json()` does. Use [encoding/json.Marshal] for compact JSON.
func ToJSON(model any) (string, error) {
	compact, err := encodeJSON(model)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, compact, "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ToMap returns a response as a map, as the Python package's `model.to_dict()` does.
func ToMap(model any) (map[string]any, error) {
	data, err := encodeJSON(model)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	return out, json.Unmarshal(data, &out)
}

// validateModel checks decoded JSON against a response type: every required field
// is there and not null, and every constant is one the package knows. The JSON
// types were checked when the value was decoded.
func validateModel(data any, t reflect.Type, path string) error {
	switch t.Kind() {
	case reflect.Pointer:
		if data == nil {
			return nil
		}
		return validateModel(data, t.Elem(), path)
	case reflect.Slice:
		items, _ := data.([]any)
		for i, item := range items {
			if item == nil && t.Elem().Kind() != reflect.Pointer {
				return fmt.Errorf("%s[%d]: must not be null", path, i)
			}
			if err := validateModel(item, t.Elem(), fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	case reflect.String:
		v := reflect.New(t).Elem()
		if known, ok := v.Interface().(interface{ IsKnown() bool }); ok {
			s, _ := data.(string)
			v.SetString(s)
			known = v.Interface().(interface{ IsKnown() bool })
			if !known.IsKnown() {
				return fmt.Errorf("%s: unknown value %q", path, s)
			}
		}
	case reflect.Struct:
		info := modelInfoOf(t)
		if info == nil {
			return nil
		}
		object, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: expected an object", path)
		}
		for _, f := range info.fields {
			at := path + "." + f.name
			value, ok := object[f.name]
			switch {
			case value == nil && f.optional:
				continue
			case !ok:
				return fmt.Errorf("%s: field required", at)
			case value == nil:
				return fmt.Errorf("%s: must not be null", at)
			}
			if err := validateModel(value, t.Field(f.index).Type, at); err != nil {
				return err
			}
		}
	}
	return nil
}
