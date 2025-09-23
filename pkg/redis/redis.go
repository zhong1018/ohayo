package redis

import (
	"context"
	"errors"
	
	rd "github.com/go-redis/redis/v8"
)

type Redis struct {
	dbm map[string]*rd.Client
}

func (m *Redis) GetAlias(DbAlias string) *rd.Client {
	return m.dbm[DbAlias]
}

func (m *Redis) addDb(db *redis) {
	m.dbm[db.conf.DbAlias] = db.db
}

type redis struct {
	conf Config
	db   *rd.Client
}

func (r *redis) GetConfig() Config {
	return r.conf
}

func NewRedisList(cons ...Config) (*Redis, error) {
	if len(cons) <= 0 {
		return nil, errors.New("config not found")
	}
	m := &Redis{
		dbm: make(map[string]*rd.Client),
	}
	
	for _, conf := range cons {
		if conf.DbAlias == "" {
			return nil, errors.New("redis dbname not found")
		}
		client := rd.NewClient(&rd.Options{
			Addr:         conf.Addr,
			Password:     conf.Password, // no password set
			DB:           conf.DB,       // use default DB
			MinIdleConns: conf.MinIdleConns,
			MaxRetries:   3,
		})
		if _, err := client.Ping(context.Background()).Result(); err != nil {
			return nil, err
		}
		
		m.addDb(&redis{
			conf: conf,
			db:   client,
		})
	}
	
	return m, nil
}
