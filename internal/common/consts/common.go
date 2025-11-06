package consts

// @Title:
// @Author: MingQun Zhang
// @Date: 2022/11/29 13:50

const (
	// 页面场景
	SceneUnknown      = iota // 未知
	SceneDiscoverPage        // 发现/搜索页面
	SceneProfilePage         // 创作者主页页面
	SceneChatPage            // 聊天页面

	// 角色字段变更类型
	ChangeTypeCharacterNone      = 0 // 无变更
	ChangeTypeCharacterInfo      = 1 // 角色信息变更
	ChangeTypeCharacterChatModel = 2 // 聊天模型变更

	// 角色封面缩略图大小
	CharacterCoverThumbWidth  = 500
	CharacterCoverThumbHeight = 875

	// 角色头像缩略图大小
	CharacterAvatarThumbWidth  = 200
	CharacterAvatarThumbHeight = 200
)
