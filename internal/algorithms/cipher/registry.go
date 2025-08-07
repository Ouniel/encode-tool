package cipher

import (
	"github.com/encode-tool/encode-tool/internal/algorithms"
)

// RegisterAll 注册所有密码算法
func RegisterAll(registry *algorithms.Registry) {
	// 栅栏密码系列
	registry.Register(NewRailFence3())
	registry.Register(NewRailFence4())
	registry.Register(NewRailFence5())
	
	// 摩斯密码
	registry.Register(NewMorse())
	
	// 培根密码系列
	registry.Register(NewBacon())
	registry.Register(NewBaconBinary())
	
	// ROT系列密码
	registry.Register(NewROT13())
	registry.Register(NewROT47())
	
	// 凯撒密码
	registry.Register(NewCaesar3())
	
	// 维吉尼亚密码
	registry.Register(NewVigenereDefault())
}

// GetAllAlgorithms 获取所有密码算法
func GetAllAlgorithms() []algorithms.Algorithm {
	var algs []algorithms.Algorithm
	
	// 栅栏密码系列
	algs = append(algs, NewRailFence3())
	algs = append(algs, NewRailFence4())
	algs = append(algs, NewRailFence5())
	
	// 摩斯密码
	algs = append(algs, NewMorse())
	
	// 培根密码系列
	algs = append(algs, NewBacon())
	algs = append(algs, NewBaconBinary())
	
	// ROT系列密码
	algs = append(algs, NewROT13())
	algs = append(algs, NewROT47())
	
	// 凯撒密码
	algs = append(algs, NewCaesar3())
	
	// 维吉尼亚密码
	algs = append(algs, NewVigenereDefault())
	
	return algs
}
