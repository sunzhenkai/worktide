package builtin

import (
	"os"
	"testing"
	"time"

	"github.com/sunzhenkai/worktide/internal/service"
)

const helperProcessEnv = "WORKTIDE_TEST_HELPER_PROCESS"

// TestHelperProcess 作为跨平台长驻子进程：仅在测试辅助环境变量开启时阻塞。
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperProcessEnv) != "1" {
		return
	}
	time.Sleep(30 * time.Second)
}

func longRunningCommand() service.ServiceCommand {
	return service.ServiceCommand{
		Shell: false,
		Cmd:   []string{os.Args[0], "-test.run=TestHelperProcess", "--"},
	}
}

func longRunningEnv() map[string]string {
	return map[string]string{helperProcessEnv: "1"}
}
