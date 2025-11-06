package event

// 发布后台服务器推送消息事件
const WsEventChannel = "WsEvent"

// ws 事件下发通知
type WsEvent struct {
	EventType EventType   `json:"event_type"`
	EventCode EventCode   `json:"event_code"`
	Data      interface{} `json:"data"`
}

type HelperNotifyData struct {
	NotifyIds []int `json:"notify_ids"` // 通知列表 id
}

// 定义 EventCode 类型
type EventCode int32
type EventType int32

// EventType
const (
	// EventUnknown 未知事件编码
	EventTypeUnknown EventType = iota
	// 事件类型，ai生成
	EventTypeAiGenerate
	// 事件类型，官方助手通知
	EventTypeHelperNotify
)

// HelperNotify EventCode
const (
	// EventCodeHelperNotifyUnknown 未知事件编码
	EventCodeHelperNotifyUnknown EventCode = iota
	// 事件编码，表示Helper通知成功
	EventCodeHelperNotifySuccess = 1
)
