package wslogger

import (
	"errors"
	"io"
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var debugLogger *zap.Logger
var infoLogger *zap.Logger
var warningLogger *zap.Logger
var errorLogger *zap.Logger
var customLogger sync.Map
var initConfig *Config

var debugWriter io.Writer
var infoWriter io.Writer
var warningWriter io.Writer
var errorWriter io.Writer

func Initialize(config *Config) error {
	if nil == config {
		return errors.New(`config is must`)
	}

	initConfig = config

	zap, writer, err := NewZapLogger(*config, `debug`)
	if err == nil {
		debugLogger = zap
		debugWriter = writer
	}
	zap, writer, err = NewZapLogger(*config, `info`)
	if err == nil {
		infoLogger = zap
		infoWriter = writer
	}

	zap, writer, err = NewZapLogger(*config, `warning`)
	if err == nil {
		warningLogger = zap
		warningWriter = writer
	}

	zap, writer, err = NewZapLogger(*config, `errors`)
	if err == nil {
		errorLogger = zap
		errorWriter = writer
	}

	return err
}

func Logger() *zap.Logger {
	if nil == debugLogger {
		debugLogger = zap.NewExample()
	}
	return debugLogger
}

func Writer() io.Writer {
	if nil == debugWriter {
		debugWriter = os.Stdout
	}
	return debugWriter
}

func InfoWriter() io.Writer {
	if nil == infoWriter {
		infoWriter = os.Stdout
	}
	return infoWriter
}

func WarningWriter() io.Writer {
	if nil == warningWriter {
		warningWriter = os.Stdout
	}
	return warningWriter
}

func ErrorWriter() io.Writer {
	if nil == errorWriter {
		errorWriter = os.Stdout
	}
	return errorWriter
}

func Debug(msg string, fields ...zapcore.Field) {
	if nil == debugLogger {
		debugLogger = zap.NewExample()
	}
	debugLogger.Debug(msg, fields...)
}

func Debugf(template string, args ...interface{}) {
	if nil == debugLogger {
		debugLogger = zap.NewExample()
	}
	debugLogger.Sugar().Debugf(template, args...)
}

func Info(msg string, fields ...zapcore.Field) {
	if nil == infoLogger {
		infoLogger = zap.NewExample()
	}
	infoLogger.Info(msg, fields...)
}

func Infof(template string, args ...interface{}) {
	if nil == infoLogger {
		infoLogger = zap.NewExample()
	}
	infoLogger.Sugar().Infof(template, args...)
}

func Warn(msg string, fields ...zapcore.Field) {
	if nil == warningLogger {
		warningLogger = zap.NewExample()
	}
	warningLogger.Warn(msg, fields...)
}

func Warnf(template string, args ...interface{}) {
	if nil == warningLogger {
		warningLogger = zap.NewExample()
	}
	warningLogger.Sugar().Warnf(template, args...)
}

func Error(msg string, fields ...zapcore.Field) {
	if nil == errorLogger {
		errorLogger = zap.NewExample()
	}
	errorLogger.Error(msg, fields...)
}

func Errorf(template string, args ...interface{}) {
	if nil == errorLogger {
		errorLogger = zap.NewExample()
	}
	errorLogger.Sugar().Errorf(template, args...)
}

func Custom(loggerType string, msg string, fields ...zapcore.Field) {
	loggerValue, ok := customLogger.Load(loggerType)
	if !ok {
		zapLogger, _, err := NewZapLogger(*initConfig, loggerType)
		if err != nil {
			return
		}
		loggerValue, _ = customLogger.LoadOrStore(loggerType, zapLogger)
	}

	logger := loggerValue.(*zap.Logger)
	logger.Info(msg, fields...)
}

func Customf(loggerType string, template string, args ...interface{}) {
	loggerValue, ok := customLogger.Load(loggerType)
	if !ok {
		zapLogger, _, err := NewZapLogger(*initConfig, loggerType)
		if err != nil {
			return
		}
		loggerValue, _ = customLogger.LoadOrStore(loggerType, zapLogger)
	}

	logger := loggerValue.(*zap.Logger)
	logger.Sugar().Infof(template, args)
}
