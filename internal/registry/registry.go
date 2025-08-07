package registry

import (
	"github.com/encode-tool/encode-tool/internal/algorithms"
	"github.com/encode-tool/encode-tool/internal/algorithms/base"
	"github.com/encode-tool/encode-tool/internal/algorithms/charset"
	"github.com/encode-tool/encode-tool/internal/algorithms/cipher"
	"github.com/encode-tool/encode-tool/internal/algorithms/encoding"
)

// GlobalRegistry 全局算法注册表
var GlobalRegistry *algorithms.Registry

// InitRegistry 初始化全局注册表
func InitRegistry() *algorithms.Registry {
	if GlobalRegistry == nil {
		GlobalRegistry = algorithms.NewRegistry()
		RegisterAllAlgorithms(GlobalRegistry)
	}
	return GlobalRegistry
}

// RegisterAllAlgorithms 注册所有算法到注册表
func RegisterAllAlgorithms(registry *algorithms.Registry) {
	// 注册Base系列算法
	base.RegisterAll(registry)
	
	// 注册密码算法
	cipher.RegisterAll(registry)
	
	// 注册编码算法
	encoding.RegisterAll(registry)
	
	// 注册字符编码转换算法
	charset.RegisterAll(registry)
}

// GetAllAlgorithms 获取所有算法
func GetAllAlgorithms() []algorithms.Algorithm {
	var algs []algorithms.Algorithm
	
	// 获取Base系列算法
	algs = append(algs, base.GetAllAlgorithms()...)
	
	// 获取密码算法
	algs = append(algs, cipher.GetAllAlgorithms()...)
	
	// 获取编码算法
	algs = append(algs, encoding.GetAllAlgorithms()...)
	
	// 获取字符编码转换算法
	algs = append(algs, charset.GetAllAlgorithms()...)
	
	return algs
}