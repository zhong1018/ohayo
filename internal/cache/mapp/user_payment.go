package mapp

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"

	jsoniter "github.com/json-iterator/go"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/5/10 20:58

// UserPayment
// @Description:
type UserPayment struct {
	BaseCache
}

// NewUserPaymentCache
// @Description:
// @param rdb
// @return *CodeRisk
func NewUserPaymentCache(ctx context.Context) *UserPayment {
	return &UserPayment{BaseCache{ctx: ctx, rdb: global.Rds}}
}

func (up *UserPayment) getOrderSnKey(orderSn string) string {
	return fmt.Sprintf(`%sorder_sn_lock:%s`, global.RdsPrefix, orderSn)
}

func (up *UserPayment) SetOrderSnLock(orderSn string) bool {
	return up.rdb.SetNX(up.ctx, up.getOrderSnKey(orderSn), "1", time.Second*2).Val()
}

func (up *UserPayment) getTransactionHandleKey(payType int, lockObjId string) string {
	return fmt.Sprintf(`%stransaction_handle_lock:%d:%s`, global.RdsPrefix, payType, lockObjId)
}

func (up *UserPayment) setTransactionHandleLock(payType int, lockObjId string) bool {
	return up.rdb.SetNX(up.ctx, up.getTransactionHandleKey(payType, lockObjId), "1", time.Second*15).Val()
}

func (up *UserPayment) DelTransactionHandleLock(payType int, lockObjId string) {
	up.rdb.Del(up.ctx, up.getTransactionHandleKey(payType, lockObjId))
}

// GetTransactionHandleLock
// @Description: 获取交易处理锁
// @receiver up
// @param payType
// @param appId
// @param lockObjId
// @since 2024-07-23 14:10:46
func (up *UserPayment) GetTransactionHandleLock(payType int, lockObjId string) {
	// 强制等待拿到锁
	for {
		if lockRet := up.setTransactionHandleLock(payType, lockObjId); lockRet == true {
			break
		}

		// 等待一秒
		time.Sleep(time.Second)
	}
}

// AdjustRevenueRetryQueue
// @Description: Adjust收入重试队列
// @since 2025-05-26 11:56:37
type AdjustRevenueRetryQueue struct {
	TraceId        string  `json:"trace_id"`
	Adid           string  `json:"adid"`
	TransactionId  string  `json:"transaction_id"`
	Currency       string  `json:"currency"`
	Amount         float64 `json:"amount"`
	ThirdProductId string  `json:"third_product_id"`
	CreatedAtUnix  int64   `json:"created_at_unix"`
	AppPackageName string  `json:"app_package_name"`
	UserId         int     `json:"user_id"`
	RetryCount     int     `json:"retry_count"`
	UserIP         string  `json:"user_ip"`
	UserAgent      string  `json:"user_agent"`
}

func (up *UserPayment) getAdjustRevenueRetryQueueKey() string {
	return fmt.Sprintf(`%sadjust_revenue_retry_queue`, global.RdsPrefix)
}

// AdjustRevenueRetryQueuePush
// @Description: 写入Adjust收入重试队列
// @receiver up
// @param queueData
// @return error
// @since 2025-05-26 12:09:28
func (up *UserPayment) AdjustRevenueRetryQueuePush(queueData AdjustRevenueRetryQueue) error {

	queueJson, err := jsoniter.Marshal(queueData)
	if err != nil {
		return err
	}

	redisKey := up.getAdjustRevenueRetryQueueKey()
	// 写入队列
	err = up.rdb.RPush(context.Background(), redisKey, queueJson).Err()
	if err != nil {
		return err
	}

	// 设置过期时间2个月
	up.rdb.Expire(context.Background(), redisKey, time.Hour*24*60)

	return nil
}

// AdjustRevenueRetryQueuePop
// @Description: 读取Adjust收入重试队列
// @receiver up
// @return queueData
// @since 2025-05-26 12:09:34
func (up *UserPayment) AdjustRevenueRetryQueuePop() (queueData *AdjustRevenueRetryQueue) {

	// 读取队列
	dataByte, err := up.rdb.LPop(context.Background(), up.getAdjustRevenueRetryQueueKey()).Bytes()
	if err != nil {
		return nil
	}

	// 转化为结构体
	if err = jsoniter.Unmarshal(dataByte, &queueData); err != nil {
		return nil
	}

	return queueData
}

// AdjustRevenueRetryQueueLen
// @Description: 获取队列长度
// @receiver up
// @return int
// @since 2025-06-24 18:56:08
func (up *UserPayment) AdjustRevenueRetryQueueLen() int {

	queueLen := up.rdb.LLen(context.Background(), up.getAdjustRevenueRetryQueueKey()).Val()

	return int(queueLen)
}
