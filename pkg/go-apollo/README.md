### golang获取阿波罗配置信息



```
//example/mapplo_test.go 监听阿波罗配置修改

func Test_apollo_Watch(t *testing.T) {
	apo := goApollo.NewApolloClient(`ares`, `default`, `http://18.162.188.202:8080`, `config.json`, ``, ``)
	go apo.Watch()
	for {
	    //动态监听要使用channel
		data := <-apo.Ch
		fmt.Println(data)
	}
}

func Test_apollo_GetData(t *testing.T) {
    //静态获取，直接拿就行
	apo := goApollo.NewApolloClient(`ares`, `default`, `http://18.162.188.202:8080`, `config.json`, ``, ``)
	fmt.Println(apo.GetNamespaceData())

}
```
