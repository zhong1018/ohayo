package redis

// RedisComponent 组件接口
type Component interface {
	GetConfig() Config
	// key
	Get(key string, result interface{}) (err error)
	Set(key string, value interface{}) (err error)
	SetEx(key string, value interface{}, ex int) (err error)
	Del(key string) (err error)
	Exists(key string) (exists bool, err error)
	Incr(key string) (result int, err error)
	IncrEx(key string, ex int) (result int, err error)
	TTL(key string) (result int, err error)
	
	// list
	LLen(key string) (result int, err error)
	RPush(key string, value interface{}) (newLen int, err error)
	RPushX(key string, value interface{}) (newLen int, err error)
	LPop(key string, result interface{}) error
	BLPop(keys []string, timeout int, result interface{}) (key string, err error)
	
	// set
	
	// hash
	ScanAll(match string, count ...int) (keys []string, err error)
}

// Config redis配置文件
type Config struct {
	DbAlias      string `mapstructure:"db_alias" json:"db_alias" yaml:"db_alias"` // 配置别名
	Addr         string `mapstructure:"addr" json:"addr" yaml:"addr"`
	Password     string `mapstructure:"password" json:"password" yaml:"password"`
	DB           int    `mapstructure:"db" json:"db" yaml:"db"`
	MinIdleConns int    `mapstructure:"min_idle_conns" json:"min_idle_conns" yaml:"min_idle_conns"`
}
