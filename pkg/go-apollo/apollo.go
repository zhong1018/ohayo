package goApollo

import (
	"github.com/apolloconfig/agollo/v4"
	"github.com/apolloconfig/agollo/v4/env/config"
)

type apolloClient struct {
	Config   *config.AppConfig
	Ch       chan ApolloData
	Err      chan error
	listener *CustomChangeListener
}

// c := &config.AppConfig{
// mappID:            "ares",
// Cluster:          "default",
// IP:               "http://18.162.188.202:8080",
// NamespaceName:    "config.json",
// IsBackupConfig:   false,
// BackupConfigPath: “,
// Secret:           "",
// }
func NewApolloClient(appId, cluster, uri, namespace, secret, backupPath string) *apolloClient {
	c := &config.AppConfig{
		AppID:            appId,
		Cluster:          cluster,
		IP:               uri,
		NamespaceName:    namespace,
		IsBackupConfig:   false,
		BackupConfigPath: ``,
		Secret:           secret,
	}
	if backupPath != `` {
		c.BackupConfigPath = backupPath
		c.IsBackupConfig = true
	}
	apolloClient := apolloClient{
		Config: c,
		Ch:     make(chan ApolloData, 1),
		Err:    make(chan error, 1),
	}
	return &apolloClient
}

func (apl *apolloClient) GetNamespaceData() ([]ApolloData, error) {
	var configData []ApolloData
	configData = []ApolloData{}
	client, err := agollo.StartWithConfig(func() (*config.AppConfig, error) {
		return apl.Config, nil
	})
	if err != nil {
		return configData, err
	}
	storage := client.GetConfig(apl.Config.NamespaceName)
	storage.GetCache().Range(func(key, value interface{}) bool {
		apolloData := ApolloData{
			Key:   key,
			Value: value,
		}
		configData = append(configData, apolloData)

		return true
	})
	return configData, err
}

func (apl *apolloClient) Watch() {
	client, err := agollo.StartWithConfig(func() (*config.AppConfig, error) {
		return apl.Config, nil
	})
	if err != nil {
		apl.Err <- err
		return
	}
	apl.listener = &CustomChangeListener{
		ch: apl.Ch,
	}
	client.AddChangeListener(apl.listener)
}
