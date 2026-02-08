package cmd

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

// CheckResult 检查结果
type CheckResult struct {
	Name    string
	Status  string // ok, warning, error
	Message string
}

// doctorCmd doctor 命令
var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "检查开发环境",
	Long:  "检查 Java、Maven、Git 等开发工具是否已正确安装",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("检查开发环境...")
		fmt.Println()

		results := []CheckResult{}

		// 检查 Java
		results = append(results, checkJava())

		// 检查 Maven
		results = append(results, checkMaven())

		// 检查 Git
		results = append(results, checkGit())

		// 检查 Docker (可选)
		results = append(results, checkDocker())

		// 输出结果
		hasError := false
		for _, r := range results {
			icon := getStatusIcon(r.Status)
			fmt.Printf("  %s %s: %s\n", icon, r.Name, r.Message)
			if r.Status == "error" {
				hasError = true
			}
		}

		fmt.Println()
		if hasError {
			fmt.Println("发现问题，请先安装缺失的工具")
		} else {
			fmt.Println("环境检查通过！可以开始创建项目")
		}
	},
}

func getStatusIcon(status string) string {
	switch status {
	case "ok":
		return "[OK]"
	case "warning":
		return "[!]"
	case "error":
		return "[X]"
	default:
		return "[?]"
	}
}

func checkJava() CheckResult {
	out, err := exec.Command("java", "-version").CombinedOutput()
	if err != nil {
		return CheckResult{
			Name:    "Java",
			Status:  "error",
			Message: "未安装（需要 Java 21+）",
		}
	}

	version := parseJavaVersion(string(out))
	if version >= 21 {
		return CheckResult{
			Name:    "Java",
			Status:  "ok",
			Message: fmt.Sprintf("已安装 (Java %d)", version),
		}
	}

	return CheckResult{
		Name:    "Java",
		Status:  "warning",
		Message: fmt.Sprintf("版本过低 (Java %d)，建议 Java 21+", version),
	}
}

func parseJavaVersion(output string) int {
	// Java version output format varies, try to parse major version
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "version") {
			// Extract version number
			for _, field := range strings.Fields(line) {
				field = strings.Trim(field, "\"")
				if len(field) > 0 && field[0] >= '0' && field[0] <= '9' {
					parts := strings.Split(field, ".")
					if len(parts) > 0 {
						var major int
						fmt.Sscanf(parts[0], "%d", &major)
						return major
					}
				}
			}
		}
	}
	return 0
}

func checkMaven() CheckResult {
	out, err := exec.Command("mvn", "-version").CombinedOutput()
	if err != nil {
		return CheckResult{
			Name:    "Maven",
			Status:  "error",
			Message: "未安装（需要 Maven 3.6+）",
		}
	}

	// Extract version from output
	version := parseMavenVersion(string(out))
	return CheckResult{
		Name:    "Maven",
		Status:  "ok",
		Message: fmt.Sprintf("已安装 (%s)", version),
	}
}

func parseMavenVersion(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Apache Maven") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				return fields[2]
			}
		}
	}
	return "unknown"
}

func checkGit() CheckResult {
	out, err := exec.Command("git", "--version").CombinedOutput()
	if err != nil {
		return CheckResult{
			Name:    "Git",
			Status:  "error",
			Message: "未安装",
		}
	}

	version := strings.TrimSpace(string(out))
	return CheckResult{
		Name:    "Git",
		Status:  "ok",
		Message: fmt.Sprintf("已安装 (%s)", version),
	}
}

func checkDocker() CheckResult {
	_, err := exec.Command("docker", "--version").CombinedOutput()
	if err != nil {
		return CheckResult{
			Name:    "Docker",
			Status:  "warning",
			Message: "未安装（可选，用于运行 Nacos/Redis）",
		}
	}

	return CheckResult{
		Name:    "Docker",
		Status:  "ok",
		Message: "已安装",
	}
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
