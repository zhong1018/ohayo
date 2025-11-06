package orm

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"ohayo/pkg/wslogger"

	gookitConf "github.com/gookit/config/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// Orm 数据库Map
var Orm map[string]*gorm.DB
var ormLock sync.Mutex

// Config
// @Description:
type Config struct {
	User     string `json:"user" yaml:"user" mapstructure:"user"`
	Password string `json:"password" yaml:"password" mapstructure:"password" `
	Addr     string `json:"addr" yaml:"addr" mapstructure:"addr" `
	Database string `json:"database" yaml:"database" mapstructure:"database"`
	MaxIdle  int    `json:"max_idle" yaml:"max_idle" mapstructure:"max_idle"`
	MaxOpen  int    `json:"max_open" yaml:"max_open" mapstructure:"max_open"`
	IsDev    bool   `json:"is_dev" yaml:"is_dev" mapstructure:"is_dev"`
}

// NewOrm 根据数据库配置获取db
func NewOrm(name string, cfg Config) (*gorm.DB, error) {
	ormLock.Lock()
	defer ormLock.Unlock()
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4", cfg.User, cfg.Password, cfg.Addr, cfg.Database)

	mysqlConfig := mysql.Config{
		DSN:                       dsn,
		DefaultStringSize:         191,   // string 类型字段的默认长度
		DisableDatetimePrecision:  true,  // 禁用 datetime 精度，MySQL 5.6 之前的数据库不支持
		DontSupportRenameIndex:    true,  // 重命名索引时采用删除并新建的方式，MySQL 5.7 之前的数据库和 MariaDB 不支持重命名索引
		DontSupportRenameColumn:   true,  // 用 `change` 重命名列，MySQL 8 之前的数据库和 MariaDB 不支持重命名列
		SkipInitializeWithVersion: false, // 根据版本自动配置
	}

	gormConfig := gormLogConfig(cfg.IsDev)

	db, err := gorm.Open(mysql.New(mysqlConfig), gormConfig)
	if err != nil {
		return db, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return db, err
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdle)
	sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	sqlDB.SetConnMaxLifetime(time.Minute * 1)

	go func() {
		for {
			if err = sqlDB.Ping(); err != nil {
				fmt.Println(err.Error())
			}
			time.Sleep(time.Minute * 2)

		}
	}()
	if Orm == nil {
		Orm = map[string]*gorm.DB{}
	}

	withoutOmit(db)
	Orm[name] = db

	return db, err
}

// gormLogConfig 根据配置决定是否开启日志
func gormLogConfig(mod bool) *gorm.Config {

	if mod {

		// newLogger := logger.New(
		// 	log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		// 	logger.Config{
		// 		SlowThreshold:             time.Second,
		// 		Colorful:                  true,
		// 		LogLevel:                  logger.Info,
		// 		IgnoreRecordNotFoundError: true,
		// 	},
		// )
		newLogger := &CustomLogger{logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold:             time.Second,
				Colorful:                  true,
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
			},
		)}
		return &gorm.Config{
			Logger:                                   newLogger,
			DisableForeignKeyConstraintWhenMigrating: true,
			SkipDefaultTransaction:                   true,
		}
	} else {
		zapLog, _, err := wslogger.NewZapLogger(wslogger.Config{
			Level:    "warn",
			Store:    "./logs/" + gookitConf.String(`app.name`),
			FileName: "gorm.log",
			MaxSize:  10,
			MaxAge:   15,
			Compress: false,
			Encoding: "json",
		}, `gorm`)
		_, _ = zapLog, err
		newLogger := wslogger.New(zapLog)

		return &gorm.Config{
			Logger:                                   newLogger,
			DisableForeignKeyConstraintWhenMigrating: true,
			SkipDefaultTransaction:                   true,
			PrepareStmt:                              true,
		}
	}
}

// withoutOmit
// @Description: 忽略任何关联关系的增删改
// @param DB
func withoutOmit(DB *gorm.DB) {
	_ = DB.Callback().Update().Before(`gorm:before_update`).Register("gorm:omit_update", func(scope *gorm.DB) {
		scope.Omit(clause.Associations)
	})

	_ = DB.Callback().Create().Before(`gorm:before_create`).Register("gorm:omit_create", func(scope *gorm.DB) {
		scope.Omit(clause.Associations)
	})

	_ = DB.Callback().Delete().Before(`gorm:before_delete`).Register(`gorm:omit_delete`, func(scope *gorm.DB) {
		scope.Omit(clause.Associations)
	})
}

// HandleDBError
// @Description: 处理错误
// @param db
// @param fn
// @since 2024-06-21 13:54:52
func HandleDBError(db *gorm.DB, fn func(*gorm.DB)) {
	// 注册钩子处理错误
	_ = db.Callback().Create().After("gorm:create").Register("handle_error:create", fn)
	_ = db.Callback().Update().After("gorm:update").Register("handle_error:update", fn)
	_ = db.Callback().Delete().After("gorm:delete").Register("handle_error:delete", fn)
	_ = db.Callback().Query().After("gorm:query").Register("handle_error:query", fn)
	_ = db.Callback().Raw().After("gorm:raw").Register("handle_error:raw", fn)
	_ = db.Callback().Row().After("gorm:row").Register("handle_error:row", fn)
}
