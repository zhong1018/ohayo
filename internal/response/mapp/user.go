package mapp

type LoginResp struct {
	UserId     int    `json:"user_id"`
	Token      string `json:"token"`
	Name       string `json:"name"`
	Avatar     string `json:"avatar"`
	Gender     int    `json:"gender"`
	IsNew      bool   `json:"is_new"`
	CreateTime int    `json:"create_time"`
}
