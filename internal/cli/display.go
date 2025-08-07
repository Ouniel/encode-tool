package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/encode-tool/encode-tool/internal/factory"
)

// displayResult 显示单个结果
func (c *CLI) displayResult(result *factory.ProcessResult, options *Options) {
	if !options.NoColor {
		c.displayColorResult(result)
	} else {
		c.displayPlainResult(result)
	}
}

// displayColorResult 显示彩色结果
func (c *CLI) displayColorResult(result *factory.ProcessResult) {
	fmt.Println()
	fmt.Println("╔" + strings.Repeat("═", 78) + "╗")
	fmt.Printf("║ %-76s ║\n", "处理结果")
	fmt.Println("╠" + strings.Repeat("═", 78) + "╣")
	
	// 算法信息
	fmt.Printf("║ 算法名称: \033[36m%-20s\033[0m 分类: \033[35m%-20s\033[0m ║\n", 
		result.Algorithm, result.Category)
	
	// 状态信息
	status := "✓ 成功"
	statusColor := "\033[32m" // 绿色
	if !result.Success {
		status = "✗ 失败"
		statusColor = "\033[31m" // 红色
	}
	fmt.Printf("║ 状态: %s%s\033[0m", statusColor, status)
	
	// 处理时间
	fmt.Printf(" 处理时间: \033[33m%v\033[0m", result.ProcessTime)
	
	// 大小信息
	fmt.Printf(" 输入: \033[34m%d字节\033[0m", result.InputSize)
	if result.Success {
		fmt.Printf(" 输出: \033[34m%d字节\033[0m", result.OutputSize)
	}
	fmt.Println(" ║")
	
	fmt.Println("╠" + strings.Repeat("═", 78) + "╣")
	
	if result.Success {
		// 输入内容 - 完整显示
		fmt.Printf("║ 输入内容: %s\n", result.Input)
		
		fmt.Println("║" + strings.Repeat("─", 78) + "║")
		
		// 输出内容 - 完整显示
		fmt.Printf("║ \033[32m输出结果: %s\033[0m\n", result.Output)
	} else {
		// 错误信息 - 完整显示
		fmt.Printf("║ \033[31m错误信息: %s\033[0m\n", result.Error)
	}
	
	fmt.Println("╚" + strings.Repeat("═", 78) + "╝")
	fmt.Println()
}

// displayPlainResult 显示纯文本结果
func (c *CLI) displayPlainResult(result *factory.ProcessResult) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("处理结果")
	fmt.Println(strings.Repeat("=", 80))
	
	// 算法信息
	fmt.Printf("算法名称: %s\n", result.Algorithm)
	fmt.Printf("分类: %s\n", result.Category)
	
	// 状态信息
	status := "成功"
	if !result.Success {
		status = "失败"
	}
	fmt.Printf("状态: %s\n", status)
	fmt.Printf("处理时间: %v\n", result.ProcessTime)
	fmt.Printf("输入大小: %d字节\n", result.InputSize)
	if result.Success {
		fmt.Printf("输出大小: %d字节\n", result.OutputSize)
	}
	
	fmt.Println(strings.Repeat("-", 80))
	
	if result.Success {
		fmt.Printf("输入内容: %s\n", result.Input)
		fmt.Printf("输出结果: %s\n", result.Output)
	} else {
		fmt.Printf("错误信息: %s\n", result.Error)
	}
	
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()
}

// displayAutoResults 显示自动模式结果
func (c *CLI) displayAutoResults(results []*factory.ProcessResult, options *Options) {
	if len(results) == 0 {
		fmt.Println("没有找到任何结果")
		return
	}

	// 应用分类过滤
	filteredResults := results
	if options.Category != "" {
		filtered := make([]*factory.ProcessResult, 0)
		for _, result := range results {
			if result.Category == options.Category {
				filtered = append(filtered, result)
			}
		}
		filteredResults = filtered
	}

	// 统计成功和失败数量
	successCount := 0
	failedCount := 0
	for _, result := range filteredResults {
		if result.Success {
			successCount++
		} else {
			failedCount++
		}
	}

	if !options.NoColor {
		c.displayColorAutoResults(filteredResults, successCount, failedCount, len(results))
	} else {
		c.displayPlainAutoResults(filteredResults, successCount, failedCount, len(results))
	}
}

