package common

type CheckOrderStatusReq struct {
	TransactionId  string
	ThirdToken     string // 谷歌支付使用
	ThirdProductId string // 谷歌支付使用
	PayType        int
	UserId         int
	PackageName    string `json:"-"`
	AppID          int    `json:"-"`
	FixOrderId     string `json:"-"`
	FixOrderType   int    `json:"-"`
}

type FixOrderReq struct {
	ThirdOrderId string `json:"third_order_id" validate:"required|string" message:"required:第三方订单号不能为空"`
	PayType      int
	UserId       int
	PackageName  string `json:"-"`
	AppID        int    `json:"-"`
}

type CheckOrderPaymentReq struct {
	TransactionId  string
	ThirdToken     string // 谷歌支付使用
	ThirdProductId string // 谷歌支付使用
	PayType        int
	UserId         int
	PackageName    string
	AppID          int `json:"-"`
}
