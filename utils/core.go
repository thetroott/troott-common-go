package utils

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	commonrandom "github.com/thetroott/troott-common-go/random"
	commontypes "github.com/thetroott/troott-common-go/types"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const CacheKeyAuthRole = "backend.auth.roles"

func Slugit(payload commontypes.SlugitDTO) string {
	separator := payload.Options.Separator
	if separator == "" {
		separator = "-"
	}
	lowercase := true
	if payload.Options.Lowercase != nil {
		lowercase = *payload.Options.Lowercase
	}
	var result strings.Builder
	lastSeparator := false
	for _, character := range strings.TrimSpace(payload.Data) {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			if lowercase {
				character = unicode.ToLower(character)
			}
			result.WriteRune(character)
			lastSeparator = false
			continue
		}
		if !lastSeparator && result.Len() > 0 {
			result.WriteString(separator)
			lastSeparator = true
		}
	}
	return strings.Trim(result.String(), separator)
}

func CharLen(data string) int { return len([]rune(data)) }

func WordLen(data string) int { return len(strings.Fields(data)) }

func IsObject(value any) bool {
	if value == nil {
		return false
	}
	kind := reflect.TypeOf(value).Kind()
	return kind == reflect.Map || kind == reflect.Struct || kind == reflect.Pointer
}

func IsString(value any) bool { _, ok := value.(string); return ok }

func IsArray(value any) bool {
	if value == nil {
		return false
	}
	kind := reflect.TypeOf(value).Kind()
	return kind == reflect.Array || kind == reflect.Slice
}

func StrToArray(value string, separator string) []string { return strings.Split(value, separator) }

func StrToArrayES6(value string, separator string) []string { return StrToArray(value, separator) }

func StrIncludes(value any, included string) bool {
	return strings.Contains(fmt.Sprint(value), included)
}

func StrIncludesES6(value any, included string) bool { return StrIncludes(value, included) }

func ArrayIncludesES6(values []any, included any) bool { return ArrayIncludes(values, included) }

func ArrayIncludes(values []any, included any) bool {
	expected := fmt.Sprint(included)
	for _, value := range values {
		if fmt.Sprint(value) == expected {
			return true
		}
	}
	return false
}

func ListIncludes(values []string, list []string, mode string) bool {
	contains := func(expected string) bool {
		for _, value := range values {
			if value == expected {
				return true
			}
		}
		return false
	}
	if mode == "every" {
		for _, expected := range list {
			if !contains(expected) {
				return false
			}
		}
		return true
	}
	for _, expected := range list {
		if contains(expected) {
			return true
		}
	}
	return false
}

func IsEmptyObject(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() == reflect.Pointer {
		if reflected.IsNil() {
			return true
		}
		reflected = reflected.Elem()
	}
	switch reflected.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.String:
		return reflected.Len() == 0
	case reflect.Struct:
		return reflected.NumField() == 0
	default:
		return false
	}
}

func Capitalize(word string, each ...bool) string {
	if word == "" {
		return ""
	}
	capitalize := func(value string) string {
		runes := []rune(value)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		return string(runes)
	}
	if len(each) > 0 && each[0] {
		parts := strings.Split(word, " ")
		for index := range parts {
			parts[index] = capitalize(parts[index])
		}
		return strings.Join(parts, " ")
	}
	return capitalize(word)
}

func LeadingNum(value int, options ...any) string {
	if value < 0 {
		return ""
	}
	length, pad := 2, "0"
	if len(options) > 0 {
		if parsed, ok := options[0].(int); ok {
			length = parsed
		}
	}
	if len(options) > 1 {
		if parsed, ok := options[1].(string); ok && parsed != "" {
			pad = parsed
		}
	}
	result := strconv.Itoa(value)
	for len(result) < length {
		result = pad + result
	}
	return result
}

func SortData(data []any, property ...string) []any {
	prop := ""
	if len(property) > 0 {
		prop = property[0]
	}
	result := append([]any(nil), data...)
	sort.SliceStable(result, func(i, j int) bool {
		return valueByProperty(result[i], prop) < valueByProperty(result[j], prop)
	})
	return result
}

