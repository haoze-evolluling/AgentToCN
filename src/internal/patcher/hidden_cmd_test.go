package patcher

import (
	"context"
	"os/exec"
	"testing"
)

func TestHiddenCmdHidesConsoleWindow(t *testing.T) {
	cmds := map[string]*exec.Cmd{
		"hiddenCmd":        hiddenCmd("node", "--version"),
		"hiddenCmdContext": hiddenCmdContext(context.Background(), "node", "--version"),
	}
	for name, cmd := range cmds {
		if cmd.SysProcAttr == nil {
			t.Fatalf("%s 未设置 SysProcAttr", name)
		}
		if !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags != hiddenCreateNoWindow {
			t.Fatalf("%s SysProcAttr = %+v", name, cmd.SysProcAttr)
		}
	}
}
