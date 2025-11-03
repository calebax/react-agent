package utils

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"react-xlsx/utils/logs"
)

// isDockerAvailable checks if docker binary exists.
func isDockerAvailable() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

// isSandboxRunning checks whether the py-sandbox container is running.
func isSandboxRunning(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "docker", "inspect", "-f", "{{.State.Running}}", "py-sandbox")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "true")
}

// requireSandboxOrSkip skips tests if docker or py-sandbox is not available.
func requireSandboxOrSkip(t *testing.T) context.Context {
	if !isDockerAvailable() {
		t.Skip("docker 不可用，跳过 sandbox 相关测试")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	if !isSandboxRunning(ctx) {
		t.Skip("py-sandbox 未运行，跳过 sandbox 相关测试")
	}
	return ctx
}

func TestSandboxPythonExec_SimplePrint(t *testing.T) {
	ctx := requireSandboxOrSkip(t)

	code := "print('hello-from-sandbox')\n"
	res, err := SandboxPythonExec(ctx, code)
	logs.Infof("执行结果: stdout=%q, stderr=%q, exit=%d", res.Stdout, res.Stderr, res.ExitCode)
	if err != nil {
		t.Fatalf("执行失败: %v, stderr: %s", err, res.Stderr)
	}
	if res.ExitCode != 0 {
		t.Fatalf("预期退出码 0, 实际: %d, stderr: %s", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "hello-from-sandbox") {
		t.Fatalf("stdout 未包含预期输出, stdout: %q", res.Stdout)
	}
}

func TestSandboxPythonCheckSyntax_ValidAndInvalid(t *testing.T) {
	ctx := requireSandboxOrSkip(t)

	valid := "for i in range(3):\n    print(i)\n"
	chk, err := SandboxPythonCheckSyntax(ctx, valid)
	logs.Infof("校验有效代码: valid=%v, exit=%d, stderr=%s", chk.Valid, chk.ExitCode, chk.Stderr)
	if err != nil {
		t.Fatalf("校验有效代码失败: %v, stderr: %s", err, chk.Stderr)
	}
	if !chk.Valid || chk.ExitCode != 0 {
		t.Fatalf("有效代码校验不通过: valid=%v, exit=%d, stderr=%s", chk.Valid, chk.ExitCode, chk.Stderr)
	}

	invalid := "for i in range(3)\n    print(i)\n" // 缺少冒号
	chk2, err := SandboxPythonCheckSyntax(ctx, invalid)
	logs.Infof("校验无效代码: valid=%v, exit=%d, stderr=%s", chk2.Valid, chk2.ExitCode, chk2.Stderr)
	// 语法错误应返回非0退出码，Valid=false；err 非空或空都可接受，但需反映失败
	if chk2.Valid || chk2.ExitCode == 0 {
		t.Fatalf("无效代码校验未失败: valid=%v, exit=%d, stderr=%s", chk2.Valid, chk2.ExitCode, chk2.Stderr)
	}
}

func TestSandboxPythonExec_RuntimeError(t *testing.T) {
	ctx := requireSandboxOrSkip(t)

	// 运行时主动抛出异常，预期执行失败并返回错误信息
	code := "raise ValueError('boom')\n"
	res, _ := SandboxPythonExec(ctx, code)
	logs.Infof("执行错误用例: stdout=%q, stderr=%q, exit=%d", res.Stdout, res.Stderr, res.ExitCode)

	// 允许 err 为非空（由进程退出非0导致），也允许 err 为空但 ExitCode 非0
	if res.ExitCode == 0 {
		t.Fatalf("预期非0退出码，实际: %d, stderr: %s", res.ExitCode, res.Stderr)
	}
	// stderr 通常包含 Traceback 和异常类型，至少应包含其中之一
	if !strings.Contains(res.Stderr, "Traceback") && !strings.Contains(res.Stderr, "ValueError") {
		t.Fatalf("stderr 未包含预期错误信息, stderr: %q", res.Stderr)
	}
}

func TestSandboxPythonExec_RuntimeError2(t *testing.T) {
	ctx := requireSandboxOrSkip(t)

	code := "import pandas as pd\n\ntry:\n    df = pd.read_excel('data/3466-split-sub.xlsx', sheet_name='全市和分区')\n    target_row = df[df.iloc[:, 0] == '*五大产业生态圈营业收入']\n    if target_row.empty:\n        raise RuntimeError(\"未找到行标签'*五大产业生态圈营业收入'\")\n    target_col = target_row.filter(like='2024年（亿元）')\n    if target_col.empty:\n        raise RuntimeError(\"未找到列标题'2024年（亿元）'\")\n    value = target_col.iloc[0, 0]\n    if pd.isna(value):\n        raise RuntimeError(\"目标单元格值为空\")\n    print(value)\nexcept FileNotFoundError:\n    raise RuntimeError(\"文件 data/3466-split-sub.xlsx 不存在\")\nexcept Exception as e:\n    raise RuntimeError(f\"读取数据时发生错误: {str(e)}\")"
	res, _ := SandboxPythonExec(ctx, code)
	logs.Infof("执行错误用例: stdout=%q, stderr=%q, exit=%d", res.Stdout, res.Stderr, res.ExitCode)
}
