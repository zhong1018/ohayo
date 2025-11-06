package logic

import (
	"errors"
	"fmt"

	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/utils"

	"ohayo/pkg/wslogger"

	"github.com/fwhezfwhez/errorx"

	"github.com/gin-gonic/gin"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/9/1
**/

// BaseLogic
// @Description:
type BaseLogic struct {
	Error error
	Code  int
}

// AddError
// @Description: 添加错误
// @receiver bl
// @param err
// @param codes
// @since 2022-12-02 10:42:16
func (bl *BaseLogic) AddError(err error, codes ...int) {

	if err == nil {
		return
	}
	if bl.Error == nil {
		bl.Error = err
	} else if bl.Error != nil {
		bl.Error = fmt.Errorf("%v; %w", bl.Error, err)
	}

	if len(codes) > 0 {
		bl.Code = codes[0]
	}

	return
}

// HasError
// @Description:
// @receiver bl
// @return bool
func (bl *BaseLogic) HasError() bool {
	if bl.Error != nil {
		return true
	}
	return false
}

// LoggerError
// @Description:
// @receiver bl
func (bl *BaseLogic) LoggerError() {
	errInfo := errorx.Wrap(bl.Error).Error()
	wslogger.Error(errInfo)
	feishu_msg.SendMsg(errInfo)
}

// SetSysError
// @Description:
// @receiver bl
// @since 2022-11-29 23:37:12
func (bl *BaseLogic) SetSysError(err error) {
	if err == nil {
		return
	}

	if gin.Mode() == gin.ReleaseMode {
		feishu_msg.SendMsg(utils.ErrorStack(err, 20))
		bl.Error = errors.New(`系统错误`)
		return
	}

	bl.Error = err
}
