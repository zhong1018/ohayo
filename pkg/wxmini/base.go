package wxmini

import (
	"sync"

	"github.com/gookit/config/v2"
)

var (
	once       sync.Once
	configItem = Config{}
)

func _init() {
	once.Do(func() {
		_ = config.BindStruct("wechat", &configItem)
	})
}
