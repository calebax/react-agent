package utils

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"react-xlsx/utils/logs"
)

// ExecResult 表示在容器中执行 Python 代码的结果
type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// SyntaxCheckResult 表示语法校验的结果
type SyntaxCheckResult struct {
	Valid    bool
	Stdout   string
	Stderr   string
	ExitCode int
}

// SandboxPythonExec 在名为 `py-sandbox` 的容器中执行传入的 Python 代码。
// 等价于：
//
//	docker exec -i py-sandbox python - <<'PYCODE'
//	<code>
//	PYCODE
func SandboxPythonExec(ctx context.Context, code string) (*ExecResult, error) {
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "py-sandbox", "python", "-")
	cmd.Stdin = bytes.NewBufferString(code)

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	exit := exitCodeFromError(err)

	res := &ExecResult{
		Stdout:   out.String(),
		Stderr:   stderr.String(),
		ExitCode: exit,
	}

	if err != nil {
		// 返回结果与错误，便于上层处理详细错误信息
		return res, err
	}
	return res, nil
}

// SandboxPythonCheckSyntax 使用容器内的 check_syntax.py 对传入的 Python 代码进行语法校验。
// 等价于：
//
//	docker exec -i py-sandbox python check_syntax.py <<'PYCODE'
//	<code>
//	PYCODE
func SandboxPythonCheckSyntax(ctx context.Context, code string) (*SyntaxCheckResult, error) {
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "py-sandbox", "python", "check_syntax.py")
	cmd.Stdin = bytes.NewBufferString(code)

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	logs.Errorf("SandboxPythonCheckSyntax 执行失败: %v", err)
	exit := exitCodeFromError(err)

	res := &SyntaxCheckResult{
		Valid:    exit == 0,
		Stdout:   out.String(),
		Stderr:   stderr.String(),
		ExitCode: exit,
	}

	if err != nil {
		return res, err
	}
	return res, nil
}

func exitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	// 未知错误类型，无法解析退出码
	return -1
}
