package tencent_email

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	ses "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ses/v20201002"
)

// EmailClient 腾讯邮件客户端
type EmailClient struct {
	client      *ses.Client
	senderEmail string
	senderName  string
}

// NewEmailClient 创建邮件客户端
func NewEmailClient(secretID, secretKey, senderEmail, senderName string) (*EmailClient, error) {
	credential := common.NewCredential(secretID, secretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "ses.tencentcloudapi.com"

	client, err := ses.NewClient(credential, "ap-hongkong", cpf)
	if err != nil {
		return nil, fmt.Errorf("创建腾讯邮件客户端失败: %w", err)
	}

	return &EmailClient{
		client:      client,
		senderEmail: senderEmail,
		senderName:  senderName,
	}, nil
}

// EmailTemplate 邮件模板参数
type EmailTemplate struct {
	Subject    string   // 邮件主题
	TemplateID int64    // 腾讯云模板ID
	Recipients []string // 收件人邮箱列表
	VerifyCode string   // 验证码
}

// SendEmail 发送邮件
func (ec *EmailClient) SendEmail(ctx context.Context, template EmailTemplate) error {

	request := ses.NewSendEmailRequest()
	request.Subject = common.StringPtr(template.Subject)
	request.FromEmailAddress = common.StringPtr(fmt.Sprintf("%s <%s>", ec.senderName, ec.senderEmail))
	request.Destination = common.StringPtrs(template.Recipients)
	request.Template = &ses.Template{
		TemplateID:   common.Uint64Ptr(uint64(template.TemplateID)),
		TemplateData: common.StringPtr(marshalTemplateArg(template.VerifyCode)),
	}

	_, err := ec.client.SendEmail(request)
	if err != nil {
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	return nil
}

// marshalTemplateArg converts string to JSON format required by Tencent Cloud SES
// TemplateData should be a JSON object with key-value pairs, e.g., {"code":"123456"}
func marshalTemplateArg(code string) string {
	templateData := map[string]interface{}{
		"code": code,
	}
	data, _ := json.Marshal(templateData)
	return string(data)
}
