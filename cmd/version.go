package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionCmd 版本命令
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Long:  "显示 Nebula CLI 的版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Nebula CLI v%s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
