package firebase

import (
	"sync"

	"github.com/gookit/config/v2"
)

var once sync.Once
var configMap map[string]Config

func _init() {
	once.Do(func() {
		configMap = make(map[string]Config)
		_ = config.BindStruct("firebase", &configMap)
	})
}
