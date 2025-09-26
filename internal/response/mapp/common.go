package mapp

type UploadPresignedUrlResponse struct {
	PreSignedUrl string `json:"pre_signed_url" validate:"required"`
	EndpointUrl  string `json:"endpoint_url" validate:"required"`
}
