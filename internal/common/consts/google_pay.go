package consts

const (
	GooglePaySubscriptionRecovered int = iota + 1
	GooglePaySubscriptionRenewed
	GooglePaySubscriptionCanceled
	GooglePaySubscriptionPurchased
	GooglePaySubscriptionOnHold
	GooglePaySubscriptionInGracePeriod
	GooglePaySubscriptionRestarted
	GooglePaySubscriptionPriceChangeConfirmed
	GooglePaySubscriptionDeferred
	GooglePaySubscriptionPaused
	GooglePaySubscriptionPauseScheduleChanged
	GooglePaySubscriptionRevoked
	GooglePaySubscriptionExpired
)

const (
	GooglePayOneTimeProductPurchased = 1 // 用户成功购买了一次性商品
	GooglePayOneTimeProductCanceled  = 2 // 用户已取消待处理的一次性商品购买交易。
)

func GooglePayNotifyTypeName(nType int) string {
	nMap := map[int]string{
		GooglePaySubscriptionRecovered:            "从帐号保留状态恢复了订阅",
		GooglePaySubscriptionRenewed:              "续订了处于活动状态的订阅",
		GooglePaySubscriptionCanceled:             "自愿或非自愿地取消了订阅。如果是自愿取消，在用户取消时发送",
		GooglePaySubscriptionPurchased:            "购买了新的订阅",
		GooglePaySubscriptionOnHold:               "订阅已进入帐号保留状态（如果已启用）",
		GooglePaySubscriptionInGracePeriod:        "订阅已进入宽限期（如果已启用）",
		GooglePaySubscriptionRestarted:            "用户已通过 Play > 帐号 > 订阅重新激活其订阅（需要选择使用订阅恢复功能）",
		GooglePaySubscriptionPriceChangeConfirmed: "用户已成功确认订阅价格变动",
		GooglePaySubscriptionDeferred:             "订阅的续订时间点已延期",
		GooglePaySubscriptionPaused:               "订阅已暂停",
		GooglePaySubscriptionPauseScheduleChanged: "订阅暂停计划已更改",
		GooglePaySubscriptionRevoked:              "用户在到期时间之前已撤消订阅",
		GooglePaySubscriptionExpired:              "订阅已到期",
	}

	if _, ok := nMap[nType]; ok {
		return nMap[nType]
	}

	return "未知"
}
