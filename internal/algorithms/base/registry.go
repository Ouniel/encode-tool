package base

import (
	"github.com/encode-tool/encode-tool/internal/algorithms"
)

// RegisterAll 注册所有Base系列算法
func RegisterAll(registry *algorithms.Registry) {
	// Base16系列
	registry.Register(NewBase16())
	registry.Register(NewBase16Lower())
	
	// Base32系列
	registry.Register(NewBase32Standard())
	registry.Register(NewBase32Hex())
	
	// Base36系列
	registry.Register(NewBase36())
	
	// Base58系列
	registry.Register(NewBase58())
	
	// Base62系列
	registry.Register(NewBase62())
	
	// Base64系列
	registry.Register(NewBase64Standard())
	registry.Register(NewBase64URL())
	
	// Base85系列
	registry.Register(NewASCII85())
	registry.Register(NewZ85())
	
	// Base91系列
	registry.Register(NewBase91())
	
	// Base92系列
	registry.Register(NewBase92())
}

// GetAllAlgorithms 获取所有Base系列算法
func GetAllAlgorithms() []algorithms.Algorithm {
	var algs []algorithms.Algorithm
	
	// Base16系列
	algs = append(algs, NewBase16())
	algs = append(algs, NewBase16Lower())
	
	// Base32系列
	algs = append(algs, NewBase32Standard())
	algs = append(algs, NewBase32Hex())
	
	// Base36系列
	algs = append(algs, NewBase36())
	
	// Base58系列
	algs = append(algs, NewBase58())
	
	// Base62系列
	algs = append(algs, NewBase62())
	
	// Base64系列
	algs = append(algs, NewBase64Standard())
	algs = append(algs, NewBase64URL())
	
	// Base85系列
	algs = append(algs, NewASCII85())
	algs = append(algs, NewZ85())
	
	// Base91系列
	algs = append(algs, NewBase91())
	
	// Base92系列
	algs = append(algs, NewBase92())
	
	return algs
}
