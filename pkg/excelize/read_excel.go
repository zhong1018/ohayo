package excelize

import (
	"fmt"
	"io"
	
	"github.com/xuri/excelize/v2"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2023/7/3
**/

// ReaderExcel
// @Description: 读取excel并导出成二维数组
// @param file
// @param SheetName
// @return [][]string
// @return error
// @since 2023-07-03 14:52:40
func ReaderExcel(file io.Reader, SheetName ...string) ([][]string, error) {
	
	var excelData [][]string
	f, err := excelize.OpenReader(file)
	
	defer func() {
		if err = f.Close(); err != nil {
			fmt.Println(err.Error())
		}
	}()
	
	nowSheetName := f.GetSheetName(0)
	if len(SheetName) > 0 {
		nowSheetName = SheetName[0]
	}
	
	rows, err := f.GetRows(nowSheetName)
	if err != nil {
		fmt.Println(err)
		return excelData, err
	}
	
	for _, row := range rows {
		var line []string
		for _, colCell := range row {
			line = append(line, colCell)
		}
		
		excelData = append(excelData, line)
	}
	
	return excelData, nil
}
