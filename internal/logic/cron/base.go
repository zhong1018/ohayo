package cron

import (
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"
	"fmt"
	"sync"
	"time"
)

var cronConcurrencyLockMap = sync.Map{}

// GetCronConcurrencyLock
//
//	@Description: 获取并发锁
//	@param key
//	@param val
//	@return bool
//	@since 2024-11-06 14:15:04
func GetCronConcurrencyLock(key string, val int) bool {
	// 若key不存在，则存入key和value，返回 false 和输入 的value
	// 若key已存在，则返回true和key对应的value，不会修改原来的value
	_, loaded := cronConcurrencyLockMap.LoadOrStore(key, val)
	return loaded
}

// DelCronConcurrencyLock
//
//	@Description: 删除并发锁
//	@param key
//	@since 2024-11-06 14:15:10
func DelCronConcurrencyLock(key string) {
	cronConcurrencyLockMap.Delete(key)
}

func RunWithAutoLock(lockKey string, fn func() error) error {
	return RunWithAutoLockWithTimeout(lockKey, 5, fn)
}

func RunWithAutoLockWithTimeout(lockKey string, timeout int, fn func() error) error {
	if GetCronConcurrencyLock(lockKey, 1) {
		return fmt.Errorf("lockKey: %s, 任务已存在", lockKey)
	}
	defer DelCronConcurrencyLock(lockKey)

	// 记录开始时间
	startTime := time.Now()
	wslogger.Debugf("任务[%s]开始执行", lockKey)

	// 执行函数并捕获错误
	err := fn()

	// 计算并打印耗时
	duration := time.Since(startTime)
	// 超时飞书报警逻辑 (5秒阈值)
	var timeoutThreshold = time.Duration(timeout) * time.Second
	if duration > timeoutThreshold {
		alertMsg := fmt.Sprintf(
			"任务超时报警 [%s]\n"+
				"耗时: %v (超过阈值 %v)\n"+
				"状态: %s\n"+
				"错误: %v",
			lockKey,
			duration.Round(time.Millisecond), // 精确到毫秒
			timeoutThreshold,
			utils.IfCond(err == nil, "成功", "失败"),
			err,
		)
		feishu_msg.SendMsg(alertMsg)
	}

	if err != nil {
		wslogger.Errorf("任务[%s]执行失败，耗时: %v，错误: %v", lockKey, duration, err)
	} else {
		wslogger.Debugf("任务[%s]执行成功，耗时: %v", lockKey, duration)
	}

	return err
}
