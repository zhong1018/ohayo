package service

import (
	"context"
	"errors"
	"regexp"

	"gorm.io/gorm"

	"ohayo/internal/common/consts"
	"ohayo/internal/common/global"
	"ohayo/internal/i18n"
	"ohayo/internal/model"
	"ohayo/pkg/tencent_email"
	"ohayo/pkg/wslogger"
)

// EmailVerificationService 邮件验证服务
type EmailVerificationService struct {
	BaseService
	verifyCodeManager *tencent_email.VerifyCodeManager
}

// NewEmailVerificationService 创建邮件验证服务实例
func NewEmailVerificationService(ctx context.Context, db *gorm.DB) *EmailVerificationService {
	return &EmailVerificationService{
		BaseService:       BaseService{db: db, ctx: ctx},
		verifyCodeManager: tencent_email.NewVerifyCodeManager(global.Rds, global.RdsPrefix),
	}
}

// LanguageTemplateConfig 语言相关的邮件模板配置
type LanguageTemplateConfig struct {
	LoginTemplateID  int64 `json:"login_template_id"`
	BindTemplateID   int64 `json:"bind_template_id"`
	UnbindTemplateID int64 `json:"unbind_template_id"`
}

// EmailTemplateConfig 邮件模板配置
type EmailTemplateConfig struct {
	CN LanguageTemplateConfig `json:"cn"`
	JP LanguageTemplateConfig `json:"jp"`
}

var templateConfig EmailTemplateConfig

// SetEmailTemplateConfig 设置邮件模板配置
func SetEmailTemplateConfig(cfg EmailTemplateConfig) {
	templateConfig = cfg
}

// CodeType 验证码类型
type CodeType string

const (
	CodeTypeLogin  CodeType = "login"  // 登录验证码
	CodeTypeBind   CodeType = "bind"   // 邮箱绑定验证码
	CodeTypeUnbind CodeType = "unbind" // 邮箱解绑验证码
)

// SendVerifyCodeForLogin 发送登录验证码
func (s *EmailVerificationService) SendVerifyCodeForLogin(email string, language int) error {
	if email == "" {
		return errors.New("邮箱不能为空")
	}

	// 验证邮箱格式
	if err := validateEmail(email); err != nil {
		return err
	}

	// 生成验证码
	code := tencent_email.GenerateVerifyCode()

	// 存储验证码到Redis
	if err := s.verifyCodeManager.StoreVerifyCode(s.ctx, email, code, string(CodeTypeLogin)); err != nil {
		wslogger.Errorf("存储登录验证码失败: %v", err)
		return errors.New("发送验证码失败，请稍后重试")
	}

	// 发送邮件
	if err := s.sendEmailWithTemplate(email, code, CodeTypeLogin, language); err != nil {
		wslogger.Errorf("发送登录验证码邮件失败: %v", err)
		// 清理已存储的验证码
		_ = s.verifyCodeManager.DeleteVerifyCode(s.ctx, email, string(CodeTypeLogin))
		return errors.New("发送验证码失败，请稍后重试")
	}

	return nil
}

// SendVerifyCodeForBind 发送邮箱绑定验证码
func (s *EmailVerificationService) SendVerifyCodeForBind(email string, language int) error {
	// 绑定时邮箱必须未被绑定
	return s.sendVerifyCode(email, language, CodeTypeBind, false)
}

// VerifyCodeForLogin 验证登录验证码
func (s *EmailVerificationService) VerifyCodeForLogin(email, code string) error {
	return s.verifyCodeManager.VerifyCode(s.ctx, email, code, string(CodeTypeLogin))
}

// VerifyCodeForBind 验证邮箱绑定验证码
func (s *EmailVerificationService) VerifyCodeForBind(email, code string) error {
	return s.verifyCodeManager.VerifyCode(s.ctx, email, code, string(CodeTypeBind))
}

// SendVerifyCodeForUnbind 发送邮箱解绑验证码
func (s *EmailVerificationService) SendVerifyCodeForUnbind(email string, language int) error {
	// 解绑时邮箱必须已被绑定
	return s.sendVerifyCode(email, language, CodeTypeUnbind, true)
}

