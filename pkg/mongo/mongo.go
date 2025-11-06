package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MyMongo struct {
	db *mongo.Database
}

var ErrNoDocuments = mongo.ErrNoDocuments

// Config 定义 MongoDB 配置
type Config struct {
	URI         string        `json:"uri" yaml:"uri" mapstructure:"uri"`
	Database    string        `json:"database" yaml:"database" mapstructure:"database"`
	MinPoolSize uint64        `json:"min_pool_size" yaml:"min_pool_size" mapstructure:"min_pool_size"`
	MaxPoolSize uint64        `json:"max_pool_size" yaml:"max_pool_size" mapstructure:"max_pool_size"`
	ConnTimeout time.Duration `json:"conn_timeout" yaml:"conn_timeout" mapstructure:"conn_timeout"`
	IsDev       bool          `json:"is_dev" yaml:"is_dev" mapstructure:"is_dev"`
}

// NewMyMongo 创建 MongoDB 客户端
func NewMyMongo(config Config) (*MyMongo, error) {
	clientOptions := options.Client().ApplyURI(config.URI)
	// 配置连接池参数
	if config.MinPoolSize > 0 {
		clientOptions.SetMinPoolSize(config.MinPoolSize)
	}
	if config.MaxPoolSize > 0 {
		clientOptions.SetMaxPoolSize(config.MaxPoolSize)
	}
	if config.ConnTimeout > 0 {
		clientOptions.SetConnectTimeout(config.ConnTimeout * time.Second)
	}

	// 添加命令监控，输出MongoDB执行语句到控制台
	if config.IsDev {
		cmdMonitor := &event.CommandMonitor{
			Started: func(ctx context.Context, evt *event.CommandStartedEvent) {
				fmt.Printf("MongoDB 执行: %v\n", evt.Command)
			},
			Succeeded: func(ctx context.Context, evt *event.CommandSucceededEvent) {
				fmt.Printf("MongoDB 执行成功: %v (耗时: %v)\n", evt.CommandName, evt.Duration)
			},
			Failed: func(ctx context.Context, evt *event.CommandFailedEvent) {
				fmt.Printf("MongoDB 执行失败: %v (耗时: %v): %v\n", evt.CommandName, evt.Duration, evt.Failure)
			},
		}
		clientOptions.SetMonitor(cmdMonitor)
	}

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	// 获取指定数据库
	if config.Database == "" {
		return nil, fmt.Errorf("database name must be specified in config")
	}
	return &MyMongo{
		db: client.Database(config.Database),
	}, nil
}

func (c *MyMongo) GetDB() *mongo.Database {
	return c.db
}

// WithTransaction
// @Description: 开启事务
// @receiver c
// @param ctx
// @param fn
// @return error
// @since 2025-04-29 15:19:45
func (c *MyMongo) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// return fn(ctx)
	session, err := c.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	// 开启事务
	err = mongo.WithSession(ctx, session, func(ctx context.Context) error {
		// 开启事务的时候需要将readPreference设置为primary，否则会报错
		if err = session.StartTransaction(options.Transaction().SetReadPreference(readpref.Primary())); err != nil {
			return err
		}

		// 执行事务逻辑
		if err = fn(ctx); err != nil {
			// 回滚事务
			if abortErr := session.AbortTransaction(ctx); abortErr != nil {
				return fmt.Errorf("abort transaction failed: %v, original error: %v", abortErr, err)
			}
			return err
		}

		// 提交事务
		if commitErr := session.CommitTransaction(ctx); commitErr != nil {
			return fmt.Errorf("commit transaction failed: %v", commitErr)
		}
		return nil
	})

	return err
}

// InsertOne 插入单个文档
func (c *MyMongo) InsertOne(ctx context.Context, name string, document interface{}) (interface{}, error) {
	result, err := c.db.Collection(name).InsertOne(ctx, document)
	if err != nil {
		return 0, fmt.Errorf("插入文档失败: %w", err)
	}

	return result.InsertedID, nil
}

