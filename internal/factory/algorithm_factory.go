package factory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/encode-tool/encode-tool/internal/algorithms"
	"github.com/encode-tool/encode-tool/internal/registry"
)

// AlgorithmFactory 算法工厂，负责管理和执行编解码算法
type AlgorithmFactory struct {
	registry *algorithms.Registry
}

// NewAlgorithmFactory 创建新的算法工厂
func NewAlgorithmFactory() *AlgorithmFactory {
	return &AlgorithmFactory{
		registry: registry.InitRegistry(),
	}
}

// ProcessOptions 处理选项
type ProcessOptions struct {
	Timeout     time.Duration // 超时时间
	MaxSize     int64         // 最大处理大小
	Concurrent  bool          // 是否并发处理
	ShowDetails bool          // 是否显示详细信息
}

// DefaultProcessOptions 默认处理选项
func DefaultProcessOptions() *ProcessOptions {
	return &ProcessOptions{
		Timeout:     5 * time.Second,
		MaxSize:     10 * 1024 * 1024, // 10MB
		Concurrent:  true,
		ShowDetails: false,
	}
}

// ProcessResult 处理结果
type ProcessResult struct {
	Algorithm   string        // 算法名称
	Category    string        // 算法分类
	Input       string        // 输入内容
	Output      string        // 输出内容
	Success     bool          // 是否成功
	Error       string        // 错误信息
	ProcessTime time.Duration // 处理时间
	InputSize   int           // 输入大小
	OutputSize  int           // 输出大小
	Score       int           // 结果评分（用于自动模式下排序）
}

