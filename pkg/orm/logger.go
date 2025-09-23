package orm

import (
	"context"
	"log"
	"runtime"
	"strings"
	"time"

	"gorm.io/gorm/logger"
)

// Colors
const (
	Reset       = "\033[0m"
	Red         = "\033[31m"
	Green       = "\033[32m"
	Yellow      = "\033[33m"
	Blue        = "\033[34m"
	Magenta     = "\033[35m"
	Cyan        = "\033[36m"
	White       = "\033[37m"
	BlueBold    = "\033[34;1m"
	MagentaBold = "\033[35;1m"
	RedBold     = "\033[31;1m"
	YellowBold  = "\033[33;1m"
)

// CustomLogger 自定义日志结构
type CustomLogger struct {
	logger.Interface
}

// LogMode 设置日志级别
func (c *CustomLogger) LogMode(level logger.LogLevel) logger.Interface {
	return &CustomLogger{c.Interface.LogMode(level)}
}

// Info 打印信息日志
func (c *CustomLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	traceID := getTraceID(ctx)
	log.Printf("[INFO] [trace_id: %s] "+msg, append([]interface{}{traceID}, data...)...)
}

// Warn 打印警告日志
func (c *CustomLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	traceID := getTraceID(ctx)
	log.Printf("[WARN] [trace_id: %s] "+msg, append([]interface{}{traceID}, data...)...)
}

// Error 打印错误日志
func (c *CustomLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	traceID := getTraceID(ctx)
	log.Printf("[ERROR] [trace_id: %s] "+msg, append([]interface{}{traceID}, data...)...)
}

// Trace 打印 SQL 执行日志
func (c *CustomLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	traceID := getTraceID(ctx)
	sql, rows := fc()
	elapsed := time.Since(begin)

	traceStr := Green + "[trace_id: %s]" + Reset + " %s:%d\n" + Reset + Yellow + "[%s] " + BlueBold + "[rows:%v]" + Reset + " %s"
	traceErrStr := RedBold + "[trace_id: %s]" + Reset + " %s:%d\n" + Reset + Yellow + "[%s] " + BlueBold + "[rows:%v]" + Reset + " %s | Err: %s"
	// 获取调用文件名和行号
	file, line := getCallerInfo()
	if err != nil {
		log.Printf(traceErrStr, traceID, file, line, elapsed, rows, sql, err)
	} else {
		log.Printf(traceStr, traceID, file, line, elapsed, rows, sql)
	}
}

// getCallerInfo 获取调用文件名和行号
func getCallerInfo() (string, int) {
	// 遍历调用栈，跳过框架代码
	for skip := 2; skip < 10; skip++ { // 从调用栈的第 2 层开始
		_, file, line, ok := runtime.Caller(skip)
		if !ok {
			break
		}
		// 过滤掉 GORM 或标准库的路径
		if !strings.Contains(file, "gorm.io") && !strings.Contains(file, "runtime/") {
			return file, line
		}
	}
	return "unknown", 0
}

// getTraceID 从上下文中获取 trace_id
func getTraceID(ctx context.Context) string {
	traceID, ok := ctx.Value("x-trace-id").(string)
	if !ok {
		return "unknown"
	}
	return traceID
}
