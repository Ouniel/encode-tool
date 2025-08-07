package charset

import (
	"github.com/encode-tool/encode-tool/internal/algorithms"
)

// 确保所有字符编码转换算法都实现了Algorithm接口
var _ algorithms.Algorithm = (*UnicodeASCII)(nil)
var _ algorithms.Algorithm = (*BytesHex)(nil)
var _ algorithms.Algorithm = (*URLEscape)(nil)
var _ algorithms.Algorithm = (*HTMLEscape)(nil)
var _ algorithms.Algorithm = (*Binary)(nil)

// RegisterAll 注册所有字符编码转换算法
func RegisterAll(registry *algorithms.Registry) {
	// Unicode/ASCII转换
	registry.Register(NewUnicodeASCII())
	
	// Bytes/Hex转换
	registry.Register(NewBytesHex())
	
	// Binary转换
	registry.Register(NewBinary())
	
	// URL转义
	registry.Register(NewURLEscape())
	
	// HTML转义
	registry.Register(NewHTMLEscape())
}

// GetAllAlgorithms 获取所有字符编码转换算法
func GetAllAlgorithms() []algorithms.Algorithm {
	var algs []algorithms.Algorithm
	
	// Unicode/ASCII转换
	algs = append(algs, NewUnicodeASCII())
	
	// Bytes/Hex转换
	algs = append(algs, NewBytesHex())
	
	// Binary转换
	algs = append(algs, NewBinary())
	
	// URL转义
	algs = append(algs, NewURLEscape())
	
	// HTML转义
	algs = append(algs, NewHTMLEscape())
	
	return algs
}
