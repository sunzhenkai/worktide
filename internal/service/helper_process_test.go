package service

import (
	"os"
	"testing"
	"time"
)

const helperProcessEnv = "WORKTIDE_TEST_HELPER_PROCESS"

// TestHelperProcess 作为跨平台长驻子进程：仅在测试辅助环境变量开启时阻塞。
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperProcessEnv) != "1" {
		return
	}
	time.Sleep(30 * time.Second)
}

// longRunningCommand 返回一个可在 Linux / macOS / Windows 上启动的长驻命令。
func longRunningCommand() ServiceCommand {
	return ServiceCommand{
		Shell: false,
		Cmd:   []string{os.Args[0], "-test.run=TestHelperProcess", "--"},
	}
}

// longRunningEnv 传给子进程，使其进入辅助阻塞逻辑。
func longRunningEnv() map[string]string {
	return map[string]string{helperProcessEnv: "1"}
}

// longRunningRun 构造一次使用辅助进程的启动请求。
func longRunningRun(name, cwd string) RunOptions {
	return RunOptions{
		Name:    name,
		Cwd:     cwd,
		Command: longRunningCommand(),
		Env:     longRunningEnv(),
	}
}
