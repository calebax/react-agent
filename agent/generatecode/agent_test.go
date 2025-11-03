package generatecode

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"react-xlsx/utils"
	"react-xlsx/utils/logs"
	"testing"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent"
	"github.com/joho/godotenv"
)

func TestGenCode(t *testing.T) {
	ctx := context.Background()

	if err := godotenv.Load(filepath.Join("..", "..", ".env")); err != nil {
		logs.Fatalf("未找到.env文件,将使用环境变量")
	}
	aiKey := os.Getenv("DS_KEY")

	if len(aiKey) == 0 {
		t.Skip("DS_KEY not set, skipping TestGenCode")
	}

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("ai key: %s", aiKey)

	modelConfig := utils.DsDefaultConfig
	modelConfig.APIKey = aiKey
	modelConfig.Timeout = 300 * time.Second

	chatModel, err := utils.NewOpenAiChatModel(ctx, modelConfig)
	if err != nil {
		logs.Errorf("创建OpenAiChatModel失败: %v", err)
	}

	codeGenConfig := &CodeGenConfig{
		CodeModel: chatModel,
		Lang:      "python",
	}

	codeAgent, err := NewGenerateCodeAgent(ctx, codeGenConfig)
	if err != nil {
		logs.Errorf("创建CodeGenerateAgent失败: %v", err)
	}

	t.Run("TestGenerateCode_CalcOddSumUnder100", func(t *testing.T) {
		runCodeGenTest(t, ctx, codeAgent, "计算100以内的奇数和")
	})

	t.Run("TestGenerateCode_CountNonEmptyCellsRowsCols", func(t *testing.T) {
		requirement := `计算表格中，总行数，总列数，以及所有非空单元格的个数。
		文件位置为: data/3466-split-sub.xlsx`
		runCodeGenTest(t, ctx, codeAgent, requirement)
	})

	t.Run("TestGenerateCode_Test01", func(t *testing.T) {
		requirement := `读取Excel文件 data/3466-split-sub.xlsx 中的第一个工作表"全市和分区"，找出所有包含同比增长数据的列，筛选出同比增长大于0.3（即30%）的记录，并返回这些记录的具体信息。需要处理的数据包括：
1. 重点产业表格（G1:J20）中的同比增长数据
2. "6+2"主要指标表格（B12:D20）中的同比增长数据  
3. 地区生产总值表格（D23:G39）中的同比增长数据
4. 其他可能包含同比增长数据的表格

要求：
- 仔细检查所有包含"同比±%"或类似同比增长标识的列
- 将同比增长值转换为数值类型进行比较
- 筛选出同比增长大于0.3（即30%）的所有记录
- 返回这些记录的指标名称和对应的同比增长值`
		runCodeGenTest(t, ctx, codeAgent, requirement)
	})

	t.Run("TestGenerateCode_Count", func(t *testing.T) {
		requirement := `你需要编写一段 Python 代码，用于分析 Excel 文件中的产业数据，并计算“五大产业生态圈”的营业总收入。

### 数据来源
- 文件路径：data/3466-split-sub.xlsx
- 数据区域：G1:J20
- 表格标题：重点产业
- 列头：
  ["指标", "2024年（亿元）", "同比±%", "占GDP比重±%"]

### 五大产业生态圈
营业收入包含以下五个产业：
1. 智能物联
2. 生物医药
3. 高端装备
4. 新材料
5. 绿色能源

这些产业名称出现在“*五大产业生态圈营业收入”下方的行中。
`
		runCodeGenTest(t, ctx, codeAgent, requirement)
	})
}

func runCodeGenTest(t *testing.T, ctx context.Context, codeAgent *CodeGenerateAgent, requirement string) {
	t.Helper()

	handler := callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			fmt.Printf("=== 节点开始: %s ===\n", info.Name)
			fmt.Printf("输入: %+v\n", input)
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			fmt.Printf("=== 节点结束: %s ===\n", info.Name)
			fmt.Printf("输出: %+v\n", output)
			return ctx
		}).
		Build()

	code, err := codeAgent.Generate(ctx, requirement, agent.WithComposeOptions(compose.WithCallbacks(handler)))
	if err != nil {
		t.Fatalf("代码生成失败: %v", err)
	}

	if code == nil || *code == "" {
		t.Fatalf("生成的代码为空")
	}
	t.Logf("生成的代码:\n%s", *code)

	res, err := utils.SandboxPythonExec(ctx, *code)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("代码执行失败, exit=%d, err=%v, stderr=%q",
			res.ExitCode, err, res.Stderr)
	}

	logs.Infof("执行结果: stdout=%q, stderr=%q, exit=%d",
		res.Stdout, res.Stderr, res.ExitCode)
}
