package utils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	commontypes "github.com/thetroott/troott-common-go/types"
)

func IsBase64(data string) bool { return GetBase64Mime(data) != "" }

func ToJSON(value any) ([]byte, error) {
	return json.Marshal(value)
}

func FromJSON(data []byte, dest any) error {
	return json.Unmarshal(data, dest)
}

// ToJSONArray marshals a slice to JSON, guaranteeing the result is an array.
// A nil slice encodes as [] instead of null.
func ToJSONArray[T any](value []T) ([]byte, error) {
	if value == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(value)
}

func ValidateBase64(data string) bool { return IsBase64(data) }

func GetBase64Mime(data string) string {
	if !strings.HasPrefix(data, "data:") {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(data, "data:"), ";base64", 2)
	if len(parts) != 2 {
		return ""
	}
	return parts[0]
}

func StringToBase64(data commontypes.StringToBase64DTO) string {
	if data.Type == "buffer" {
		return base64.StdEncoding.EncodeToString([]byte(data.Payload))
	}
	if data.Type == "direct" {
		return data.Payload
	}
	return ""
}

func Base64ToString(data commontypes.Base64ToStringDTO) (string, error) {
	if data.Type == "direct" {
		return data.Payload, nil
	}
	if data.Type != "buffer" {
		return "", nil
	}
	decoded, err := base64.StdEncoding.DecodeString(data.Payload)
	return string(decoded), err
}

func EnumToArray(data map[string]any, conversionType string) []any {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]any, 0, len(keys))
	for _, key := range keys {
		switch conversionType {
		case "all":
			result = append(result, map[string]any{"key": key, "value": data[key]})
		case "values-only":
			result = append(result, data[key])
		case "keys-only":
			result = append(result, key)
		}
	}
	return result
}

func ObjectToArray(data any) ([]commontypes.ObjectEntry, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var mapped map[string]any
	if err := json.Unmarshal(encoded, &mapped); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(mapped))
	for key := range mapped {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]commontypes.ObjectEntry, 0, len(keys))
	for _, key := range keys {
		value := mapped[key]
		typeName := jsType(value)
		if typeName == "object" {
			serialized, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			value = string(serialized)
		}
		result = append(result, commontypes.ObjectEntry{Key: key, Value: value, Type: typeName})
	}
	return result, nil
}

func ArrayToObject(data []commontypes.ArrayToObjectDTO) (map[string]any, error) {
	result := make(map[string]any, len(data))
	for _, item := range data {
		value := item.Value
		if item.Type == "object" {
			if raw, ok := item.Value.(string); ok && IsJSON(raw) {
				if err := json.Unmarshal([]byte(raw), &value); err != nil {
					return nil, err
				}
			}
		}
		result[item.Key] = value
	}
	return result, nil
}

func ArrayToSingleObject(data []any) map[string]any {
	result := make(map[string]any)
	for index, item := range data {
		if mapped, ok := item.(map[string]any); ok {
			for key, value := range mapped {
				result[key] = value
			}
			continue
		}
		result[fmt.Sprint(index)] = item
	}
	return result
}

func jsType(value any) string {
	if value == nil {
		return "object"
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct, reflect.Pointer:
		return "object"
	case reflect.Bool:
		return "boolean"
	case reflect.String:
		return "string"
	default:
		return "number"
	}
}
