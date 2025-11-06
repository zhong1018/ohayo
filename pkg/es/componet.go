package es

// Config
// @Description:
// @since 2022-12-09 11:44:10
type Config struct {
	DbAlias  string `json:"db_alias" mapstructure:"db_alias" yaml:"db_alias"` // 配置别名
	URL      string `json:"host" mapstructure:"host" yaml:"host"`
	Username string `json:"username" mapstructure:"username" yaml:"username"`
	Password string `json:"password" mapstructure:"password" yaml:"password"`
	DisSniff bool   `json:"dis_sniff" mapstructure:"dis_sniff" yaml:"dis_sniff"`
}
