package firebase

// Config
// @Description:

// Config
// @Description:
type Config struct {
	Type                    string `mapstructure:"type" json:"type" yaml:"type"`
	ProjectID               string `mapstructure:"project_id" json:"project_id" yaml:"project_id"`
	PrivateKeyID            string `mapstructure:"private_key_id" json:"private_key_id" yaml:"private_key_id"`
	PrivateKey              string `mapstructure:"private_key" json:"private_key" yaml:"private_key"`
	ClientEmail             string `mapstructure:"client_email" json:"client_email" yaml:"client_email"`
	ClientID                string `mapstructure:"client_id" json:"client_id" yaml:"client_id"`
	AuthURI                 string `mapstructure:"auth_uri" json:"auth_uri" yaml:"auth_uri"`
	TokenURI                string `mapstructure:"token_uri" json:"token_uri" yaml:"token_uri"`
	AuthProviderX509CertURL string `mapstructure:"auth_provider_x509_cert_url" json:"auth_provider_x509_cert_url" yaml:"auth_provider_x509_cert_url"`
	ClientX509CertURL       string `mapstructure:"client_x509_cert_url" json:"client_x509_cert_url" yaml:"client_x509_cert_url"`
	UniverseDomain          string `mapstructure:"universe_domain" json:"universe_domain" yaml:"universe_domain"`
}
