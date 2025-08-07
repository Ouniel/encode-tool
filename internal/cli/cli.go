package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/encode-tool/encode-tool/internal/factory"
)

// CLI 命令行界面结构
type CLI struct {
	factory     *factory.AlgorithmFactory
	fileHandler *FileHandler
}

// Options 命令行选项
type Options struct {
	Algorithm string        // 指定算法
	AllAlgorithms bool      // 使用所有算法
	Category  string        // 算法分类过滤
	Input     string        // 输入内容
	File      string        // 输入文件
	Output    string        // 输出文件
	Timeout   time.Duration // 超时时间
	NoColor   bool          // 禁用彩色输出
	Verbose   bool          // 详细输出
	Help      bool          // 显示帮助
}

// NewCLI 创建新的CLI实例
func NewCLI() *CLI {
	return &CLI{
		factory:     factory.NewAlgorithmFactory(),
		fileHandler: NewFileHandler(),
	}
}

// Run 运行CLI应用
func (c *CLI) Run(args []string) error {
	if len(args) < 2 {
		c.showHelp()
		return nil
	}

	command := args[1]
	options, err := c.parseArgs(args[2:])
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return err
	}

	if options.Help {
		c.showCommandHelp(command)
		return nil
	}

	switch command {
	case "encode", "enc", "e":
		return c.handleEncode(options)
	case "decode", "dec", "d":
		return c.handleDecode(options)
	case "list", "ls", "l":
		return c.handleList(options)
	case "help", "h":
		c.showHelp()
		return nil
	case "batch", "b":
		return fmt.Errorf("批量处理功能正在开发中")
	case "version", "v":
		c.showVersion()
		return nil
	default:
		fmt.Printf("未知命令: %s\n", command)
		c.showHelp()
		return fmt.Errorf("未知命令: %s", command)
	}
}

// parseArgs 解析命令行参数
func (c *CLI) parseArgs(args []string) (*Options, error) {
	options := &Options{
		Timeout: 5 * time.Second,
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		
		switch {
		case arg == "-a":
			// -a 表示使用所有算法
			options.AllAlgorithms = true
		case arg == "--algorithm":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少算法名称")
			}
			options.Algorithm = args[i+1]
			i++
		case arg == "-c" || arg == "--category":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少分类名称")
			}
			options.Category = args[i+1]
			i++
		case arg == "-i" || arg == "--input":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少输入内容")
			}
			options.Input = args[i+1]
			i++
		case arg == "-f" || arg == "--file":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少文件路径")
			}
			options.File = args[i+1]
			i++
		case arg == "-o" || arg == "--output":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少输出文件路径")
			}
			options.Output = args[i+1]
			i++
		case arg == "-t" || arg == "--timeout":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("缺少超时时间")
			}
			timeout, err := time.ParseDuration(args[i+1])
			if err != nil {
				return nil, fmt.Errorf("无效的超时时间: %v", err)
			}
			options.Timeout = timeout
			i++
		case arg == "--no-color":
			options.NoColor = true
		case arg == "-v" || arg == "--verbose":
			options.Verbose = true
		case arg == "-h" || arg == "--help":
			options.Help = true
		default:
			// 如果没有指定输入内容，将剩余参数作为输入
			if options.Input == "" && !strings.HasPrefix(arg, "-") {
				options.Input = strings.Join(args[i:], " ")
				break
			}
			return nil, fmt.Errorf("未知参数: %s", arg)
		}
	}

	return options, nil
}

// handleEncode 处理编码命令
func (c *CLI) handleEncode(options *Options) error {
	input, err := c.getInput(options)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.Timeout)
	defer cancel()

	if options.Algorithm != "" {
		// 指定算法编码
		result, err := c.factory.Encode(ctx, options.Algorithm, []byte(input), nil)
		if err != nil {
			fmt.Printf("编码失败: %v\n", err)
			return err
		}
		c.displayResult(result, options)
		
		// 保存到文件（如果指定了输出文件）
		if result.Success {
			if err := c.saveOutput(options, result.Output); err != nil {
				fmt.Printf("保存文件失败: %v\n", err)
				return err
			}
		}
	} else if options.AllAlgorithms {
		// 使用所有算法编码
		results, err := c.factory.AutoEncode(ctx, []byte(input), nil)
		if err != nil {
			fmt.Printf("编码失败: %v\n", err)
			return err
		}
		c.displayAutoResults(results, options)
		
		// 保存最佳结果到文件（如果指定了输出文件）
		if len(results) > 0 && results[0].Success {
			if err := c.saveOutput(options, results[0].Output); err != nil {
				fmt.Printf("保存文件失败: %v\n", err)
				return err
			}
		}
	} else {
		return fmt.Errorf("请指定算法名称（--algorithm）或使用 -a 参数调用所有算法")
	}

	return nil
}

