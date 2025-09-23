/**
@Description:
@Author: MingQun Zhang
@Date: 2023/2/10
**/
package error

import (
	"runtime"
	"strconv"
)

// ErrorStack
// @Description: 
// @param err
// @return string
// @since 2024-05-10 17:41:50
func ErrorStack(err error) string {
	if err != nil {
		msg := ``
		for i := 0; i < 4; i++ {
			_, file, line, _ := runtime.Caller(i)
			msg = msg + file + strconv.Itoa(line) + `
`
		}
		msg = msg + err.Error() + `
`
		return msg
	}
	return ``
}