// InsertMany 批量插入文档
func (c *MyMongo) InsertMany(ctx context.Context, name string, documents []interface{}) ([]interface{}, error) {
	result, err := c.db.Collection(name).InsertMany(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("批量插入文档失败: %w", err)
	}

	var ids []interface{}
	for _, id := range result.InsertedIDs {
		ids = append(ids, id)
	}

	return ids, nil
}

// BulkWrite 批量写文档
func (c *MyMongo) BulkWrite(ctx context.Context, name string, models []mongo.WriteModel) error {
	_, err := c.db.Collection(name).BulkWrite(ctx, models)
	if err != nil {
		return fmt.Errorf("批量写文档失败: %w", err)
	}

	return nil
}

// FindOneAndUpdate 更新后查询单个文档
func (c *MyMongo) FindOneAfterUpdate(ctx context.Context, name string, filter interface{}, updateData interface{}, result interface{}) error {
	err := c.db.Collection(name).FindOneAndUpdate(ctx, filter, updateData, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return mongo.ErrNoDocuments
		}
		return fmt.Errorf("更新查询文档失败: %w", err)
	}
	return nil
}

// FindOne 查询单个文档
func (c *MyMongo) FindOne(ctx context.Context, name string, filter interface{}, result interface{}) error {
	err := c.db.Collection(name).FindOne(ctx, filter).Decode(result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return mongo.ErrNoDocuments
		}
		return fmt.Errorf("查询文档失败: %w", err)
	}
	return nil
}

// FindOneWithOpts 查询单个文档带选项
func (c *MyMongo) FindOneWithOpts(ctx context.Context, name string, filter interface{}, result interface{}, opts ...*options.FindOneOptions) error {
	// 创建新的选项对象
	findOpts := options.FindOne()
	// 如果提供了选项，则应用第一个选项（因为FindOne只接受一个选项对象）
	if len(opts) > 0 && opts[0] != nil {
		// 复制选项属性（这里需要根据具体使用的属性来设置）
		if opts[0].Projection != nil {
			findOpts.SetProjection(opts[0].Projection)
		}
		if opts[0].Skip != nil {
			findOpts.SetSkip(*opts[0].Skip)
		}
		if opts[0].Sort != nil {
			findOpts.SetSort(opts[0].Sort)
		}
		// 可能还需要复制其他属性...
	}

	err := c.db.Collection(name).FindOne(ctx, filter, findOpts).Decode(result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return mongo.ErrNoDocuments
		}
		return fmt.Errorf("查询文档失败: %w", err)
	}
	return nil
}

// FindByID 根据ID查询文档
func (c *MyMongo) FindByID(ctx context.Context, name string, id string, result interface{}) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("无效的ObjectID: %w", err)
	}

	filter := bson.M{"_id": objectID}
	return c.db.Collection(name).FindOne(ctx, filter).Decode(result)
}

// FindMany 查询多个文档
func (c *MyMongo) FindMany(ctx context.Context, name string, filter interface{}, results interface{}) error {
	cursor, err := c.db.Collection(name).Find(ctx, filter)
	if err != nil {
		return fmt.Errorf("查询文档失败: %w", err)
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, results); err != nil {
		return fmt.Errorf("解析查询结果失败: %w", err)
	}

	return nil
}

// FindManyWithOpts 查询多个文档带选项
func (c *MyMongo) FindManyWithOpts(ctx context.Context, name string, filter interface{}, results interface{}, opts ...*options.FindOptionsBuilder) error {
	// 创建新的选项对象
	findOpts := options.Find()
	// 如果提供了选项，则应用第一个选项（因为FindOne只接受一个选项对象）
	if len(opts) > 0 && opts[0] != nil {
		findOpts = opts[0]
	}

	cursor, err := c.db.Collection(name).Find(ctx, filter, findOpts)
	if err != nil {
		return fmt.Errorf("查询文档失败: %w", err)
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, results); err != nil {
		return fmt.Errorf("解析查询结果失败: %w", err)
	}

	return nil
}

