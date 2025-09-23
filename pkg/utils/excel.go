package utils

import (
	"errors"
	"fmt"
	"net/url"
	"path"

	"ohayo/pkg/excelize"

	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/7/5 14:08

// GetFormExcelData
// @Description: 获取表单excel数据
// @param ctx
// @param formFileName
// @param skipHeader
// @return excelData
// @return err
// @since 2023-07-05 13:58:51
func GetFormExcelData(ctx *gin.Context, formFileName string, skipHeader bool) (excelData [][]string, err error) {

	file, err := ctx.FormFile(formFileName)
	if err != nil {
		return excelData, errors.New(fmt.Sprintf(`文件上传错误：%s`, err.Error()))
	}

	fileExt := path.Ext(file.Filename)
	if fileExt != ".xlsx" {
		return excelData, errors.New("文件格式错误, 仅支持.xlsx文件")
	}

	fileObj, err := file.Open()
	if err != nil {
		return excelData, errors.New(fmt.Sprintf(`文件读取错误：%s`, err.Error()))
	}
	fileObj.Close()

	excelData, err = excelize.ReaderExcel(fileObj)
	if err != nil {
		return excelData, errors.New(fmt.Sprintf(`文件解析错误：%s`, err.Error()))
	}

	if skipHeader && len(excelData) > 0 {
		excelData = excelData[1:]
	}

	return excelData, nil
}

// ExportExcelFile
// @Description: 导出excel文件
// @param ctx
// @param header
// @param data
// @param fileName
// @return error
// @since 2023-07-24 15:47:18
func ExportExcelFile(ctx *gin.Context, header []interface{}, data [][]interface{}, fileName string) error {

	var dataList [][]interface{}

	dataList = append(dataList, header)
	dataList = append(dataList, data...)

	excelBuffer, err := excelize.BuildExcelBytes(dataList)
	if err != nil {
		return err
	}

	fileName = url.QueryEscape(fileName + "_" + carbon.Now(carbon.PRC).ToShortDateTimeString() + ".xlsx")

	ctx.Writer.Header().Add(`Cache-Control`, `no-cache,must-revalidate`)
	ctx.Writer.Header().Add(`Content-Disposition`, `attachment; filename="`+fileName+`"`)
	ctx.Writer.Header().Add(`Content-Type`, `application/vnd.ms-excel`)
	ctx.Writer.Header().Add(`Cache-Control`, `max-age=0`)
	ctx.Writer.Header().Add(`Cache-Control`, ` cache, must-revalidate`)
	ctx.Writer.Header().Add(`Pragma`, `public`)

	_, err = ctx.Writer.Write(excelBuffer.Bytes())
	if err != nil {
		return err
	}

	return nil
}