// VerifyCodeForUnbind 验证邮箱解绑验证码
func (s *EmailVerificationService) VerifyCodeForUnbind(email, code string) error {
	return s.verifyCodeManager.VerifyCode(s.ctx, email, code, string(CodeTypeUnbind))
}

// sendVerifyCode 通用验证码发送方法
// requireBound: true 表示邮箱必须已绑定（用于解绑），false 表示邮箱必须未绑定（用于绑定）
func (s *EmailVerificationService) sendVerifyCode(email string, language int, codeType CodeType, requireBound bool) error {
	if email == "" {
		return errors.New("邮箱不能为空")
	}

	// 验证邮箱格式
	if err := validateEmail(email); err != nil {
		return err
	}

	// 检查邮箱绑定状态
	exists, err := s.isEmailBound(email)
	if err != nil {
		wslogger.Errorf("检查邮箱绑定状态失败: %v", err)
		return errors.New("系统错误，请稍后重试")
	}

	// 根据 requireBound 判断邮箱状态是否符合要求
	if requireBound && !exists {
		return errors.New("该邮箱未被绑定")
	}
	if !requireBound && exists {
		return errors.New("该邮箱已有绑定账号")
	}

	// 生成验证码
	code := tencent_email.GenerateVerifyCode()

	// 存储验证码到Redis
	if err := s.verifyCodeManager.StoreVerifyCode(s.ctx, email, code, string(codeType)); err != nil {
		wslogger.Errorf("存储验证码失败: %v", err)
		return errors.New("发送验证码失败，请稍后重试")
	}

	// 发送邮件
	if err := s.sendEmailWithTemplate(email, code, codeType, language); err != nil {
		wslogger.Errorf("发送验证码邮件失败: %v", err)
		// 清理已存储的验证码
		_ = s.verifyCodeManager.DeleteVerifyCode(s.ctx, email, string(codeType))
		return errors.New("发送验证码失败，请稍后重试")
	}

	return nil
}

// sendEmailWithTemplate 发送邮件（使用模板）
func (s *EmailVerificationService) sendEmailWithTemplate(email, code string, codeType CodeType, language int) error {
	if global.EmailClient == nil {
		return errors.New("邮件客户端未初始化")
	}

	templateID := getTemplateID(codeType, language)
	if templateID == 0 {
		return errors.New("邮件模板配置错误")
	}

	// 获取邮件主题（使用 i18n）
	var subjectKey string
	switch codeType {
	case CodeTypeLogin:
		subjectKey = "邮件主题_登录验证"
	case CodeTypeBind:
		subjectKey = "邮件主题_绑定验证"
	case CodeTypeUnbind:
		subjectKey = "邮件主题_解绑验证"
	default:
		subjectKey = "邮件主题_登录验证"
	}
	subject := i18n.I18nConvert(language, subjectKey)

	template := tencent_email.EmailTemplate{
		Subject:    subject,
		TemplateID: templateID,
		Recipients: []string{email},
		VerifyCode: code,
	}

	return global.EmailClient.SendEmail(s.ctx, template)
}

// isEmailBound 检查邮箱是否已绑定
func (s *EmailVerificationService) isEmailBound(email string) (bool, error) {
	var loginWay model.UserLoginWay
	err := s.db.Where("login_type = ? AND login_name = ?", model.LoginTypeEmail, email).First(&loginWay).Error
	if err == nil {
		return true, nil // 邮箱已绑定
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil // 邮箱未绑定
	}
	return false, err // 数据库错误
}

// getTemplateID 获取模板ID
func getTemplateID(codeType CodeType, language int) int64 {
	var langConfig LanguageTemplateConfig

	switch language {
	case consts.I18nLanguageJaJp:
		langConfig = templateConfig.JP
	default:
		langConfig = templateConfig.CN
	}

	switch codeType {
	case CodeTypeLogin:
		return langConfig.LoginTemplateID
	case CodeTypeBind:
		return langConfig.BindTemplateID
	case CodeTypeUnbind:
		return langConfig.UnbindTemplateID
	}
	return 0
}

// validateEmail 验证邮箱格式
func validateEmail(email string) error {
	if len(email) == 0 {
		return errors.New("邮箱不能为空")
	}
	// 使用正则表达式进行验证
	const emailRegex = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(emailRegex)
	if !re.MatchString(email) {
		return errors.New("邮箱格式错误")
	}
	return nil
}
