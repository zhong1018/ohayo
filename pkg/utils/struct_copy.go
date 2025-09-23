package utils

import (
	"errors"
	"fmt"
	"reflect"
)

// StructCopyProperties 结构体对象赋值
func StructCopyProperties(dst, src interface{}) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = errors.New(fmt.Sprintf("%v", e))
		}
	}()

	dstType, dstValue := reflect.TypeOf(dst), reflect.ValueOf(dst)
	srcType, srcValue := reflect.TypeOf(src), reflect.ValueOf(src)

	if dstType.Kind() != reflect.Ptr || dstType.Elem().Kind() != reflect.Struct {
		return errors.New("dst对象必须是结构体指针")
	}

	if srcType.Kind() == reflect.Ptr {
		srcType, srcValue = srcType.Elem(), srcValue.Elem()
	}
	if srcType.Kind() != reflect.Struct {
		return errors.New("src对象非结构体")
	}
	dstType, dstValue = dstType.Elem(), dstValue.Elem()
	for i := 0; i < dstType.NumField(); i++ {
		dstProperty, dstPropertyValue := dstType.Field(i), dstValue.Field(i)
		// todo 支持标签
		srcPropertyValue := srcValue.FieldByName(dstProperty.Name)
		// 不存在该属性
		if !srcPropertyValue.IsValid() {
			continue
		}
		// 结构体递归
		var copyValue reflect.Value
		if dstProperty.Type == srcPropertyValue.Type() {
			copyValue = srcPropertyValue
		} else if dstProperty.Type.Kind() == reflect.Struct && srcPropertyValue.Kind() == reflect.Struct {
			copyValue = reflect.New(dstPropertyValue.Type())
			err = StructCopyProperties(copyValue.Interface(), srcPropertyValue.Interface())
			if err != nil {
				return err
			}
			// 切片类型
		} else if dstProperty.Type.Kind() == reflect.Slice && srcPropertyValue.Kind() == reflect.Slice {
			// 切片嵌套结构体复制
			if dstProperty.Type.Elem().Kind() == reflect.Struct && srcPropertyValue.Type().Elem().Kind() == reflect.Struct {
				number := srcPropertyValue.Len()
				copyValue = reflect.MakeSlice(dstProperty.Type, number, number)
				for i := 0; i < number; i++ {
					temp := reflect.New(dstProperty.Type.Elem())
					err = StructCopyProperties(temp.Interface(), srcPropertyValue.Index(i).Interface())
					if err != nil {
						return err
					}
					copyValue.Index(i).Set(temp.Elem())
				}
			}
		} else if dstProperty.Type.Kind() == reflect.Map && srcPropertyValue.Kind() == reflect.Map {
			// todo
			continue
		} else {
			continue
		}
		if dstValue.Field(i).CanSet() {
			dstValue.Field(i).Set(copyValue)
		}
	}
	return err
}

func InterfaceCovert2Struct(dst, result interface{}) (err error) {
	resultType := reflect.TypeOf(result)
	if resultType.Kind() != reflect.Ptr {
		return errors.New("result 对象必须是结构体指针")
	}

	resByre, resByteErr := json.Marshal(dst)
	if resByteErr != nil {
		return
	}
	err = json.Unmarshal(resByre, result)
	if err != nil {
		return
	}
	return
}

// JsonUnmarshal 防止精度缺失
// func JsonUnmarshal(data []byte, v interface{}) (err error) {
//	dec := json.NewDecoder(bytes.NewBuffer(data))
//	dec.UseNumber()
//	err = dec.Decode(v)
//	return
// }
