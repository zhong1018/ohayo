package wxmini

// Config 微信服务号配置
type Config struct {
	AppID       string `mapstructure:"app_id" json:"app_id" yaml:"app_id"`
	AppSecret   string `mapstructure:"app_secret" json:"app_secret" yaml:"app_secret"`
	RedirectURI string `mapstructure:"redirect_uri" json:"redirect_uri" yaml:"redirect_uri"`
}
