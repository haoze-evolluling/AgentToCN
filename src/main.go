package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"agenttocn/internal/patcher"
	"github.com/egoist/mygo"
)

//go:embed all:patches
var embeddedPatches embed.FS

func main() {
	applyFlag := flag.Bool("apply", false, "安装汉化补丁")
	restoreFlag := flag.Bool("restore", false, "还原英文原版")
	cleanCacheFlag := flag.Bool("clean-cache", false, "清理应用缓存")
	launchFlag := flag.Bool("launch", false, "启动目标应用")
	asarPathFlag := flag.String("path", "", "指定 app.asar 路径")
	targetFlag := flag.String("target", patcher.TargetAntigravity, "目标应用：antigravity、capy、claude-desktop 或 claude-code")
	forceCloseFlag := flag.Bool("force-close", false, "若程序正在运行，自动关闭进程")
	helpFlag := flag.Bool("help", false, "显示帮助信息")

	flag.Parse()

	if *helpFlag {
		printHelp()
		return
	}

	target := patcher.NormalizeTarget(*targetFlag)
	displayName := patcher.TargetDisplayName(target)

	targetAsar := *asarPathFlag
	if targetAsar == "" {
		targetAsar = patcher.FindAppAsarFor(target)
	}

	patchesSubFS, _ := fs.Sub(embeddedPatches, "patches")
	if patchesSubFS == nil {
		patchesSubFS = embeddedPatches
	}

	// CLI Mode
	if *applyFlag || *restoreFlag || *cleanCacheFlag || *launchFlag {
		opts := &patcher.PatchOptions{AutoCloseProcess: *forceCloseFlag}

		if *cleanCacheFlag {
			fmt.Println("================================================")
			fmt.Printf("   AgentToCN — 正在清理 %s 应用缓存\n", displayName)
			fmt.Println("================================================")
			count, err := patcher.CleanAppCacheFor(target, func(msg string) { fmt.Println(msg) })
			if err != nil {
				fmt.Fprintf(os.Stderr, "[错误] 清理缓存失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("\n[完成] 缓存清理完成，共清理 %d 处目录。\n", count)
		}

		if *applyFlag {
			fmt.Printf("================================================\n   AgentToCN — 正在安装 %s 汉化补丁\n================================================\n目标应用: %s\n目标路径: %s\n\n", displayName, displayName, targetAsar)
			if err := patcher.ApplyPatchFor(target, targetAsar, patchesSubFS, func(msg string) { fmt.Println(msg) }, opts); err != nil {
				fmt.Fprintf(os.Stderr, "\n[错误] 汉化失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("\n[完成] 汉化完成，请启动 %s 查看效果。\n", displayName)
		} else if *restoreFlag {
			fmt.Printf("================================================\n   AgentToCN — 正在还原 %s 英文原版\n================================================\n目标应用: %s\n目标路径: %s\n\n", displayName, displayName, targetAsar)
			if err := patcher.RestoreOriginalFor(target, targetAsar, func(msg string) { fmt.Println(msg) }, opts); err != nil {
				fmt.Fprintf(os.Stderr, "\n[错误] 还原失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("\n[完成] 还原完成，已恢复为英文原版。")
		}

		if *launchFlag {
			fmt.Printf("[*] 正在启动 %s...\n", displayName)
			if err := patcher.LaunchAppFor(target, targetAsar); err != nil {
				fmt.Fprintf(os.Stderr, "[错误] 启动失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("[OK] 启动成功。")
		}
		return
	}

	runGUI(patchesSubFS)
}

func runGUI(patchesFS fs.FS) {
	mygo.App.SetName("AgentToCN")
	mygo.App.SetVersion(appVersion)

	a := newApp(patchesFS, "")
	mygo.App.WhenReady(func() {
		dataDir, _ := mygo.App.Path(mygo.PathUserData)
		a.dataDir = dataDir
		a.themeMode.Set(loadThemeMode(dataDir))
		a.target.Set(loadTarget(dataDir))
		a.start()
	})
	if err := mygo.App.Run(); err != nil {
		println("Error:", err.Error())
	}
}

func printHelp() {
	fmt.Println("Antigravity / Capy / Claude 简体中文汉化工具")
	fmt.Println("使用说明:")
	fmt.Println("  双击运行: 启动图形界面")
	fmt.Println("  命令行参数:")
	fmt.Println("    -apply        安装汉化补丁")
	fmt.Println("    -restore      还原英文原版")
	fmt.Println("    -clean-cache  清理应用缓存")
	fmt.Println("    -launch       启动目标应用")
	fmt.Println("    -target <app> 目标应用：antigravity（默认）、capy、claude-desktop 或 claude-code")
	fmt.Println("    -path <path>  指定核心文件路径（app.asar 或 cli.js）")
	fmt.Println("    -force-close  若程序正在运行，自动关闭进程")
	fmt.Println("    -help         显示帮助信息")
}
