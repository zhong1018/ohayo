package user_profile

import (
	"context"

	"gorm.io/gorm"

	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/pkg/aws"
)

// CommonLogic
// @Description:
// @since 2025-05-06 10:24:59
type CommonLogic struct {
	BaseLogic
}

// NewCommonLogic
// @Description: 创建 CommonLogic
// @param ctx
// @param db
// @return *CommonLogic
// @since 2025-05-06 10:24:50
func NewCommonLogic(ctx context.Context, db *gorm.DB) *CommonLogic {
	return &CommonLogic{BaseLogic{ctx: ctx, db: db}}
}

func (l *CommonLogic) UploadPresignedUrl(req request.UploadPresignedUrlRequest) *response.UploadPresignedUrlResponse {
	preSignedUrl, endpointUrl, err := aws.GetR2Instance().UploadPresignedUrl(req.FileExt, req.UploadScene)
	if err != nil {
		l.AddError(err)
		return nil
	}
	return &response.UploadPresignedUrlResponse{
		PreSignedUrl: preSignedUrl,
		EndpointUrl:  endpointUrl,
	}
}
