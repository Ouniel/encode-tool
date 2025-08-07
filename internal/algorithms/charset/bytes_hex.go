package charset

import (
	"context"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// BytesHex 字节和十六进制之间的转换
type BytesHex struct{}

func NewBytesHex() *BytesHex {
	return &BytesHex{}
}

func (b *BytesHex) Name() string {
	return "bytes-hex"
}

func (b *BytesHex) Description() string {
	return "字节和十六进制之间的转换，支持多种格式（连续、空格分隔、0x前缀等）"
}

func (b *BytesHex) Category() string {
	return "charset"
}

func (b *BytesHex) Aliases() []string {
	return []string{"hex", "bytes", "bin2hex", "hex2bin"}
}

func (b *BytesHex) IsReversible() bool {
	return true
}

// Encode 将字节数据转换为十六进制表示
func (b *BytesHex) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 使用标准库将字节转换为十六进制
		hexStr := hex.EncodeToString(input)
		
		// 格式化为空格分隔的形式，每两个字符一组
		var result strings.Builder
		for i := 0; i < len(hexStr); i += 2 {
			if i > 0 {
				result.WriteString(" ")
			}
			result.WriteString(hexStr[i : i+2])
		}
		
		return []byte(result.String()), nil
	}
}

// Decode 将十六进制表示转换为字节数据
func (b *BytesHex) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 处理输入的十六进制字符串
		hexStr := string(input)
		
		// 移除所有空格
		hexStr = strings.ReplaceAll(hexStr, " ", "")
		
		// 移除所有换行符
		hexStr = strings.ReplaceAll(hexStr, "\n", "")
		hexStr = strings.ReplaceAll(hexStr, "\r", "")
		
		// 处理带有0x前缀的十六进制
		re := regexp.MustCompile(`0x([0-9a-fA-F]{2})`)
		hexStr = re.ReplaceAllString(hexStr, "$1")
		
		// 处理带有\x前缀的十六进制
		re = regexp.MustCompile(`\\x([0-9a-fA-F]{2})`)
		hexStr = re.ReplaceAllString(hexStr, "$1")
		
		// 确保十六进制字符串长度是偶数
		if len(hexStr)%2 != 0 {
			return nil, fmt.Errorf("十六进制字符串长度必须是偶数")
		}
		
		// 解码十六进制字符串
		decoded, err := hex.DecodeString(hexStr)
		if err != nil {
			return nil, fmt.Errorf("解码十六进制字符串失败: %v", err)
		}
		
		return decoded, nil
	}
}