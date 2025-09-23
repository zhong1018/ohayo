package env

import (
	"github.com/gin-gonic/gin"
)

func IsLocal(str string) bool {
	return str == gin.DebugMode
}

func IsTest(str string) bool {
	return str == gin.TestMode
}

func IsRelease(str string) bool {
	return str == gin.ReleaseMode
}
