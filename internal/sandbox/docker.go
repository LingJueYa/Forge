package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"time"
)

// ————————————————————————————————————————
// RunConfig
// ————————————————————————————————————————

// RunConfig 是一次沙盒执行的全部参数。
type RunConfig struct {
	Image     string // 固定的容器镜像，如 golang:1.24
	Workspace string // 宿主机上的工作目录，挂载进容器
	Cmd       string // 在容器内执行的命令
	TimeoutS  int    // 超时秒数
}

// ————————————————————————————————————————
// Run
// ————————————————————————————————————————

// Run 在隔离的 Docker 容器中执行命令，返回退出码和标准输出。
//
// 安全约束（Forge 公信力的底线，不能省）：
//   - 限制 CPU 和内存
//   - 根文件系统只读
//   - 只有工作目录和 /tmp 可写
//
// validImage matches standard Docker image references (e.g. "golang:1.24", "ghcr.io/org/img:tag").
var validImage = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._\-/:]+([@:][\w.\-]+)?$`)

func Run(ctx context.Context, cfg RunConfig) (exitCode int, output []byte, err error) {
	if !validImage.MatchString(cfg.Image) {
		return -1, nil, fmt.Errorf("invalid image reference: %s", cfg.Image)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(cfg.TimeoutS)*time.Second)
	defer cancel()

	args := []string{
		"run", "--rm",
		"--memory", "512m",
		"--cpus", "1",
		"--read-only",
		"--tmpfs", "/tmp:rw,size=128m",
		"-v", cfg.Workspace + ":/workspace",
		"-w", "/workspace",
		"-e", "GOCACHE=/tmp/gocache",
		"-e", "GOPATH=/tmp/gopath",
		cfg.Image,
		"sh", "-c", cfg.Cmd,
	}

	var stdout, stderr bytes.Buffer
	c := exec.CommandContext(ctx, "docker", args...) // #nosec G204 -- args built from validated RunConfig, not raw user input
	c.Stdout = &stdout
	c.Stderr = &stderr

	runErr := c.Run()

	// 超时
	if ctx.Err() != nil {
		return -1, nil, fmt.Errorf("execution timed out after %ds", cfg.TimeoutS)
	}

	// 命令执行失败但有退出码 —— 这是正常的（测试没过而已）
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return exitErr.ExitCode(), stdout.Bytes(), nil
		}
		return -1, nil, fmt.Errorf("run container: %w", runErr)
	}

	return 0, stdout.Bytes(), nil
}
