package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

// Template 定义模板结构
type Template struct {
	Name        string
	URL         string
	Description string
}

// 模板列表
var templates = map[string]Template{
	"pc-vue3-vite": {
		Name:        "pc-vue3-vite",
		URL:         "https://gitcode.com/zcdc520/vue3-template",
		Description: "PC端Vue3+Vite7框架, 集成pinia, vue-router, axios, tailwindcss, sass, typescript, element-plus",
	},
}
var rootCmd = &cobra.Command{
	Use:   "zzes-fe",
	Short: "一个用于创建前端项目的CLI工具",
	Long:  `zzes-fe是一个命令行工具，用于快速创建各种模板的前端项目。`,
}

func init() {
	// 去除默认的Completion命令
	rootCmd.CompletionOptions = cobra.CompletionOptions{
		DisableDefaultCmd: true,
	}
	// 去除默认的help命令
	rootCmd.SetHelpCommand(&cobra.Command{
		Use: "help",
		Hidden: true,
	})
}

func main() {

	// 自定义create命令
	var createCmd = &cobra.Command{
		Use:   "create <项目名称>",
		Short: "创建一个新的前端项目",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			projectName := args[0]
			createProject(projectName)
		},
	}

	// 添加自定义版本命令
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "显示工具版本信息",
		Long:  `显示zzes-fe工具的版本信息。`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("zzes-fe v1.0.0")
		},
	}

	// 保存我们想要的命令
	ourCommands := []*cobra.Command{
		createCmd,
		versionCmd,
	}

	// 清空所有命令
	rootCmd.ResetCommands()

	// 只添加我们想要的命令
	for _, cmd := range ourCommands {
		rootCmd.AddCommand(cmd)
	}

	// 自定义帮助模板
	rootCmd.SetHelpTemplate(`zzes-fe是一个命令行工具，用于快速创建各种模板的前端项目。

使用方法:
  zzes-fe [命令]

可用命令:
{{range .Commands}}  {{.Use}}{{with .Short}}  {{.}}{{end}}
{{end}}

标志:
  -h, --help   {{.Name}}的帮助信息

使用 "zzes-fe help" 获取帮助信息。
`)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

func createProject(projectName string) {
	fmt.Println("=== 前端项目创建工具 ===")
	fmt.Printf("正在创建项目: %s\n\n", projectName)

	// 准备模板选项
	templateList := getTemplateList()
	options := make([]string, len(templateList))
	for i, template := range templateList {
		options[i] = fmt.Sprintf("%s\n   %s", template.Name, template.Description)
	}

	// 创建选择问题
	var selectedOption string
	prompt := &survey.Select{
		Message: "请选择一个模板:",
		Options: options,
		Default: options[0],
	}

	// 获取用户选择
	err := survey.AskOne(prompt, &selectedOption)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	// 找到对应的模板
	var selectedTemplate Template
	for _, template := range templateList {
		expectedOption := fmt.Sprintf("%s\n   %s", template.Name, template.Description)
		if selectedOption == expectedOption {
			selectedTemplate = template
			break
		}
	}

	fmt.Printf("\n您选择了: %s\n", selectedTemplate.Name)
	fmt.Printf("描述: %s\n", selectedTemplate.Description)
	fmt.Printf("模板URL: %s\n\n", selectedTemplate.URL)

	// 克隆仓库
	fmt.Println("正在克隆模板仓库...")
	cloneCmd := exec.Command("git", "clone", selectedTemplate.URL, projectName)
	cloneCmd.Stdout = os.Stdout
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "克隆仓库失败: %v\n", err)
		os.Exit(1)
	}

	// 清理.git目录
	fmt.Println("正在清理...")
	gitDir := fmt.Sprintf("%s/.git", projectName)
	if err := os.RemoveAll(gitDir); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法删除.git目录: %v\n", err)
	}

	fmt.Printf("\n✅ 项目创建成功: %s\n", projectName)
	fmt.Printf("📁 目录: %s\n", projectName)
	
	// 选择依赖安装方式
	fmt.Println("\n请选择依赖安装方式:")
	installOptions := []string{"npm", "yarn", "pnpm"}
	var selectedInstaller string
	installPrompt := &survey.Select{
		Message: "选择一个包管理器:",
		Options: installOptions,
		Default: installOptions[0],
	}
	
	// 获取用户选择
	err = survey.AskOne(installPrompt, &selectedInstaller)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
	
	// 执行依赖安装
	fmt.Printf("\n正在使用 %s 安装依赖...\n", selectedInstaller)
	installCmd := exec.Command(selectedInstaller, "install")
	installCmd.Dir = projectName
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr
	
	if err := installCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "依赖安装失败: %v\n", err)
		fmt.Println("\n您可以手动执行以下命令安装依赖:")
		fmt.Printf("  cd %s\n", projectName)
		fmt.Printf("  %s install\n", selectedInstaller)
		os.Exit(1)
	}
	
	fmt.Printf("\n✅ 依赖安装成功\n")
	fmt.Println("\n项目已准备就绪! 您可以执行以下命令启动项目:")
	fmt.Printf("  cd %s\n", projectName)
	fmt.Printf("  %s run dev\n", selectedInstaller)
}

func getTemplateList() []Template {
	list := make([]Template, 0, len(templates))
	for _, template := range templates {
		list = append(list, template)
	}
	return list
}