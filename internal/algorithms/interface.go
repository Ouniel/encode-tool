package algorithms

import (
	"context"
	"time"
)

// Algorithm 定义编解码算法的通用接口
type Algorithm interface {
	// Name 返回算法名称
	Name() string
	
	// Description 返回算法描述
	Description() string
	
	// Encode 编码操作
	Encode(ctx context.Context, input []byte) ([]byte, error)
	
	// Decode 解码操作
	Decode(ctx context.Context, input []byte) ([]byte, error)
	
	// IsReversible 是否可逆（某些算法可能只支持单向）
	IsReversible() bool
	
	// Category 算法分类
	Category() string
	
	// Aliases 算法别名
	Aliases() []string
}

// Result 处理结果
type Result struct {
	Algorithm   string        `json:"algorithm"`
	Category    string        `json:"category"`
	Input       string        `json:"input"`
	Output      string        `json:"output"`
	Success     bool          `json:"success"`
	Error       string        `json:"error,omitempty"`
	ProcessTime time.Duration `json:"process_time"`
	InputSize   int           `json:"input_size"`
	OutputSize  int           `json:"output_size"`
}

// ProcessOptions 处理选项
type ProcessOptions struct {
	Timeout     time.Duration
	MaxSize     int64
	Concurrent  bool
	ShowDetails bool
}

// Registry 算法注册表
type Registry struct {
	algorithms map[string]Algorithm
	aliases    map[string]string
}

// NewRegistry 创建新的算法注册表
func NewRegistry() *Registry {
	return &Registry{
		algorithms: make(map[string]Algorithm),
		aliases:    make(map[string]string),
	}
}

// Register 注册算法
func (r *Registry) Register(alg Algorithm) {
	name := alg.Name()
	r.algorithms[name] = alg
	
	// 注册别名
	for _, alias := range alg.Aliases() {
		r.aliases[alias] = name
	}
}

// Get 获取算法
func (r *Registry) Get(name string) (Algorithm, bool) {
	// 先尝试直接获取
	if alg, exists := r.algorithms[name]; exists {
		return alg, true
	}
	
	// 再尝试通过别名获取
	if realName, exists := r.aliases[name]; exists {
		if alg, exists := r.algorithms[realName]; exists {
			return alg, true
		}
	}
	
	return nil, false
}

// List 列出所有算法
func (r *Registry) List() []Algorithm {
	var algorithms []Algorithm
	for _, alg := range r.algorithms {
		algorithms = append(algorithms, alg)
	}
	return algorithms
}

// ListByCategory 按分类列出算法
func (r *Registry) ListByCategory(category string) []Algorithm {
	var algorithms []Algorithm
	for _, alg := range r.algorithms {
		if alg.Category() == category {
			algorithms = append(algorithms, alg)
		}
	}
	return algorithms
}

// GetCategories 获取所有分类
func (r *Registry) GetCategories() []string {
	categories := make(map[string]bool)
	for _, alg := range r.algorithms {
		categories[alg.Category()] = true
	}
	
	var result []string
	for category := range categories {
		result = append(result, category)
	}
	return result
}

// Count 获取算法总数
func (r *Registry) Count() int {
	return len(r.algorithms)
}