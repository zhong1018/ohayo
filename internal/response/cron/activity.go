package cron

type ChangeActivitySignInEndResp struct {
	FilterActivityIds []int `json:"filter_activity_ids"`
	Results []ChangeActivityResult `json:"results"`
	IsNotify bool `json:"-"`
}

type ChangeActivityResult struct {
	ActivityId int `json:"activity_id"`
	Success bool `json:"success"`
	ErrorMsg string `json:"error_msg"`
}