// CountDocuments 计数文档
func (c *MyMongo) CountDocuments(ctx context.Context, name string, filter interface{}) (int64, error) {
	count, err := c.db.Collection(name).CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("计数文档失败: %w", err)
	}
	return count, nil
}

// UpdateByID 根据ID更新文档
func (c *MyMongo) UpdateByID(ctx context.Context, name string, id string, update interface{}) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("无效的ObjectID: %w", err)
	}

	_, err = c.db.Collection(name).UpdateByID(ctx, objectID, update)
	if err != nil {
		return fmt.Errorf("更新文档失败: %w", err)
	}
	return nil
}

// UpdateOne 更新单个文档
func (c *MyMongo) UpdateOne(ctx context.Context, name string, filter interface{}, update interface{}) (int64, error) {

	// 将 update 转换为 bson.M 类型（前提是传入的是 bson.M 或 bson.D）
	updateMap, ok := update.(bson.M)
	if !ok {
		return 0, fmt.Errorf("update 参数必须是 bson.M 类型")
	}

	// 若存在 $set，追加 updated_at；否则创建 $set
	setMap, hasSet := updateMap["$set"].(bson.M)
	if !hasSet {
		setMap = bson.M{}
	}

	if _, found := setMap["UpdateAt"]; !found {
		// 统一加上 update_at 字段（当前时间戳）
		setMap["UpdateAt"] = time.Now().Unix()
		updateMap["$set"] = setMap
	}

	result, err := c.db.Collection(name).UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("更新文档失败: %w", err)
	}
	return result.ModifiedCount, nil
}

// UpdateMany 更新多个文档
func (c *MyMongo) UpdateMany(ctx context.Context, name string, filter interface{}, update interface{}) (int64, error) {

	// 将 update 转换为 bson.M 类型（前提是传入的是 bson.M 或 bson.D）
	updateMap, ok := update.(bson.M)
	if !ok {
		return 0, fmt.Errorf("update 参数必须是 bson.M 类型")
	}

	// 若存在 $set，追加 updated_at；否则创建 $set
	setMap, hasSet := updateMap["$set"].(bson.M)
	if !hasSet {
		setMap = bson.M{}
	}

	if _, found := setMap["UpdateAt"]; !found {
		// 统一加上 update_at 字段（当前时间戳）
		setMap["UpdateAt"] = time.Now().Unix()
		updateMap["$set"] = setMap
	}

	result, err := c.db.Collection(name).UpdateMany(ctx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("批量更新文档失败: %w", err)
	}
	return result.ModifiedCount, nil
}

// DeleteOne 删除单个文档
func (c *MyMongo) DeleteOne(ctx context.Context, name string, filter interface{}) (int64, error) {
	result, err := c.db.Collection(name).DeleteOne(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("删除文档失败: %w", err)
	}
	return result.DeletedCount, nil
}

// DeleteByID 根据ID删除文档
func (c *MyMongo) DeleteByID(ctx context.Context, name string, id int) error {
	_, err := c.db.Collection(name).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("删除文档失败: %w", err)
	}
	return nil
}

// DeleteMany 删除多个文档
func (c *MyMongo) DeleteMany(ctx context.Context, name string, filter interface{}) (int64, error) {
	result, err := c.db.Collection(name).DeleteMany(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("批量删除文档失败: %w", err)
	}
	return result.DeletedCount, nil
}

// Aggregate 聚合查询
func (c *MyMongo) Aggregate(ctx context.Context, name string, pipeline interface{}, results interface{}) error {
	cursor, err := c.db.Collection(name).Aggregate(ctx, pipeline)
	if err != nil {
		return fmt.Errorf("聚合查询失败: %w", err)
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, results); err != nil {
		return fmt.Errorf("解析聚合结果失败: %w", err)
	}

	return nil
}
