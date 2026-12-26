package patcher

import (
	"context"
	"os/exec"
	"syscall"
)

const hiddenCreateNoWindow = 0x08000000

// hiddenCmd 以隐藏窗口方式启动控制台程序，避免 GUI 进程弹出控制台窗口。
func hiddenCmd(name string, args ...string) *exec.Cmd {
	return hiddenCmdContext(context.Background(), name, args...)
}

func hiddenCmdContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: hiddenCreateNoWindow}
	return cmd
}
