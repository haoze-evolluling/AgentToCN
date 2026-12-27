package patcher

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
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

func enumProcesses(visit func(pid uint32, name string) bool) error {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(snapshot)

	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if !visit(entry.ProcessID, syscall.UTF16ToString(entry.ExeFile[:])) {
			break
		}
	}
	return nil
}

func IsProcessRunning(exeName string) (bool, error) {
	found := false
	err := enumProcesses(func(_ uint32, name string) bool {
		found = strings.EqualFold(name, exeName)
		return !found
	})
	return found, err
}

func processNameFor(target string) string {
	switch target {
	case TargetCapy:
		return "capy.exe"
	case TargetClaudeDesktop:
		return "claude.exe"
	case TargetClaudeCode:
		return ""
	default:
		return "antigravity.exe"
	}
}

func CloseProcessFor(target string) error {
	target = NormalizeTarget(target)
	exeName := processNameFor(target)
	if exeName == "" {
		return nil
	}
	return enumProcesses(func(pid uint32, name string) bool {
		name = strings.ToLower(name)
		match := name == exeName ||
			target == TargetAntigravity && name == "language_server.exe" ||
			target == TargetClaudeDesktop && name == "cowork-svc.exe"
		if !match {
			return true
		}
		handle, err := syscall.OpenProcess(syscall.PROCESS_TERMINATE, false, pid)
		if err == nil {
			_ = syscall.TerminateProcess(handle, 1)
			_ = syscall.CloseHandle(handle)
		}
		return true
	})
}

func ensureProcessClosedFor(target string, logFn func(string), opts *PatchOptions) error {
	if opts != nil && opts.SkipProcessCheck {
		return nil
	}
	name := processNameFor(target)
	if name == "" {
		return nil
	}
	running, _ := IsProcessRunning(name)
	if !running {
		return nil
	}

	display := TargetDisplayName(target)
	if opts == nil || !opts.AutoCloseProcess {
		return fmt.Errorf("检测到 %s 正在运行中！\n请先保存工作并退出 %s，再执行汉化或还原操作（避免文件锁定冲突）。", display, display)
	}
	logFn(fmt.Sprintf("[*] 检测到 %s 正在运行，正在关闭进程以防文件被占用...", display))
	_ = CloseProcessFor(target)
	logFn("[OK] 进程已关闭。")
	return nil
}
