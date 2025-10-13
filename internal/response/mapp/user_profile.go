package mapp

type UserProfileResp struct {
	Nickname       string   `json:"nickname"`
	Height         int      `json:"height"`
	Gender         int      `json:"gender"`
	FindGender     int      `json:"find_gender"`
	School         string   `json:"school"`
	JobId          int      `json:"job_id"`
	JobName        string   `json:"job_name"`
	EducationLevel int      `json:"education_level"`
	Birth          int   `json:"birth"`
	IncomeType     int      `json:"income_type"`
	Email          string   `json:"email"`
	Images         []string   `json:"images"`
	Remark         string   `json:"remark"`
}
