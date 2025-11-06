package utils

import (
	"fmt"
	"math/rand"
	"reflect"

	"github.com/pkg/errors"
)

// haystack supported types: slice, array or map``
func InArray(needle interface{}, haystack interface{}) bool {
	val := reflect.ValueOf(haystack)
	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			if reflect.DeepEqual(needle, val.Index(i).Interface()) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range val.MapKeys() {
			if reflect.DeepEqual(needle, val.MapIndex(k).Interface()) {
				return true
			}
		}
	}

	return false
}

// ArrayColumn array_column()
func ArrayColumn(input map[string]map[string]interface{}, columnKey string) []interface{} {
	columns := make([]interface{}, 0, len(input))
	for _, val := range input {
		if v, ok := val[columnKey]; ok {
			columns = append(columns, v)
		}
	}
	return columns
}

// ArrayKeys array_keys()
func ArrayKeys(elements map[interface{}]interface{}) []interface{} {
	i, keys := 0, make([]interface{}, len(elements))
	for key := range elements {
		keys[i] = key
		i++
	}
	return keys
}

// ArrayValues array_values()
func ArrayValues(elements map[interface{}]interface{}) []interface{} {
	i, values := 0, make([]interface{}, len(elements))
	for _, val := range elements {
		values[i] = val
		i++
	}
	return values
}

func SliceStructByName(elements interface{}, tag interface{}) ([]interface{}, error) {
	sliceValue := reflect.ValueOf(elements)
	l := sliceValue.Len()
	params := make([]interface{}, 0)
	valueTypeBool := false
	for i := 0; i < l; i++ {
		value := sliceValue.Index(i) // Value of item
		valueType := value.Type()    // Type of item
		if valueType.Kind() != reflect.Struct {
			return params, errors.New("need struct kind")
		}
		// fmt.Printf("type-kind: %s, type-name: %s, value: %v\n", valueType.Kind(), valueType.Name(), value.Interface())
		num := value.NumField()
		for j := 0; j < num; j++ {
			if valueType.Field(j).Name == tag {
				valueTypeBool = true
				params = append(params, value.Field(j).Interface())
			}
			// fmt.Printf("name: %s, type: %s, value: %v\n", valueType.Field(j).Name, value.Field(j).Type(), value.Field(j).Interface())
		}
	}
	if !valueTypeBool {
		return params, fmt.Errorf("struct param not found:%s", tag.(string))
	}
	return params, nil
}

// 定义一个新的类型：element
type element interface {
	// element 支持如下类型
	string | int8 | int16 | int32 | int64 | int | float32 | float64 | uint | uint8 | uint16 | uint32 | uint64
}

// UniqueArray 数组或slice边去重
func UniqueArray[T element](arr []T) []T {
	tmp := make(map[T]struct{})
	l := len(arr)
	if l == 0 {
		return arr
	}

	rel := make([]T, 0, l)
	for _, item := range arr {
		_, ok := tmp[item]
		if ok {
			continue
		}
		tmp[item] = struct{}{}
		rel = append(rel, item)
	}

	return rel[:len(tmp)]
}

// Shuffle 打乱数组
func Shuffle[T element](arr []T) {
	rand.Shuffle(len(arr), func(i, j int) {
		arr[i], arr[j] = arr[j], arr[i]
	})
}