// displayColorAutoResults 显示彩色自动结果
func (c *CLI) displayColorAutoResults(results []*factory.ProcessResult, successCount, failedCount, totalCount int) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 120))
	fmt.Println("\033[36m自动处理结果\033[0m")
	fmt.Println(strings.Repeat("=", 120))
	
	// 统计信息
	fmt.Printf("总计: \033[36m%d\033[0m个算法  成功: \033[32m%d\033[0m个  失败: \033[31m%d\033[0m个\n",
		totalCount, successCount, failedCount)
	
	if len(results) == 0 {
		fmt.Println("没有找到任何结果")
		fmt.Println(strings.Repeat("=", 120))
		return
	}
	
	fmt.Println(strings.Repeat("-", 120))
	fmt.Printf("%-3s | %-15s | %-10s | %-6s | %-8s | %-70s\n", 
		"#", "算法", "分类", "状态", "耗时", "结果")
	fmt.Println(strings.Repeat("-", 120))
	
	for i, result := range results {
		// 状态显示
		var status string
		var statusColor string
		var content string
		
		if result.Success {
			status = "成功"
			statusColor = "\033[32m" // 绿色
			content = result.Output
		} else {
			status = "失败"
			statusColor = "\033[31m" // 红色
			content = result.Error
		}
		
		fmt.Printf("%2d | \033[35m%-15s\033[0m | %-10s | %s%-6s\033[0m | %8v | %s\n",
			i+1, result.Algorithm, result.Category, statusColor, status,
			result.ProcessTime.Truncate(time.Microsecond), content)
	}
	
	fmt.Println(strings.Repeat("=", 120))
	fmt.Println()
}

// displayPlainAutoResults 显示纯文本自动结果
func (c *CLI) displayPlainAutoResults(results []*factory.ProcessResult, successCount, failedCount, totalCount int) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 120))
	fmt.Println("自动处理结果")
	fmt.Println(strings.Repeat("=", 120))
	
	// 统计信息
	fmt.Printf("总计: %d个算法  成功: %d个  失败: %d个\n",
		totalCount, successCount, failedCount)
	
	if len(results) == 0 {
		fmt.Println("没有找到任何结果")
		fmt.Println(strings.Repeat("=", 120))
		return
	}
	
	fmt.Println(strings.Repeat("-", 120))
	fmt.Printf("%-3s | %-15s | %-10s | %-6s | %-8s | %-70s\n", 
		"#", "算法", "分类", "状态", "耗时", "结果")
	fmt.Println(strings.Repeat("-", 120))
	
	for i, result := range results {
		// 状态和内容显示
		var status string
		var content string
		
		if result.Success {
			status = "成功"
			content = result.Output
		} else {
			status = "失败"
			content = result.Error
		}
		
		fmt.Printf("%2d | %-15s | %-10s | %-6s | %8v | %s\n",
			i+1, result.Algorithm, result.Category, status,
			result.ProcessTime.Truncate(time.Microsecond), content)
	}
	
	fmt.Println(strings.Repeat("=", 120))
	fmt.Println()
}

// truncateString 不再截断字符串，完整返回
func truncateString(s string, maxLen int) string {
	return s
}

// wrapText 文本换行
func wrapText(text string, width int) []string {
	if len(text) <= width {
		return []string{text}
	}
	
	var lines []string
	for len(text) > width {
		lines = append(lines, text[:width])
		text = text[width:]
	}
	if len(text) > 0 {
		lines = append(lines, text)
	}
	
	return lines
}