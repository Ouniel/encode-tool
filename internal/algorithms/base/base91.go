package base

import (
	"context"
	"fmt"
	"strings"
)

const (
	// Base91字符集
	base91Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!#$%&()*+,./:;<=>?@[]^_`{|}~\""
)

// Base91 Base91算法
type Base91 struct{}

func NewBase91() *Base91 {
	return &Base91{}
}

func (b *Base91) Name() string {
	return "base91"
}

func (b *Base91) Description() string {
	return "Base91编码算法，使用91个ASCII字符，效率比Base64更高"
}

func (b *Base91) Category() string {
	return "base"
}

func (b *Base91) Aliases() []string {
	return []string{"b91"}
}

func (b *Base91) IsReversible() bool {
	return true
}

func (b *Base91) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []byte
		var accumulator uint32
		var bits int
		
		for _, b := range input {
			accumulator |= uint32(b) << bits
			bits += 8
			
			if bits > 13 {
				value := accumulator & 8191 // 2^13 - 1
				if value > 88 {
					accumulator >>= 13
					bits -= 13
				} else {
					value = accumulator & 16383 // 2^14 - 1
					accumulator >>= 14
					bits -= 14
				}
				result = append(result, base91Alphabet[value%91])
				result = append(result, base91Alphabet[value/91])
			}
		}
		
		if bits > 0 {
			result = append(result, base91Alphabet[accumulator%91])
			if bits > 7 || accumulator > 90 {
				result = append(result, base91Alphabet[accumulator/91])
			}
		}
		
		return result, nil
	}
}

func (b *Base91) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 移除空白字符
		cleanInput := strings.ReplaceAll(string(input), " ", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\n", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\r", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\t", "")
		
		// 创建解码表
		decodeTable := make([]int, 256)
		for i := range decodeTable {
			decodeTable[i] = -1
		}
		for i, char := range base91Alphabet {
			decodeTable[char] = i
		}
		
		var result []byte
		var accumulator uint32
		var bits int
		var value int = -1
		
		for _, char := range cleanInput {
			if char > 255 {
				return nil, fmt.Errorf("base91解码失败: 无效字符 '%c'", char)
			}
			
			index := decodeTable[char]
			if index == -1 {
				return nil, fmt.Errorf("base91解码失败: 无效字符 '%c'", char)
			}
			
			if value == -1 {
				value = index
			} else {
				value += index * 91
				accumulator |= uint32(value-1) << bits
				if value&8191 > 88 { // 2^13 - 1
					bits += 13
				} else {
					bits += 14
				}
				value = -1
				
				for bits > 7 {
					result = append(result, byte(accumulator&255))
					accumulator >>= 8
					bits -= 8
				}
			}
		}
		
		if value != -1 {
			accumulator |= uint32(value) << bits
			result = append(result, byte(accumulator&255))
		}
		
		return result, nil
	}
}