package mapp

type UploadPresignedUrlRequest struct {
	FileExt     string `json:"file_ext" validate:"required"`
	UploadScene int    `json:"upload_scene" validate:"required"`
}
