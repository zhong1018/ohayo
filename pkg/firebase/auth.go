package firebase

import (
	"context"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	jsoniter "github.com/json-iterator/go"
	"google.golang.org/api/option"
)

// IdentUser
// @Description:
type IdentUser struct {
	ctx        context.Context
	conf       *Config
	authClient *auth.Client
}

// Auth
// @Description:
// @receiver f
// @return *identUser
// @return error
func (f *FbClient) Auth() (*IdentUser, error) {
	ident := &IdentUser{
		ctx:  f.Context(),
		conf: f.GetConfig(),
	}

	config, _ := jsoniter.Marshal(ident.conf)
	appClient, err := firebase.NewApp(ident.ctx, nil, option.WithCredentialsJSON(config))
	if err != nil {
		return nil, err
	}

	ident.authClient, err = appClient.Auth(ident.ctx)
	if err != nil {
		return nil, err
	}

	return ident, nil
}

// FindUserBytoken
// @Description:
// @receiver a
// @param uid
// @return *auth.UserRecord
// @since 2023-03-06 13:58:59
func (a *IdentUser) FindUserByUid(uid string) (*auth.UserRecord, error) {
	userRecord, err := a.authClient.GetUser(a.ctx, uid)
	if err != nil {
		return nil, err
	}

	return userRecord, nil
}

// FindUserByEmail
// @Description:
// @receiver a
// @param email
// @return *auth.UserRecord
// @return error
func (a *IdentUser) FindUserByEmail(email string) *auth.UserRecord {
	userRecord, err := a.authClient.GetUserByEmail(a.ctx, email)
	if err != nil {
		return nil
	}

	return userRecord
}

// CreateFireBaseUser
// @Description:
// @receiver a
// @param email
// @param password
// @return *auth.UserRecord
// @return error
func (a *IdentUser) CreateFireBaseUser(email, password string) (*auth.UserRecord, error) {
	return a.authClient.CreateUser(a.ctx, new(auth.UserToCreate).Email(email).Password(password))
}

// GetUidByToken
// @Description: 通过Token获取UID
// @receiver a
// @param token
// @return *auth.Token
// @since 2024-06-20 10:11:39
func (a *IdentUser) GetUidByToken(token string) (*auth.Token, error) {

	tokenInfo, err := a.authClient.VerifyIDToken(a.ctx, token)
	if err != nil {
		return nil, err
	}

	return tokenInfo, nil
}
