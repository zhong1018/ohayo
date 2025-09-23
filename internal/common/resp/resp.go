package resp

import (
	"net/http"
	"strings"

	"ohayo/internal/common/consts"
	"ohayo/internal/i18n"
	errors "ohayo/pkg/error"
	"ohayo/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

func Result(ctx *gin.Context, code int, data interface{}, msg string) {
	if data == nil {
		data = struct{}{}
	}

	ctx.JSON(http.StatusOK, Response{
		code,
		data,
		MsgTranslate(ctx, msg),
	})
}

func Ok(ctx *gin.Context) {
	_, msg := errors.ParserErr(errors.Success())
	Result(ctx, consts.SuccessCode, struct{}{}, msg)
}

func OkWithData(ctx *gin.Context, data interface{}) {
	_, msg := errors.ParserErr(errors.Success())
	Result(ctx, consts.SuccessCode, data, msg)
}

func OkWithResult(ctx *gin.Context, data interface{}) {
	_, msg := errors.ParserErr(errors.Success())
	Result(ctx, consts.SuccessCode, map[string]interface{}{"result": data}, msg)
}

func OkResp(ctx *gin.Context, msg string, data interface{}) {
	if msg == "" {
		_, msg = errors.ParserErr(errors.Success())
	}

	Result(ctx, consts.SuccessCode, data, msg)
}

func Fail(ctx *gin.Context) {
	Result(ctx, consts.FailCode, struct{}{}, `fail`)
}

func FailWithMessageNotTranslate(ctx *gin.Context, msg string) {
	ctx.JSON(http.StatusOK, Response{
		consts.FailCode,
		struct{}{},
		msg,
	})
}

func FailWithMessage(ctx *gin.Context, message string) {
	// 先转化为自定义CODE
	code := consts.FailCode
	tmpMessage := message
	tmpMessages := strings.Split(tmpMessage, "__")
	if len(tmpMessages) > 1 {
		tmpMessage = tmpMessages[0]
	}
	if msgCode, found := consts.ErrMsgCodeMap[tmpMessage]; found {
		code = msgCode
	}

	Result(ctx, code, struct{}{}, message)
}

func FailWithCode(ctx *gin.Context, code int, message string) {
	Result(ctx, code, struct{}{}, message)
}

func MsgTranslate(ctx *gin.Context, msg string) string {

	if msg != "" {
		lang := ctx.GetInt(`lang`)
		if lang == 0 {
			lang = consts.I18nLanguageZhCn
		}

		var i18nMsg []string
		msgArr := strings.Split(msg, "、")
		for _, msgStr := range msgArr {
			i18nMsg = append(i18nMsg, i18n.I18nConvert(lang, msgStr))
		}

		if len(i18nMsg) > 0 {
			msg = strings.Join(utils.UniqueArray[string](i18nMsg), "、")
		}
	}

	return msg
}
