package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Options 生成器选项
type Options struct {
	ProjectName    string
	ProjectType    string
	GroupID        string
	Version        string
	Package        string
	NebulaVersion  string
	Services       []string
	IncludeGateway bool
	IncludeLib     bool
}

// Generator 项目生成器
type Generator struct {
	opts Options
}

// New 创建生成器
func New(opts Options) *Generator {
	return &Generator{opts: opts}
}

// Generate 生成项目
func (g *Generator) Generate() error {
	// 检查目录是否存在
	if _, err := os.Stat(g.opts.ProjectName); !os.IsNotExist(err) {
		return fmt.Errorf("目录 %s 已存在", g.opts.ProjectName)
	}

	switch g.opts.ProjectType {
	case "service":
		return g.generateService()
	case "multi-service":
		return g.generateMultiService()
	case "web":
		return g.generateWeb()
	case "gateway":
		return g.generateGateway()
	case "lib":
		return g.generateLib()
	case "minimal":
		return g.generateMinimal()
	case "api":
		return g.generateApi()
	default:
		return fmt.Errorf("未知的项目类型: %s", g.opts.ProjectType)
	}
}

// TemplateData 模板数据
type TemplateData struct {
	ProjectName   string
	GroupID       string
	ArtifactID    string
	Version       string
	Package       string
	PackagePath   string
	ClassName     string
	NebulaVersion string
	Services      []string
	IncludeGateway bool
	IncludeLib    bool
}

func (g *Generator) templateData() TemplateData {
	className := toPascalCase(g.opts.ProjectName)
	return TemplateData{
		ProjectName:   g.opts.ProjectName,
		GroupID:       g.opts.GroupID,
		ArtifactID:    g.opts.ProjectName,
		Version:       g.opts.Version,
		Package:       g.opts.Package,
		PackagePath:   strings.ReplaceAll(g.opts.Package, ".", "/"),
		ClassName:     className,
		NebulaVersion: g.opts.NebulaVersion,
		Services:      g.opts.Services,
		IncludeGateway: g.opts.IncludeGateway,
		IncludeLib:    g.opts.IncludeLib,
	}
}

// toPascalCase 转换为 PascalCase
func toPascalCase(s string) string {
	parts := strings.Split(s, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// mkdir 创建目录
func mkdir(path string) error {
	fmt.Printf("  创建目录: %s\n", path)
	return os.MkdirAll(path, 0755)
}

// writeFile 写入文件
func writeFile(path, content string) error {
	fmt.Printf("  生成文件: %s\n", path)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}