// handleDecode 处理解码命令
func (c *CLI) handleDecode(options *Options) error {
	input, err := c.getInput(options)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.Timeout)
	defer cancel()

	if options.Algorithm != "" {
		// 指定算法解码
		result, err := c.factory.Decode(ctx, options.Algorithm, []byte(input), nil)
		if err != nil {
			fmt.Printf("解码失败: %v\n", err)
			return err
		}
		c.displayResult(result, options)
		
		// 保存到文件（如果指定了输出文件）
		if result.Success {
			if err := c.saveOutput(options, result.Output); err != nil {
				fmt.Printf("保存文件失败: %v\n", err)
				return err
			}
		}
	} else if options.AllAlgorithms {
		// 使用所有算法解码
		results, err := c.factory.AutoDecode(ctx, []byte(input), nil)
		if err != nil {
			fmt.Printf("解码失败: %v\n", err)
			return err
		}
		c.displayAutoResults(results, options)
		
		// 保存最佳结果到文件（如果指定了输出文件）
		if len(results) > 0 && results[0].Success {
			if err := c.saveOutput(options, results[0].Output); err != nil {
				fmt.Printf("保存文件失败: %v\n", err)
				return err
			}
		}
	} else {
		return fmt.Errorf("请指定算法名称（--algorithm）或使用 -a 参数调用所有算法")
	}

	return nil
}


// handleList 处理列表命令
func (c *CLI) handleList(options *Options) error {
	if options.Category != "" {
		// 列出指定分类的算法
		algorithms := c.factory.GetAlgorithmsByCategory(options.Category)
		c.displayAlgorithmsByCategory(options.Category, algorithms, options)
	} else {
		// 列出所有分类和算法
		c.displayAllAlgorithms(options)
	}
	return nil
}

// getInput 获取输入内容
func (c *CLI) getInput(options *Options) (string, error) {
	if options.File != "" {
		// 从文件读取
		data, err := c.fileHandler.ReadFile(options.File)
		if err != nil {
			return "", fmt.Errorf("读取文件失败: %v", err)
		}
		
		// 检测文件类型
		fileType, err := c.fileHandler.DetectFileType(options.File)
		if err != nil {
			fmt.Printf("警告: 无法检测文件类型: %v\n", err)
		} else if fileType != "text" && fileType != "empty" {
			fmt.Printf("警告: 文件可能不是文本文件 (检测到类型: %s)\n", fileType)
		}
		
		return string(data), nil
	}

	if options.Input != "" {
		return options.Input, nil
	}

	return "", fmt.Errorf("请提供输入内容或文件")
}

// saveOutput 保存输出到文件
func (c *CLI) saveOutput(options *Options, content string) error {
	if options.Output == "" {
		return nil
	}

	// 创建备份（如果文件已存在）
	if _, err := os.Stat(options.Output); err == nil {
		backupPath, err := c.fileHandler.CreateBackup(options.Output)
		if err != nil {
			fmt.Printf("警告: 无法创建备份文件: %v\n", err)
		} else {
			fmt.Printf("已创建备份文件: %s\n", backupPath)
		}
	}

	// 写入文件
	if err := c.fileHandler.WriteFile(options.Output, []byte(content)); err != nil {
		return fmt.Errorf("保存文件失败: %v", err)
	}

	fmt.Printf("结果已保存到: %s\n", options.Output)
	return nil
}

// displayAlgorithmsByCategory 显示指定分类的算法
func (c *CLI) displayAlgorithmsByCategory(category string, algorithms []interface{}, options *Options) {
	if !options.NoColor {
		fmt.Printf("\n\033[36m分类: %s\033[0m\n", category)
		fmt.Println(strings.Repeat("─", 60))
		
		for i, alg := range algorithms {
			if algImpl, ok := alg.(interface {
				Name() string
				Description() string
				IsReversible() bool
			}); ok {
				reversible := "✓"
				if !algImpl.IsReversible() {
					reversible = "✗"
				}
				fmt.Printf("\033[32m%2d.\033[0m \033[35m%-15s\033[0m %s %s\n", 
					i+1, algImpl.Name(), reversible, algImpl.Description())
			}
		}
	} else {
		fmt.Printf("\n分类: %s\n", category)
		fmt.Println(strings.Repeat("-", 60))
		
		for i, alg := range algorithms {
			if algImpl, ok := alg.(interface {
				Name() string
				Description() string
				IsReversible() bool
			}); ok {
				reversible := "可逆"
				if !algImpl.IsReversible() {
					reversible = "单向"
				}
				fmt.Printf("%2d. %-15s [%s] %s\n", 
					i+1, algImpl.Name(), reversible, algImpl.Description())
			}
		}
	}
	fmt.Println()
}

