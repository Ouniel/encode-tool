package encoding

import (
	"github.com/encode-tool/encode-tool/internal/algorithms"
)

// RegisterAll 注册所有编码算法
func RegisterAll(registry *algorithms.Registry) {
	// Quoted-Printable
	registry.Register(NewQuotedPrintable())
	
	// UUEncode系列
	registry.Register(NewUUEncode())
	registry.Register(NewXXEncode())
	
	// Punycode
	registry.Register(NewPunycode())
	
	// JSFuck
	registry.Register(NewJSFuck())
	
	// JJEncode
	registry.Register(NewJJEncode())
	
	// BrainFuck
	registry.Register(NewBrainFuck())
}

// GetAllAlgorithms 获取所有编码算法
func GetAllAlgorithms() []algorithms.Algorithm {
	var algs []algorithms.Algorithm
	
	// Quoted-Printable
	algs = append(algs, NewQuotedPrintable())
	
	// UUEncode系列
	algs = append(algs, NewUUEncode())
	algs = append(algs, NewXXEncode())
	
	// Punycode
	algs = append(algs, NewPunycode())
	
	// JSFuck
	algs = append(algs, NewJSFuck())
	
	// JJEncode
	algs = append(algs, NewJJEncode())
	
	// BrainFuck
	algs = append(algs, NewBrainFuck())
	
	return algs
}
