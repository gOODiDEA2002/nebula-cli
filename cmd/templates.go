package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Template 模板信息
type Template struct {
	Name        string
	Description string
	Starter     string
}

// 可用模板列表
var templates = []Template{
	{
		Name:        "multi-service",
		Description: "完整微服务项目（包含多个服务、网关、公共库）",
		Starter:     "nebula-starter-service",
	},
	{
		Name:        "service",
		Description: "单个微服务（包含服务实现 + API 模块）",
		Starter:     "nebula-starter-service",
	},
	{
		Name:        "web",
		Description: "Web 应用（Thymeleaf 模板引擎）",
		Starter:     "nebula-starter-web",
	},
	{
		Name:        "gateway",
		Description: "API 网关（Spring Cloud Gateway）",
		Starter:     "nebula-starter-gateway",
	},
	{
		Name:        "lib",
		Description: "公共库模块（工具类、常量、异常）",
		Starter:     "nebula-foundation",
	},
	{
		Name:        "minimal",
		Description: "最小化应用（CLI、批处理）",
		Starter:     "nebula-starter-minimal",
	},
	{
		Name:        "api",
		Description: "RPC 契约模块（接口定义、DTO）",
		Starter:     "nebula-starter-api",
	},
}

// templatesCmd 模板命令
var templatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "列出可用的项目模板",
	Long:  "列出所有可用的 Nebula 项目模板及其说明",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("可用的项目模板:")
		fmt.Println()
		fmt.Printf("  %-15s %-45s %s\n", "名称", "描述", "Starter")
		fmt.Printf("  %-15s %-45s %s\n", "----", "----", "-------")
		for _, t := range templates {
			fmt.Printf("  %-15s %-45s %s\n", t.Name, t.Description, t.Starter)
		}
		fmt.Println()
		fmt.Println("使用示例:")
		fmt.Println("  nebula init my-project --type=service")
		fmt.Println("  nebula init my-app --type=web")
	},
}

func init() {
	rootCmd.AddCommand(templatesCmd)
}
