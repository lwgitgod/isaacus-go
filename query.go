package isaacus

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

type arrayFormat uint8

const (
	arrayComma    arrayFormat = iota // a=1,2
	arrayBrackets                    // a[]=1&a[]=2
)

type pair struct{ name, value string }

// flattenParams turns nested values into pairs whose names and values are
// percent-encoded. A nested map is written as a[b]=c. Nil values are left out.
// Go maps have no order, so names are sorted to make the result repeatable.
func flattenParams(params map[string]any, format arrayFormat) ([]pair, error) {
	var out []pair
	for _, name := range slices.Sorted(maps.Keys(params)) {
		pairs, err := flattenValue(name, params[name], format)
		if err != nil {
			return nil, err
		}
		out = append(out, pairs...)
	}
	return out, nil
}

func flattenValue(name string, value any, format arrayFormat) ([]pair, error) {
	if value == nil || value == Omit {
		return nil, nil
	}
	if text, ok := scalarText(value); ok {
		return []pair{{url.QueryEscape(name), url.QueryEscape(text)}}, nil
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil, nil
		}
		return flattenValue(name, v.Elem().Interface(), format)

	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return nil, newError("The parameter %s is a map whose keys are not strings.", name)
		}
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		var out []pair
		for _, key := range keys {
			pairs, err := flattenValue(name+"["+key.String()+"]", v.MapIndex(key).Interface(), format)
			if err != nil {
				return nil, err
			}
			out = append(out, pairs...)
		}
		return out, nil

	case reflect.Slice, reflect.Array:
		if format == arrayBrackets {
			var out []pair
			for i := range v.Len() {
				pairs, err := flattenValue(name+"[]", v.Index(i).Interface(), format)
				if err != nil {
					return nil, err
				}
				out = append(out, pairs...)
			}
			return out, nil
		}
		// Each item is encoded before joining, so that a comma inside an item is
		// told apart from the commas between them.
		var items []string
		for i := range v.Len() {
			item := v.Index(i).Interface()
			if item == nil {
				continue
			}
			text, ok := scalarText(item)
			if !ok {
				return nil, newError("The query parameter %s is comma-separated, so it cannot contain a list or a mapping.", name)
			}
			items = append(items, url.QueryEscape(text))
		}
		return []pair{{url.QueryEscape(name), strings.Join(items, ",")}}, nil
	}
	return nil, newError("The parameter %s has the unsupported type %T.", name, value)
}

func scalarText(value any) (string, bool) {
	switch x := value.(type) {
	case time.Time:
		return x.Format(time.RFC3339Nano), true
	case json.Number:
		return x.String(), true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits()), true
	}
	return "", false
}

func joinPairs(pairs []pair) string {
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p.name + "=" + p.value
	}
	return strings.Join(parts, "&")
}

// mergeQuery adds params to a raw query. A parameter already in the query is kept
// unless params sends one of that name.
func mergeQuery(raw string, params map[string]any) (string, error) {
	pairs, err := flattenParams(params, arrayComma)
	if err != nil {
		return "", err
	}
	sent := map[string]bool{}
	for _, p := range pairs {
		sent[p.name] = true
	}
	var parts []string
	for part := range strings.SplitSeq(raw, "&") {
		name, _, _ := strings.Cut(part, "=")
		if decoded, err := url.QueryUnescape(name); err == nil {
			name = url.QueryEscape(decoded)
		}
		if part != "" && !sent[name] {
			parts = append(parts, part)
		}
	}
	if len(pairs) > 0 {
		parts = append(parts, joinPairs(pairs))
	}
	return strings.Join(parts, "&"), nil
}

// formEncode writes a body as application/x-www-form-urlencoded: each item of a
// list as a pair of its own, and an object as JSON.
func formEncode(fields map[string]any) (string, error) {
	var out []pair
	var add func(name string, value any) error
	add = func(name string, value any) error {
		switch x := value.(type) {
		case nil:
			out = append(out, pair{url.QueryEscape(name), ""})
		case []any:
			for _, item := range x {
				if item == nil {
					continue
				}
				if err := add(name, item); err != nil {
					return err
				}
			}
		case map[string]any:
			data, err := encodeJSON(x)
			if err != nil {
				return err
			}
			out = append(out, pair{url.QueryEscape(name), url.QueryEscape(string(data))})
		default:
			text, ok := scalarText(value)
			if !ok {
				return fmt.Errorf("form property %s has the unsupported type %T", name, value)
			}
			out = append(out, pair{url.QueryEscape(name), url.QueryEscape(text)})
		}
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if err := add(name, fields[name]); err != nil {
			return "", err
		}
	}
	return joinPairs(out), nil
}
