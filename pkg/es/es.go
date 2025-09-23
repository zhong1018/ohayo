package es

import (
	"context"
	"errors"
	"time"
	
	"github.com/olivere/elastic/v6"
)

type Es struct {
	dbs []*es
	dbm map[string]*es
}

// GetDbByDbAlias 获取指定db
func (m *Es) GetDbByDbAlias(dbAlias string) *es {
	// if db, ok := m.dbm[dbAlias]; ok {
	//	return db, nil
	// }
	// return nil, errors.New("es dbname not found")
	return m.dbm[dbAlias]
}

// GetDbAlias 获取指定db
func (m *Es) GetDbAlias(dbAlias string) (*es, error) {
	if db, ok := m.dbm[dbAlias]; ok {
		return db, nil
	}
	return nil, errors.New("es dbname not found")
	// return m.dbm[dbAlias]
}

// GetDb 获取单个db
func (m *Es) GetDb() (*es, error) {
	if len(m.dbs) == 1 {
		return m.dbs[0], nil
	}
	return nil, errors.New("es dbname not found")
}

func (m *Es) addDb(db *es) {
	m.dbm[db.conf.DbAlias] = db
	m.dbs = append(m.dbs, db)
}

type es struct {
	conf Config
	db   *elastic.Client
}

func (n *es) Scroll(ctx context.Context, index string, query elastic.Query, sortKey string, asc bool, size int, scrollId string) (*elastic.SearchHits, string, error) {
	
	q := n.db.Scroll(index).Query(query)
	if len(sortKey) != 0 {
		q = q.Sort(sortKey, asc)
	}
	if size != 0 {
		q = q.Size(size)
	}
	q = q.ScrollId(scrollId)
	
	do, err := q.Do(ctx)
	if err != nil {
		return nil, "", err
	}
	
	return do.Hits, do.ScrollId, nil
}

func (n *es) Count(ctx context.Context, index string, query elastic.Query) (count int64, err error) {
	
	q := n.db.Count(index).Query(query)
	
	count, err = q.Do(ctx)
	if err != nil {
		return 0, err
	}
	
	return count, nil
}

func (n *es) Search(ctx context.Context, index string, query elastic.Query, sortKey string, asc bool, size int, page int) (hit *elastic.SearchHits, err error) {
	
	q := n.db.Search(index).Query(query)
	
	if len(sortKey) != 0 {
		q = q.Sort(sortKey, asc)
	}
	if size != 0 {
		q = q.Size(size)
	}
	
	do, err := q.Do(ctx)
	if err != nil {
		return nil, err
	}
	
	return do.Hits, nil
}

func (r *es) GetConfig() Config {
	return r.conf
}

// 编码前期 开放
func (r *es) Db() *elastic.Client {
	return r.db
}

// NewEs 获取es
func NewEs(cons ...Config) (*Es, error) {
	if len(cons) <= 0 {
		return nil, errors.New("config not found")
	}
	
	m := &Es{
		dbs: make([]*es, 0, len(cons)),
		dbm: make(map[string]*es),
	}
	
	for _, conf := range cons {
		if conf.DbAlias == "" {
			return nil, errors.New("es dbname not found")
		}
		r := &es{}
		r.conf = conf
		client, err := elastic.NewClient(
			elastic.SetBasicAuth(conf.Username, conf.Password),
			elastic.SetURL(conf.URL),
			elastic.SetSniff(conf.DisSniff),
			elastic.SetHealthcheckInterval(30*time.Second),
		
		)
		if err != nil {
			return nil, err
		}
		m.addDb(r)
		r.db = client
		
	}
	return m, nil
}