// displayAllAlgorithms 显示所有算法
func (c *CLI) displayAllAlgorithms(options *Options) {
	categories := c.factory.GetAllCategories()
	
	if !options.NoColor {
		fmt.Println("\n\033[36m可用算法列表\033[0m")
		fmt.Println(strings.Repeat("═", 80))
	} else {
		fmt.Println("\n可用算法列表")
		fmt.Println(strings.Repeat("=", 80))
	}

	for _, category := range categories {
		algorithms := c.factory.GetAlgorithmsByCategory(category)
		c.displayAlgorithmsByCategory(category, algorithms, options)
	}
}

// showHelp 显示帮助信息
func (c *CLI) showHelp() {
	fmt.Println(`
编解码工具 - 高性能命令行编解码工具

用法:
  encode-tool <命令> [选项] [输入内容]

命令:
  encode, enc, e    编码操作
  decode, dec, d    解码操作
  list, ls, l      列出可用算法
  help, h          显示帮助信息
  version, v       显示版本信息

选项:
  -a                       使用所有算法（自动模式）
      --algorithm <算法>    指定算法名称
  -c, --category <分类>     按分类过滤算法
  -i, --input <内容>        输入内容
  -f, --file <文件>         从文件读取输入
  -o, --output <文件>       输出到文件
  -t, --timeout <时间>      超时时间 (默认: 5s)
      --no-color           禁用彩色输出
  -v, --verbose            详细输出
  -h, --help               显示帮助信息

示例:
  # 使用Base64编码
  encode-tool encode --algorithm base64 "Hello World"
  
  # 使用所有算法编码
  encode-tool encode -a "Hello World"
  
  # 使用所有算法解码
  encode-tool decode -a "SGVsbG8gV29ybGQ="
  
  # 列出所有算法
  encode-tool list
  
  # 列出Base系列算法
  encode-tool list -c base
  
  # 从文件读取输入
  encode-tool encode -f input.txt --algorithm base64
  
  # 使用所有算法解码
  encode-tool decode -a "encoded_data"

支持的算法分类:
  base     - Base系列编码 (Base16/32/58/64/85/91/92)
  cipher   - 经典密码算法 (栅栏密码、摩斯密码、培根密码、Atbash)
  encoding - 现代编码算法 (Quoted-Printable、JSFuck、JJEncode、BrainFuck)
  charset  - 字符编码转换 (Unicode、ASCII、Bytes、URL/HTML转义)
`)
}

// showCommandHelp 显示特定命令的帮助
func (c *CLI) showCommandHelp(command string) {
	switch command {
	case "encode", "enc", "e":
		fmt.Println(`
编码命令 - 将输入内容进行编码

用法:
  encode-tool encode [选项] [输入内容]

选项:
  -a                       使用所有算法（自动模式）
      --algorithm <算法>    指定算法名称
  -i, --input <内容>        输入内容
  -f, --file <文件>         从文件读取输入
  -o, --output <文件>       输出到文件
  -t, --timeout <时间>      超时时间
      --no-color           禁用彩色输出

示例:
  encode-tool encode --algorithm base64 "Hello World"
  encode-tool encode -a "Hello World"  # 使用所有算法
`)
	case "decode", "dec", "d":
		fmt.Println(`
解码命令 - 将输入内容进行解码

用法:
  encode-tool decode [选项] [输入内容]

选项:
  -a                       使用所有算法（自动模式）
      --algorithm <算法>    指定算法名称
  -i, --input <内容>        输入内容
  -f, --file <文件>         从文件读取输入
  -o, --output <文件>       输出到文件
  -t, --timeout <时间>      超时时间
      --no-color           禁用彩色输出

示例:
  encode-tool decode --algorithm base64 "SGVsbG8gV29ybGQ="
  encode-tool decode -a "SGVsbG8gV29ybGQ="  # 使用所有算法
`)
	case "list", "ls", "l":
		fmt.Println(`
列表命令 - 列出可用算法

用法:
  encode-tool list [选项]

选项:
  -c, --category <分类>     列出指定分类的算法
      --no-color           禁用彩色输出

示例:
  encode-tool list           # 列出所有算法
  encode-tool list -c base   # 列出Base系列算法
`)
	default:
		c.showHelp()
	}
}

// showVersion 显示版本信息
func (c *CLI) showVersion() {
	fmt.Println(`
编解码工具 v1.0.0

一个高性能的命令行编解码工具，支持多种编码算法和CTF常见算法。

特性:
  • 支持30+种编解码算法
  • 高性能并发处理
  • 智能算法识别
  • 彩色输出和表格展示
  • 跨平台兼容

作者: CodeNest Security Team
许可: MIT License
`)
}