// Encode 使用指定算法进行编码
func (f *AlgorithmFactory) Encode(ctx context.Context, algorithmName string, input []byte, opts *ProcessOptions) (*ProcessResult, error) {
	if opts == nil {
		opts = DefaultProcessOptions()
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// 获取算法
	alg, exists := f.registry.Get(algorithmName)
	if !exists {
		return nil, fmt.Errorf("算法 '%s' 不存在", algorithmName)
	}

	// 检查输入大小
	if int64(len(input)) > opts.MaxSize {
		return nil, fmt.Errorf("输入大小超过限制: %d > %d", len(input), opts.MaxSize)
	}

	// 执行编码
	startTime := time.Now()
	output, err := alg.Encode(ctx, input)
	processTime := time.Since(startTime)

	// 构建结果
	result := &ProcessResult{
		Algorithm:   alg.Name(),
		Category:    alg.Category(),
		Input:       string(input),
		ProcessTime: processTime,
		InputSize:   len(input),
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
		result.Output = string(output)
		result.OutputSize = len(output)
	}

	return result, nil
}

// Decode 使用指定算法进行解码
func (f *AlgorithmFactory) Decode(ctx context.Context, algorithmName string, input []byte, opts *ProcessOptions) (*ProcessResult, error) {
	if opts == nil {
		opts = DefaultProcessOptions()
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// 获取算法
	alg, exists := f.registry.Get(algorithmName)
	if !exists {
		return nil, fmt.Errorf("算法 '%s' 不存在", algorithmName)
	}

	// 检查算法是否可逆
	if !alg.IsReversible() {
		return nil, fmt.Errorf("算法 '%s' 不支持解码", algorithmName)
	}

	// 检查输入大小
	if int64(len(input)) > opts.MaxSize {
		return nil, fmt.Errorf("输入大小超过限制: %d > %d", len(input), opts.MaxSize)
	}

	// 执行解码
	startTime := time.Now()
	output, err := alg.Decode(ctx, input)
	processTime := time.Since(startTime)

	// 构建结果
	result := &ProcessResult{
		Algorithm:   alg.Name(),
		Category:    alg.Category(),
		Input:       string(input),
		ProcessTime: processTime,
		InputSize:   len(input),
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
		result.Output = string(output)
		result.OutputSize = len(output)
	}

	return result, nil
}

// AutoEncode 自动尝试所有算法进行编码
func (f *AlgorithmFactory) AutoEncode(ctx context.Context, input []byte, opts *ProcessOptions) ([]*ProcessResult, error) {
	if opts == nil {
		opts = DefaultProcessOptions()
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// 获取所有算法
	allAlgorithms := f.registry.List()
	if len(allAlgorithms) == 0 {
		return nil, fmt.Errorf("没有可用的算法")
	}

	// 检查输入大小
	if int64(len(input)) > opts.MaxSize {
		return nil, fmt.Errorf("输入大小超过限制: %d > %d", len(input), opts.MaxSize)
	}

	var results []*ProcessResult
	var mutex sync.Mutex
	var wg sync.WaitGroup

	// 处理函数
	processAlgorithm := func(alg interface{}) {
		defer wg.Done()

		// 执行编码
		startTime := time.Now()
		algorithm, ok := alg.(algorithms.Algorithm)
		if !ok {
			mutex.Lock()
			results = append(results, &ProcessResult{
				Algorithm: "unknown",
				Category:  "unknown",
				Input:     string(input),
				Success:   false,
				Error:     "算法类型转换失败",
			})
			mutex.Unlock()
			return
		}

		output, err := algorithm.Encode(ctx, input)
		processTime := time.Since(startTime)

		// 构建结果
		result := &ProcessResult{
			Algorithm:   algorithm.Name(),
			Category:    algorithm.Category(),
			Input:       string(input),
			ProcessTime: processTime,
			InputSize:   len(input),
		}

		if err != nil {
			result.Success = false
			result.Error = err.Error()
		} else {
			result.Success = true
			result.Output = string(output)
			result.OutputSize = len(output)
			
			// 计算结果评分
			result.Score = calculateScore(input, output)
		}

		// 添加到结果列表
		mutex.Lock()
		results = append(results, result)
		mutex.Unlock()
	}

	// 并发或顺序处理
	if opts.Concurrent {
		for _, alg := range allAlgorithms {
			wg.Add(1)
			go processAlgorithm(alg)
		}
	} else {
		for _, alg := range allAlgorithms {
			wg.Add(1)
			processAlgorithm(alg)
		}
	}

	// 等待所有处理完成
	wg.Wait()

	// 按评分排序结果
	sort.Slice(results, func(i, j int) bool {
		// 首先按成功与否排序
		if results[i].Success != results[j].Success {
			return results[i].Success
		}
		// 然后按评分排序
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// AutoDecode 自动尝试所有算法进行解码
func (f *AlgorithmFactory) AutoDecode(ctx context.Context, input []byte, opts *ProcessOptions) ([]*ProcessResult, error) {
	if opts == nil {
		opts = DefaultProcessOptions()
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// 获取所有可逆算法
	allAlgorithms := f.registry.List()
	var reversibleAlgorithms []interface{}
	for _, alg := range allAlgorithms {
		if algorithm, ok := alg.(algorithms.Algorithm); ok && algorithm.IsReversible() {
			reversibleAlgorithms = append(reversibleAlgorithms, alg)
		}
	}

	if len(reversibleAlgorithms) == 0 {
		return nil, fmt.Errorf("没有可用的可逆算法")
	}

	// 检查输入大小
	if int64(len(input)) > opts.MaxSize {
		return nil, fmt.Errorf("输入大小超过限制: %d > %d", len(input), opts.MaxSize)
	}

	var results []*ProcessResult
	var mutex sync.Mutex
	var wg sync.WaitGroup

	// 处理函数
	processAlgorithm := func(alg interface{}) {
		defer wg.Done()

		// 执行解码
		startTime := time.Now()
		algorithm, ok := alg.(algorithms.Algorithm)
		if !ok {
			mutex.Lock()
			results = append(results, &ProcessResult{
				Algorithm: "unknown",
				Category:  "unknown",
				Input:     string(input),
				Success:   false,
				Error:     "算法类型转换失败",
			})
			mutex.Unlock()
			return
		}

		output, err := algorithm.Decode(ctx, input)
		processTime := time.Since(startTime)

		// 构建结果
		result := &ProcessResult{
			Algorithm:   algorithm.Name(),
			Category:    algorithm.Category(),
			Input:       string(input),
			ProcessTime: processTime,
			InputSize:   len(input),
		}

		if err != nil {
			result.Success = false
			result.Error = err.Error()
		} else {
			result.Success = true
			result.Output = string(output)
			result.OutputSize = len(output)
			
			// 计算结果评分
			result.Score = calculateScore(input, output)
		}

		// 添加到结果列表
		mutex.Lock()
		results = append(results, result)
		mutex.Unlock()
	}

	// 并发或顺序处理
	if opts.Concurrent {
		for _, alg := range reversibleAlgorithms {
			wg.Add(1)
			go processAlgorithm(alg)
		}
	} else {
		for _, alg := range reversibleAlgorithms {
			wg.Add(1)
			processAlgorithm(alg)
		}
	}

	// 等待所有处理完成
	wg.Wait()

	// 按评分排序结果
	sort.Slice(results, func(i, j int) bool {
		// 首先按成功与否排序
		if results[i].Success != results[j].Success {
			return results[i].Success
		}
		// 然后按评分排序
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// 计算结果评分，用于排序
// 评分越高，表示结果越可能是正确的
func calculateScore(input, output []byte) int {
	score := 0
	
	// 检查输出是否为可打印ASCII字符
	printableCount := 0
	for _, b := range output {
		if b >= 32 && b <= 126 {
			printableCount++
		}
	}
	
	// 可打印字符比例
	printableRatio := float64(printableCount) / float64(len(output))
	if printableRatio > 0.8 {
		score += 50
	} else if printableRatio > 0.5 {
		score += 30
	}
	
	// 检查是否包含常见单词（简单启发式）
	outputStr := strings.ToLower(string(output))
	commonWords := []string{"the", "and", "for", "that", "this", "with", "from", "have"}
	for _, word := range commonWords {
		if strings.Contains(outputStr, word) {
			score += 10
		}
	}
	
	// 输出长度合理性
	inputLen := len(input)
	outputLen := len(output)
	ratio := float64(outputLen) / float64(inputLen)
	if ratio > 0.1 && ratio < 10 {
		score += 20
	}
	
	return score
}

// GetAlgorithmsByCategory 获取指定分类的所有算法
func (f *AlgorithmFactory) GetAlgorithmsByCategory(category string) []interface{} {
	algorithms := f.registry.ListByCategory(category)
	result := make([]interface{}, len(algorithms))
	for i, alg := range algorithms {
		result[i] = alg
	}
	return result
}

// GetAllAlgorithms 获取所有算法
func (f *AlgorithmFactory) GetAllAlgorithms() []interface{} {
	algorithms := f.registry.List()
	result := make([]interface{}, len(algorithms))
	for i, alg := range algorithms {
		result[i] = alg
	}
	return result
}

// GetAllCategories 获取所有分类
func (f *AlgorithmFactory) GetAllCategories() []string {
	return f.registry.GetCategories()
}