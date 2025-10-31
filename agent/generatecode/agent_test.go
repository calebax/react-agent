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

	t.Run("TestGenerateCode_Count", func(t *testing.T) {
		requirement := `计算表格中五大产业生态圈营业总收入，五大产业包括：
		1. 智能物联
		2. 生物医药
		3. 高端装备
		4. 新材料
		5. 绿色能源
		文件位置为: data/3466-split-sub.xlsx
		数据区域信息为:
		{
          "title": "重点产业",
          "dataRange": "G1:J20",
          "columnHeaders": [
            "指标",
            "2024年（亿元）",
            "同比±%",
            "占GDP比重±%"
          ],
          "subHeaders": null,
          "rowHeaders": [
            "指标",
            "*数字经济核心产业增加值",
            "*文化产业增加值",
            "*健康产业增加值",
            "*规上数字经济核心产业营业收入",
            "      其中： 计算机、通信和其他电子设备制造业",
            "                   电子信息机电制造业",
            "                  专用电子设备制造业",
            "                  电信、广播电视和卫星传输服务业",
            "                  互联网及其相关服务业",
            "                  软件和信息技术服务业",
            "                  文化数字内容及其服务业",
            "*五大产业生态圈营业收入",
            "     其中： 智能物联",
            "                  生物医药",
            "                  高端装备",
            "                  新材料",
            "                  绿色能源",
            "注：指标前*号为季度数据，按季发布。"
          ],
          "previewData": [
            [
              "*数字经济核心产业增加值",
              "6305",
              "7.1",
              "28.8"
            ],
            [
              "*文化产业增加值",
              "3448",
              "6.5",
              "15.8"
            ],
            [
              "*健康产业增加值",
              "1612",
              "2.8",
              "7.4"
            ],
            [
              "*规上数字经济核心产业营业收入",
              "20401",
              "4.9",
              "—"
            ],
            [
              "其中： 计算机、通信和其他电子设备制造业",
              "3792",
              "3.4",
              "—"
            ],
            [
              "电子信息机电制造业",
              "1213",
              "-13.3",
              "—"
            ]
          ],
          "startRowIdx": 0,
          "endRowIdx": 19,
          "startColIdx": 6,
          "endColIdx": 9
        }`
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
