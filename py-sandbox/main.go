package main

import (
	"bytes"
	"fmt"
	"os/exec"
)

func main() {
	// 定义要在容器中执行的 Python 代码
	pythonCode := `
import pandas
print(pandas.__version__)
`

	// 构造 docker exec 命令
	cmd := exec.Command("docker", "exec", "-i", "py-sandbox", "python", "-")

	// 通过 stdin 将代码传入容器内的 python 进程
	cmd.Stdin = bytes.NewBufferString(pythonCode)

	// 捕获输出
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	// 执行命令
	err := cmd.Run()
	if err != nil {
		fmt.Printf("执行失败: %v\n错误输出: %s\n", err, stderr.String())
		return
	}

	// 输出 Python 返回结果
	fmt.Printf("pandas 版本: %s\n", out.String())
}
