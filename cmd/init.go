package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/nebula-io/nebula-cli/internal/generator"
	"github.com/spf13/cobra"
)

// InitOptions init 命令选项
type InitOptions struct {
	ProjectName   string
	ProjectType   string
	GroupID       string
	Version       string
	Package       string
	NebulaVersion string
	Services      []string // multi-service 专用
	NoGateway     bool     // multi-service 专用
	NoLib         bool     // multi-service 专用
	Yes           bool     // 跳过确认
}

var initOpts InitOptions

// initCmd init 命令
var initCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "创建新的 Nebula 项目",
	Long: `创建新的 Nebula 项目。

示例:
  nebula init my-service --type=service
  nebula init my-app --type=web
  nebula init my-project --type=multi-service --services=user,order
  nebula init                                   # 交互式模式
`,
	Args: cobra.MaximumNArgs(1),
	Run:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Flags
	initCmd.Flags().StringVarP(&initOpts.ProjectType, "type", "t", "", "项目类型 (service|web|gateway|lib|minimal|api|multi-service)")
	initCmd.Flags().StringVarP(&initOpts.GroupID, "group", "g", "", "Maven groupId (默认: com.example)")
	initCmd.Flags().StringVar(&initOpts.Version, "version", "1.0.0-SNAPSHOT", "项目版本")
	initCmd.Flags().StringVar(&initOpts.Package, "package", "", "基础包名 (默认: 根据 groupId 和项目名生成)")
	initCmd.Flags().StringVar(&initOpts.NebulaVersion, "nebula-version", "2.0.1-SNAPSHOT", "Nebula 框架版本")

	// multi-service 专用
	initCmd.Flags().StringSliceVar(&initOpts.Services, "services", nil, "服务列表 (multi-service 专用，默认: user,order)")
	initCmd.Flags().BoolVar(&initOpts.NoGateway, "no-gateway", false, "不包含网关 (multi-service 专用)")
	initCmd.Flags().BoolVar(&initOpts.NoLib, "no-lib", false, "不包含公共库模块 (multi-service 专用)")
	
	// 跳过确认
	initCmd.Flags().BoolVarP(&initOpts.Yes, "yes", "y", false, "跳过确认")
}

func runInit(cmd *cobra.Command, args []string) {
	// 获取项目名称
	if len(args) > 0 {
		initOpts.ProjectName = args[0]
	}

	// 如果缺少必要参数，进入交互式模式
	if initOpts.ProjectName == "" || initOpts.ProjectType == "" {
		if err := runInteractiveInit(); err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}
	} else {
		// 设置默认值
		setDefaults()
	}

	// 验证参数
	if err := validateOptions(); err != nil {
		fmt.Fprintf(os.Stderr, "参数错误: %v\n", err)
		os.Exit(1)
	}

	// 显示配置摘要
	printSummary()

	// 确认创建
	if !initOpts.Yes && !confirm("确认创建项目?") {
		fmt.Println("已取消")
		return
	}

	// 创建项目
	if err := createProject(); err != nil {
		fmt.Fprintf(os.Stderr, "创建项目失败: %v\n", err)
		os.Exit(1)
	}

	// 显示成功信息
	printSuccess()
}

