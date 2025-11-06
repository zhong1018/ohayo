package excelize

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type ExcelHeader struct {
	Title string `json:"title"`
	Key   string `json:"key"`
}

func BuildExcelBytes(data [][]interface{}) (*bytes.Buffer, error) {
	file := excelize.NewFile()
	streamWriter, err := file.NewStreamWriter("Sheet1")
	if err != nil {
		return nil, err
	}

	for rowId := 1; rowId <= len(data); rowId++ {
		rowData := data[rowId-1]
		cell, _ := excelize.CoordinatesToCellName(1, rowId)
		if err := streamWriter.SetRow(cell, rowData); err != nil {
			return nil, err
		}
	}
	if err := streamWriter.Flush(); err != nil {
		return nil, err
	}
	return file.WriteToBuffer()

}

func BuildExcelArray(data [][]interface{}, fileName string) error {
	file := excelize.NewFile()
	streamWriter, err := file.NewStreamWriter("Sheet1")
	if err != nil {
		return err
	}

	for rowId := 1; rowId <= len(data); rowId++ {
		rowData := data[rowId-1]
		cell, _ := excelize.CoordinatesToCellName(1, rowId)
		if err := streamWriter.SetRow(cell, rowData); err != nil {
			return err
		}
	}
	if err := streamWriter.Flush(); err != nil {
		return err
	}

	err = file.SaveAs(fileName)
	return err
}

func BuildExcelStream(header []ExcelHeader, data interface{}, fileName string, ctx *gin.Context) error {
	file := excelize.NewFile()
	streamWriter, err := file.NewStreamWriter("Sheet1")
	if err != nil {
		return err
	}

	dataRows, err := buildMap(data, header)
	for rowId := 1; rowId <= len(dataRows); rowId++ {
		rowData := dataRows[rowId-1]
		cell, _ := excelize.CoordinatesToCellName(1, rowId)
		if err := streamWriter.SetRow(cell, rowData); err != nil {
			return err
		}
	}
	if err := streamWriter.Flush(); err != nil {
		return err
	}

	defer func() {
		if err := recover(); err != nil {
			fmt.Println(err)
			return
		}
		return
	}()

	ctx.Writer.Header().Add(`Cache-Control`, `no-cache,must-revalidate`)
	ctx.Writer.Header().Add(`Content-Disposition`, `attachment; filename="`+fileName+`"`)
	ctx.Writer.Header().Add(`Content-Type`, `application/vnd.ms-excel`)
	ctx.Writer.Header().Add(`Cache-Control`, `max-age=0`)
	ctx.Writer.Header().Add(`Cache-Control`, ` cache, must-revalidate`)
	ctx.Writer.Header().Add(`Pragma`, `public`)
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return err
	}
	_, err = ctx.Writer.Write(buffer.Bytes())

	return err
}

func buildMap(data interface{}, headers []ExcelHeader) ([][]interface{}, error) {

	var allMap [][]interface{}

	dataValue := reflect.ValueOf(data)
	//反射 一定要是数组
	if dataValue.Kind() != reflect.Slice && dataValue.Kind() != reflect.Array {
		return allMap, errors.New(`data not an array or slice`)
	}

	//获取data的列表值，转换成map[string]interface{} //string为data中元素的name

	var allValueMap []map[string]interface{}

	for i := 0; i < dataValue.Len(); i++ {
		nv := dataValue.Index(i).Interface()
		t := reflect.TypeOf(nv)
		v := reflect.ValueOf(nv)
		tmpDataMap := map[string]interface{}{}
		for j := 0; j < t.NumField(); j++ {
			name, value := recursionValue(t.Field(j), v.Field(j), ``)
			tmpDataMap[name] = value
		}
		allValueMap = append(allValueMap, tmpDataMap)
	}
	//haeder的keyMap
	var keyMap []string

	//header行
	var maps []interface{}

	for k, v := range headers {
		keyMap = append(keyMap, headers[k].Key)
		maps = append(maps, v.Title)
	}

	allMap = append(allMap, maps)

	//data行数据
	for _, ValueMap := range allValueMap {
		var tmpMap []interface{}
		for _, header := range headers {
			if _, ok := ValueMap[header.Key]; ok {
				tmpMap = append(tmpMap, ValueMap[header.Key])
			} else {
				tmpMap = append(tmpMap, ``)
			}
		}
		allMap = append(allMap, tmpMap)
	}
	return allMap, nil
}

func recursionValue(field reflect.StructField, value reflect.Value, name string) (string, interface{}) {
	return field.Name, value.Interface()
}
