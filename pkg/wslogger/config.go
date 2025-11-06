package wslogger

const (
	_logFileName     = "system"
	_logLevelInfo    = "info"
	_logLevelWarn    = "warn"
	_logLevelError   = "error"
	_logMaxSize      = 15
	_logMaxAge       = 15
	_logEncodingJson = "json"
)

// logger 配置
type Config struct {
	Level    string `json:"level"`     //日志级别 debug|info|warn|error
	Store    string `json:"store"`     //日志目录
	FileName string `json:"file_name"` //日志文件名称
	MaxSize  int    `json:"max_size"`  //日志文件最大M字节
	MaxAge   int    `json:"max_age"`   //日志文件最大存活的天数
	Compress bool   `json:"compress"`  //是否启用压缩
	Encoding string `json:"encoding"`  //日志编码 console|json
}
