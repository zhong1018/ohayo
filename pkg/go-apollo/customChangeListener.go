package goApollo

import (
	"github.com/apolloconfig/agollo/v4/storage"
)

type CustomChangeListener struct {
	ch chan ApolloData
}

func (c *CustomChangeListener) OnChange(changeEvent *storage.ChangeEvent) {
	for key, value := range changeEvent.Changes {
		data := ApolloData{
			Key:   key,
			Value: value.NewValue,
		}
		c.ch <- data
	}
}

func (c *CustomChangeListener) OnNewestChange(event *storage.FullChangeEvent) {
	//write your code here
}
