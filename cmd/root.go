package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Version 版本号
	Version = "0.1.0"
	// BuildTime 构建时间
	BuildTime = "unknown"
	// Verbose 详细输出
	Verbose bool
)

// rootCmd 根命令
var rootCmd = &cobra.Command{
	Use:   "nebula",
	Short: "Nebula CLI - 快速创建 Nebula 框架项目",
	Long: `
  _   _      _           _       
 | \ | | ___| |__  _   _| | __ _ 
 |  \| |/ _ \ '_ \| | | | |/ _` + "`" + `|
 | |\  |  __/ |_) | |_| | | (_| |
 |_| \_|\___|_.__/ \__,_|_|\__,_|
                                  
Nebula CLI 是一个用于快速创建 Nebula 框架项目的命令行工具。

使用示例:
  nebula init my-project --type=service    创建微服务项目
  nebula init my-app --type=web            创建 Web 应用
  nebula templates                         列出可用模板
  nebula doctor                            检查开发环境
`,
	// Run: func(cmd *cobra.Command, args []string) {},
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// 全局 flags
	rootCmd.PersistentFlags().BoolVarP(&Verbose, "verbose", "v", false, "详细输出")
}