func valueByProperty(value any, property string) string {
	if property == "" {
		return fmt.Sprint(value)
	}
	if mapped, ok := value.(map[string]any); ok {
		return fmt.Sprint(mapped[property])
	}
	reflected := reflect.Indirect(reflect.ValueOf(value))
	if reflected.IsValid() && reflected.Kind() == reflect.Struct {
		field := reflected.FieldByName(property)
		if field.IsValid() {
			return fmt.Sprint(field.Interface())
		}
	}
	return ""
}

func RearrangeArray(from int, to int, values []any) []any {
	result := append([]any(nil), values...)
	if from < 0 || from >= len(result) || to < 0 || to >= len(result) {
		return result
	}
	item := result[from]
	result = append(result[:from], result[from+1:]...)
	result = append(result, nil)
	copy(result[to+1:], result[to:])
	result[to] = item
	return result
}

func IsObjectID(value string) bool {
	id, err := primitive.ObjectIDFromHex(value)
	return err == nil && id.Hex() == value
}

func ToMongoID(id string) (primitive.ObjectID, error) { return primitive.ObjectIDFromHex(id) }

func IsPos(value float64) bool { return !math.IsNaN(value) && value >= 0 }

func IsNeg(value float64) bool { return !math.IsNaN(value) && value < 0 }

func IsNumber(value any) bool {
	switch number := value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32:
		return true
	case float64:
		return !math.IsNaN(number)
	default:
		return false
	}
}

func IsZero(value any) bool {
	if !IsNumber(value) {
		return false
	}
	converted, err := strconv.ParseFloat(fmt.Sprint(value), 64)
	return err == nil && converted == 0
}

func Generate(size int, generationType string, alpha bool) (string, error) {
	switch generationType {
	case "code":
		return commonrandom.RandomCode(size, alpha)
	case "alpha":
		return commonrandom.RandomAlpha(size)
	case "num":
		return commonrandom.RandomNum(size)
	default:
		return "", nil
	}
}

func NotDefined(value any, truthy ...bool) bool { return !IsDefined(value, truthy...) }

func IsDefined(value any, truthy ...bool) bool {
	if value == nil {
		return false
	}
	converted := fmt.Sprint(value)
	if converted == "" {
		return false
	}
	if len(truthy) > 0 && truthy[0] {
		return converted == "true" || converted == "false"
	}
	return true
}

func IsPrecise(value any, length int) bool {
	parts := strings.Split(fmt.Sprint(value), ".")
	return len(parts) > 1 && len(parts[1]) == length
}

func HasDecimal(value any) bool { return strings.Contains(fmt.Sprint(value), ".") }

func ToDecimal(value float64, places int) float64 {
	power := math.Pow10(places)
	return math.Round(value*power) / power
}

func UIID(batch ...int) string {
	value := uuid.NewString()
	amount := 0
	if len(batch) > 0 {
		amount = batch[0]
	}
	parts := strings.Split(value, "-")
	switch amount {
	case 1:
		return parts[0]
	case 2:
		return parts[0] + "-" + parts[1] + parts[2]
	case 3:
		return parts[0] + "-" + parts[1] + parts[2] + "-" + parts[len(parts)-1]
	default:
		return value
	}
}

func HasSAC(value string) bool {
	return !regexp.MustCompile(`^[a-zA-Z0-9-_]+$`).MatchString(value)
}

func GetCodeFromName(name string) string {
	parts := strings.Split(name, " ")
	if len(parts) > 1 {
		var result strings.Builder
		for _, part := range parts {
			if part != "" {
				result.WriteString(strings.ToUpper(string([]rune(part)[0])))
			}
		}
		return result.String()
	}
	runes := []rune(name)
	if len(runes) > 3 {
		runes = runes[:3]
	}
	return strings.ToUpper(string(runes))
}

func IsJSON(value string) bool {
	var result any
	return json.Unmarshal([]byte(value), &result) == nil
}

func PickFrom[K comparable, V any](object map[K]V, keys []K) map[K]V {
	result := make(map[K]V, len(keys))
	for _, key := range keys {
		result[key] = object[key]
	}
	return result
}
