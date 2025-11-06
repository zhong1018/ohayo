package adjust

// Config
// @Description:

// Config
// @Description:
type Config struct {
	AppToken          string            `mapstructure:"app_token" json:"app_token" yaml:"app_token"`
	RevenueRetryLimit int               `mapstructure:"revenue_retry_limit" json:"revenue_retry_limit" yaml:"revenue_retry_limit"`
	EventToken        map[string]string `mapstructure:"event_token" json:"event_token" yaml:"event_token"`
}
