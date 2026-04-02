package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

// Template 定义模板结构
type Template struct {
	Name        string
	URL         string
	Path        string // 本地模板路径
	Description string
	IsLocal     bool   // 是否为本地模板
}

// Config 配置结构
type Config struct {
	LocalTemplates map[string]Template `json:"local_templates"`
}

var (
	configPath  string
	config      Config
)

func init() {
	// 确定配置目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	configDir := filepath.Join(homeDir, ".zzes-fe")
	configPath = filepath.Join(configDir, "config.json")

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法创建配置目录: %v\n", err)
	}

	// 加载配置
	loadConfig()

	// 去除默认的Completion命令
	rootCmd.CompletionOptions = cobra.CompletionOptions{
		DisableDefaultCmd: true,
	}
	// 去除默认的help命令
	rootCmd.SetHelpCommand(&cobra.Command{
		Use:    "help",
		Hidden: true,
	})

	// 添加模板相关命令
	setupTemplateCommands()
}

// loadConfig 加载配置文件
func loadConfig() {
	config = Config{
		LocalTemplates: make(map[string]Template),
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		// 配置文件不存在，使用默认配置
		return
	}

	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法解析配置文件: %v\n", err)
		config = Config{
			LocalTemplates: make(map[string]Template),
		}
	}
}

// saveConfig 保存配置文件
func saveConfig() {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法序列化配置: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法保存配置: %v\n", err)
		os.Exit(1)
	}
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

func setupTemplateCommands() {
	// 模板列表命令
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "显示所有可用模板",
		Run: func(cmd *cobra.Command, args []string) {
			listTemplates()
		},
	}

	// 添加本地模板命令
	addCmd := &cobra.Command{
		Use:   "add <模板名称> <本地路径> [描述]",
		Short: "添加本地模板",
		Args:  cobra.MinimumNArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			name := args[0]
			path := args[1]
			description := ""
			if len(args) > 2 {
				description = args[2]
			}
			addLocalTemplate(name, path, description)
		},
	}

	// 删除本地模板命令
	removeCmd := &cobra.Command{
		Use:   "remove <模板名称>",
		Short: "删除本地模板",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			removeLocalTemplate(args[0])
		},
	}

	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(removeCmd)
}

// listTemplates 显示所有模板
func listTemplates() {
	fmt.Println("=== 可用模板列表 ===\n")
	fmt.Println("【内置模板】")
	for _, template := range templates {
		fmt.Printf("  %s\n    %s\n    URL: %s\n\n", template.Name, template.Description, template.URL)
	}

	fmt.Println("【本地模板】")
	if len(config.LocalTemplates) == 0 {
		fmt.Println("  (无本地模板)")
	} else {
		for _, template := range config.LocalTemplates {
			fmt.Printf("  %s\n    %s\n    路径: %s\n\n", template.Name, template.Description, template.Path)
		}
	}
}

// addLocalTemplate 添加本地模板
func addLocalTemplate(name, path, description string) {
	// 检查路径是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "错误: 模板路径不存在: %s\n", path)
		os.Exit(1)
	}

	// 检查是否已存在
	if _, exists := config.LocalTemplates[name]; exists {
		fmt.Printf("警告: 模板 '%s' 已存在，将被覆盖\n", name)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	config.LocalTemplates[name] = Template{
		Name:        name,
		Path:        absPath,
		Description: description,
		IsLocal:     true,
	}

	saveConfig()
	fmt.Printf("✅ 本地模板添加成功: %s\n", name)
	fmt.Printf("   路径: %s\n", absPath)
}

// removeLocalTemplate 删除本地模板
func removeLocalTemplate(name string) {
	if _, exists := config.LocalTemplates[name]; !exists {
		fmt.Fprintf(os.Stderr, "错误: 本地模板 '%s' 不存在\n", name)
		os.Exit(1)
	}

	delete(config.LocalTemplates, name)
	saveConfig()
	fmt.Printf("✅ 本地模板已删除: %s\n", name)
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
			fmt.Println("zzes-fe v1.2.0")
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

	// 重新添加模板相关命令（在 init() 中添加的会被 ResetCommands 清空）
	setupTemplateCommands()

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

	// 根据模板类型选择创建方式
	if selectedTemplate.IsLocal {
		fmt.Printf("本地路径: %s\n\n", selectedTemplate.Path)
		createFromLocalTemplate(selectedTemplate, projectName)
	} else {
		fmt.Printf("模板URL: %s\n\n", selectedTemplate.URL)
		createFromRemoteTemplate(selectedTemplate, projectName)
	}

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

// createFromRemoteTemplate 从远程仓库创建项目
func createFromRemoteTemplate(template Template, projectName string) {
	// 克隆仓库
	fmt.Println("正在克隆模板仓库...")
	cloneCmd := exec.Command("git", "clone", template.URL, projectName)
	cloneCmd.Stdout = os.Stdout
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "克隆仓库失败: %v\n", err)
		os.Exit(1)
	}

	// 清理.git目录
	cleanupGit(projectName)
}

// createFromLocalTemplate 从本地模板创建项目
func createFromLocalTemplate(template Template, projectName string) {
	fmt.Println("正在复制模板文件...")

	// 使用 xcopy 在 Windows 上复制目录
	copyCmd := exec.Command("xcopy", template.Path, projectName, "/E", "/I", "/Y")
	copyCmd.Stdout = os.Stdout
	copyCmd.Stderr = os.Stderr

	if err := copyCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "复制模板失败: %v\n", err)
		os.Exit(1)
	}

	// 清理.git目录
	cleanupGit(projectName)
}

// cleanupGit 清理.git目录
func cleanupGit(projectName string) {
	fmt.Println("正在清理...")
	gitDir := fmt.Sprintf("%s/.git", projectName)
	if err := os.RemoveAll(gitDir); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法删除.git目录: %v\n", err)
	}

	fmt.Printf("\n✅ 项目创建成功: %s\n", projectName)
	fmt.Printf("📁 目录: %s\n", projectName)
}

func getTemplateList() []Template {
	list := make([]Template, 0, len(templates)+len(config.LocalTemplates))

	// 添加内置模板
	for _, template := range templates {
		template.IsLocal = false
		list = append(list, template)
	}

	// 添加本地模板
	for _, template := range config.LocalTemplates {
		list = append(list, template)
	}

	return list
}
