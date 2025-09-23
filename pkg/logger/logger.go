package logger

import (
	"ohayo/pkg/wslogger"
)

func InitLogger(path, name string, maxSize int, maxAge int) {
	conf := &wslogger.Config{
		Level:    "debug",
		Store:    path,
		FileName: name,
		MaxSize:  maxSize,
		MaxAge:   maxAge,
		Compress: false,
		Encoding: "json",
	}
	err := wslogger.Initialize(conf)
	if err != nil {
		panic(err)
	}
}
