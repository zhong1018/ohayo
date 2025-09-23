package docker

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

// Exec
//
//	@Description: 在 docker 里执行命令
//	@param cmd
//	@return error
//	@since 2024-08-22 14:22:03
func Exec(containerId string, cmd []string) (*bytes.Buffer, *bytes.Buffer, error) {
	// 创建上下文并设置超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	// 创建 Docker 客户端
	cli, err := client.NewClientWithOpts(client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Printf("Error creating Docker client: %v", err)
		return nil, nil, err
	}
	defer func() {
		if err = cli.Close(); err != nil {
			fmt.Printf("======= Error closing Docker client: %v", err)
		}
	}()

	// 创建 exec 实例
	execConfig := container.ExecOptions{
		Cmd:          cmd, // 需要执行的命令
		AttachStdout: true,
		AttachStderr: true,
	}
	execCreateResponse, err := cli.ContainerExecCreate(ctx, containerId, execConfig)
	if err != nil {
		fmt.Printf("Error creating exec instance: %v", err)
		return nil, nil, err
	}

	// Attach to the exec instance to capture the output
	resp, err := cli.ContainerExecAttach(ctx, execCreateResponse.ID, container.ExecStartOptions{})
	if err != nil {
		fmt.Printf("Error attaching to exec instance: %v", err)
		return nil, nil, err
	}
	defer resp.Close()

	// Buffers to capture stdout and stderr
	var stdout, stderr bytes.Buffer

	// 使用 stdcopy.StdCopy 来拆分 stdout 和 stderr
	_, err = stdcopy.StdCopy(&stdout, &stderr, resp.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("error copying output: %w", err)
	}

	// 命令执行结束后检查 exec 实例状态
	execInspect, err := cli.ContainerExecInspect(ctx, execCreateResponse.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("error inspecting exec instance: %w", err)
	}
	if execInspect.ExitCode != 0 {
		return &stdout, &stderr, fmt.Errorf("exec instance exited with code %d", execInspect.ExitCode)
	}

	// 返回 stdout 和 stderr 的 bytes.Buffer
	return &stdout, &stderr, nil
}