func runInteractiveInit() error {
	fmt.Println()
	fmt.Println("  欢迎使用 Nebula CLI 项目生成器!")
	fmt.Println()

	// 项目名称
	if initOpts.ProjectName == "" {
		prompt := promptui.Prompt{
			Label:   "项目名称",
			Default: "my-project",
			Validate: func(s string) error {
				if len(s) == 0 {
					return fmt.Errorf("项目名称不能为空")
				}
				if strings.Contains(s, " ") {
					return fmt.Errorf("项目名称不能包含空格")
				}
				return nil
			},
		}
		result, err := prompt.Run()
		if err != nil {
			return err
		}
		initOpts.ProjectName = result
	}

	// 项目类型
	if initOpts.ProjectType == "" {
		prompt := promptui.Select{
			Label: "项目类型",
			Items: []string{
				"service       - 单个微服务（包含服务 + API 模块）",
				"multi-service - 完整微服务项目（多服务 + 网关 + 公共库）",
				"web           - Web 应用",
				"gateway       - API 网关",
				"lib           - 公共库模块",
				"minimal       - 最小化应用",
				"api           - RPC 契约模块",
			},
		}
		index, _, err := prompt.Run()
		if err != nil {
			return err
		}
		types := []string{"service", "multi-service", "web", "gateway", "lib", "minimal", "api"}
		initOpts.ProjectType = types[index]
	}

	// GroupID
	if initOpts.GroupID == "" {
		prompt := promptui.Prompt{
			Label:   "Group ID",
			Default: "com.example",
		}
		result, err := prompt.Run()
		if err != nil {
			return err
		}
		initOpts.GroupID = result
	}

	// multi-service 专用选项
	if initOpts.ProjectType == "multi-service" {
		if len(initOpts.Services) == 0 {
			prompt := promptui.Prompt{
				Label:   "服务列表 (逗号分隔)",
				Default: "user,order",
			}
			result, err := prompt.Run()
			if err != nil {
				return err
			}
			initOpts.Services = strings.Split(result, ",")
			for i, s := range initOpts.Services {
				initOpts.Services[i] = strings.TrimSpace(s)
			}
		}

		// 网关
		if !initOpts.NoGateway {
			prompt := promptui.Select{
				Label: "包含网关?",
				Items: []string{"是", "否"},
			}
			index, _, err := prompt.Run()
			if err != nil {
				return err
			}
			initOpts.NoGateway = index == 1
		}

		// 公共库
		if !initOpts.NoLib {
			prompt := promptui.Select{
				Label: "包含公共库模块?",
				Items: []string{"是", "否"},
			}
			index, _, err := prompt.Run()
			if err != nil {
				return err
			}
			initOpts.NoLib = index == 1
		}
	}

	setDefaults()
	return nil
}

func setDefaults() {
	if initOpts.GroupID == "" {
		initOpts.GroupID = "com.example"
	}
	if initOpts.Package == "" {
		// 生成包名: com.example.myproject
		projectPackage := strings.ReplaceAll(initOpts.ProjectName, "-", "")
		initOpts.Package = initOpts.GroupID + "." + projectPackage
	}
	if initOpts.ProjectType == "multi-service" && len(initOpts.Services) == 0 {
		initOpts.Services = []string{"user", "order"}
	}
}

func validateOptions() error {
	validTypes := map[string]bool{
		"service":       true,
		"multi-service": true,
		"web":           true,
		"gateway":       true,
		"lib":           true,
		"minimal":       true,
		"api":           true,
	}
	if !validTypes[initOpts.ProjectType] {
		return fmt.Errorf("无效的项目类型: %s", initOpts.ProjectType)
	}

	if initOpts.ProjectName == "" {
		return fmt.Errorf("项目名称不能为空")
	}

	return nil
}

func printSummary() {
	fmt.Println()
	fmt.Println("项目配置:")
	fmt.Printf("  项目名称:     %s\n", initOpts.ProjectName)
	fmt.Printf("  项目类型:     %s\n", initOpts.ProjectType)
	fmt.Printf("  Group ID:     %s\n", initOpts.GroupID)
	fmt.Printf("  包名:         %s\n", initOpts.Package)
	fmt.Printf("  版本:         %s\n", initOpts.Version)
	fmt.Printf("  Nebula 版本:  %s\n", initOpts.NebulaVersion)

	if initOpts.ProjectType == "multi-service" {
		fmt.Printf("  服务列表:     %s\n", strings.Join(initOpts.Services, ", "))
		fmt.Printf("  包含网关:     %v\n", !initOpts.NoGateway)
		fmt.Printf("  包含公共库:   %v\n", !initOpts.NoLib)
	}
	fmt.Println()
}

func confirm(message string) bool {
	prompt := promptui.Select{
		Label: message,
		Items: []string{"是", "否"},
	}
	index, _, err := prompt.Run()
	if err != nil {
		return false
	}
	return index == 0
}

func createProject() error {
	opts := generator.Options{
		ProjectName:   initOpts.ProjectName,
		ProjectType:   initOpts.ProjectType,
		GroupID:       initOpts.GroupID,
		Version:       initOpts.Version,
		Package:       initOpts.Package,
		NebulaVersion: initOpts.NebulaVersion,
		Services:      initOpts.Services,
		IncludeGateway: !initOpts.NoGateway,
		IncludeLib:    !initOpts.NoLib,
	}

	g := generator.New(opts)
	return g.Generate()
}

func printSuccess() {
	fmt.Println()
	fmt.Println("项目创建成功!")
	fmt.Println()
	fmt.Println("下一步:")
	fmt.Printf("  cd %s\n", initOpts.ProjectName)
	fmt.Println("  mvn spring-boot:run")
	fmt.Println()
	fmt.Println("文档: https://nebula.io/docs")
}
