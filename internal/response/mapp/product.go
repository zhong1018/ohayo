package mapp

type ProductListResp struct {
	CoinProducts []*CoinProductInfo `json:"coin_products"`
}

type CoinProductInfo struct {
	Id             int     `json:"id"`
	Name           string  `json:"name"`
	Intro          string  `json:"intro"`
	Tag            string  `json:"tag"`
	OriginalPrice  float64 `json:"original_price"`
	Price          float64 `json:"price"`
	ThirdProductID string  `json:"third_product_id"`
	CoinNum        int     `json:"coin_num"`
	IconUrl        string  `json:"icon_url"`
}
