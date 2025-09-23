package redis

import (
	"context"
	
	rd "github.com/go-redis/redis/v8"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2023/3/6
**/

// KeyHook
// @Description:
// @since 2023-03-06 14:51:49
type KeyHook struct{}

// BeforeProcess
// @Description:
// @receiver KeyHook
// @param ctx
// @param cmd
// @since 2023-03-06 15:00:12
func (KeyHook) BeforeProcess(ctx context.Context, cmd rd.Cmder) (context.Context, error) {
	return ctx, nil
}

// AfterProcess
// @Description:
// @receiver KeyHook
// @param ctx
// @param cmd
// @return error
// @since 2023-03-06 15:09:47
func (KeyHook) AfterProcess(ctx context.Context, cmd rd.Cmder) error {
	return nil
}

// BeforeProcessPipeline
// @Description:
// @receiver KeyHook
// @param ctx
// @param cmds
// @return context.Context
// @return error
// @since 2023-03-06 15:09:50
func (KeyHook) BeforeProcessPipeline(ctx context.Context, cmds []rd.Cmder) (context.Context, error) {
	return ctx, nil
}

// AfterProcessPipeline
// @Description:
// @receiver KeyHook
// @param ctx
// @param cmds
// @return error
// @since 2023-03-06 15:09:52
func (KeyHook) AfterProcessPipeline(ctx context.Context, cmds []rd.Cmder) error {
	return nil
}
