package dataextractor

import "reflect"

// ExtractFromMap retrieves a value from a map by key.
func ExtractFromMap[T any](data map[string]T, key string, defaultVal T) T {
	if value, exists := data[key]; exists {
		return value
	}
	return defaultVal
}

// ExtractFromSlice retrieves a value from a slice by index.
func ExtractFromSlice[T any](data []T, index int, defaultVal T) T {
	if index >= 0 && index < len(data) {
		return data[index]
	}
	return defaultVal
}

// ExtractFromAny recursively extracts nested values from maps or slices.
func ExtractFromAny[T any](data interface{}, path []interface{}, defaultVal T) T {
	result := recursiveExtract(data, path)
	if res, ok := result.(T); ok {
		return res
	}
	return defaultVal
}

func recursiveExtract(current interface{}, path []interface{}) interface{} {
	if len(path) == 0 {
		return current
	}

	val := reflect.ValueOf(current)
	key := path[0]
	switch val.Kind() {
	case reflect.Map:
		strKey, ok := key.(string)
		if !ok {
			return nil
		}
		mapVal := val.MapIndex(reflect.ValueOf(strKey))
		if !mapVal.IsValid() {
			return nil
		}
		return recursiveExtract(mapVal.Interface(), path[1:])

	case reflect.Slice, reflect.Array:
		index, ok := key.(int)
		if !ok || index < 0 || index >= val.Len() {
			return nil
		}
		return recursiveExtract(val.Index(index).Interface(), path[1:])

	default:
		return nil
	}
}
