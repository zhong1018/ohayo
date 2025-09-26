package mapp

type UploadLocalFileToR2Req struct {
	SignUrl  string `json:"sign_url" validate:"required"`
	FilePath string `json:"file_path" validate:"required"`
}
