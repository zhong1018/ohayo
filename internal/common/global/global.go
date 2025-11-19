package global

import (
	"ohayo/pkg/redis"
	"ohayo/pkg/tencent_email"

	rd "github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	DB           *gorm.DB
	RdsPrefix    string
	Rds          *rd.Client
	RdsMap       *redis.Redis
	Env          string
	EmailClient  *tencent_email.EmailClient
)
