package mapp

type GenerateUploadUrlResponse struct {
	PresignedUrl string `json:"presigned_url"`
	ObjectKey    string `json:"object_key"` // 返回生成的对象键，用于后续引用
}

type AiCharacterData struct {
	// id
	Id int64 `json:"id"` // id
	// 名称
	Name string `json:"name"` // 名字
	// 头像
	Avatar string `json:"avatar"` // 头像
	// 封面
	Cover string `json:"cover"` // 封面
	// 缩略头像
	ThumbAvatar string `json:"thumbAvatar"` // 缩略头像
	// 缩略封面
	ThumbCover string `json:"thumbCover"` // 缩略封面
	// 动态封面
	DynamicCover string `json:"dynamicCover"` // 动态封面
	// 年龄
	Age int32 `json:"age"` // 年龄
	// 性别 0 其他，1 男，2 女
	Gender int32 `json:"gender"` // 性别 0 其他，1 男，2 女
	// 星座id
	ZodiacId int64 `json:"zodiacId"` // 星座id
	// 标签数组
	Tags []int32 `json:"tags"` // 标签数组
	// 简介
	Description string `json:"description"` // 简介
	// 开场白
	FirstMessage string `json:"firstMessage"` // 开场白
	// 热度
	Hotness int64 `json:"hotness"` // 热度
	// 审核状态 0 无需审核 1 待审核，2 审核通过，3 审核拒绝
	AuditStatus int32 `json:"auditStatus"` // 审核状态
	// 创建用户id
	CreatorId int64 `json:"creatorId"`
	// 角色可见性 true: 公开 false: 私有
	Visibility bool `json:"visibility"` // 角色可见性 true: 公开 false: 私有
	// 标签名称
	TagsName []string `json:"tagsName"` // 标签名称
	// 角色类型 1普通角色 2 官方助手
	CharacterType int32 `json:"characterType"` // 角色类型 1普通角色 2 官方助手
	// 是否为官方角色 1 是 2 否
	IsOfficial bool `json:"isOfficial"` // 是否为官方角色
	// 聊天模型ID
	ChatModelId int64 `json:"chatModelId"` // 聊天模型ID
	// 聊天模型信息
	ChatModelInfo *ChatModelInfoData `json:"chatModelInfo"` // 聊天模型信息
	// 音色id
	SpeakerId string `json:"speakerId"` // 音色id
	// 音调
	PitchRate float32 `json:"pitchRate"` // 音调
	// 语速
	SpeechRate float32 `json:"speechRate"` // 语速
	// 小标题
	Subtitle string `json:"subtitle"` // 小标题
	// 创建人名称
	CreatorName string `json:"creatorName"` // 创建人名称
}

type ChatModelInfoData struct {
	// 主键ID
	Id int64 `json:"id"` // 主键ID
	// 模型名称
	Name string `json:"name"` // 模型名称
	// 收费列表
	ChargeList []*ChatModelChargeItem `json:"chargeList"` // 收费列表
}

type ChatModelChargeItem struct {
	// 收费用户 0所有 1普通用户 2订阅用户
	ChargeUserType int32 `json:"chargeUserType"` // 收费用户 0所有 1普通用户 2订阅用户
	// 收费类型 1 按次收费，2每日免费X次
	ChargeType int32 `json:"chargeType"` // 收费类型 1 按次收费，2每日免费X次
	// 收费值
	ChargeValue float64 `json:"chargeValue"` // 收费值
}

type UploadPresignedUrlResponse struct {
	PreSignedUrl string `json:"pre_signed_url" validate:"required"`
	EndpointUrl  string `json:"endpoint_url" validate:"required"`
}
