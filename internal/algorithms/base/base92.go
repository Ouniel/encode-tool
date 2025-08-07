package base

import (
	"context"
	"fmt"
	"strings"
)

const (
	// Base92字符集（排除了一些在某些系统中可能有问题的字符）
	base92Alphabet = "!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_abcdefghijklmnopqrstuvwxyz{|}~"
)

// Base92 Base92算法
type Base92 struct{}

func NewBase92() *Base92 {
	return &Base92{}
}

func (b *Base92) Name() string {
	return "base92"
}

func (b *Base92) Description() string {
	return "Base92编码算法，使用92个可打印ASCII字符"
}

func (b *Base92) Category() string {
	return "base"
}

func (b *Base92) Aliases() []string {
	return []string{"b92"}
}

func (b *Base92) IsReversible() bool {
	return true
}

func (b *Base92) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []byte
		var accumulator uint64
		var bits int
		
		for _, b := range input {
			accumulator = (accumulator << 8) | uint64(b)
			bits += 8
			
			for bits >= 13 {
				bits -= 13
				index := (accumulator >> bits) & 0x1FFF // 2^13 - 1 = 8191
				if index < 8464 { // 92^2 = 8464
					result = append(result, base92Alphabet[index%92])
					result = append(result, base92Alphabet[index/92])
				} else {
					bits += 13
					bits -= 14
					index = (accumulator >> bits) & 0x3FFF // 2^14 - 1 = 16383
					result = append(result, base92Alphabet[index%92])
					result = append(result, base92Alphabet[(index/92)%92])
					result = append(result, base92Alphabet[index/(92*92)])
				}
				accumulator &= (1 << bits) - 1
			}
		}
		
		if bits > 0 {
			accumulator <<= (13 - bits)
			result = append(result, base92Alphabet[accumulator%92])
			if accumulator >= 92 {
				result = append(result, base92Alphabet[accumulator/92])
			}
		}
		
		return result, nil
	}
}

func (b *Base92) Decode(ctx context.Context, input []byte) ([]byte, error) {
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
		for i, char := range base92Alphabet {
			decodeTable[char] = i
		}
		
		var result []byte
		var accumulator uint64
		var bits int
		
		i := 0
		for i < len(cleanInput) {
			if cleanInput[i] > 255 {
				return nil, fmt.Errorf("base92解码失败: 无效字符 '%c'", cleanInput[i])
			}
			
			index1 := decodeTable[cleanInput[i]]
			if index1 == -1 {
				return nil, fmt.Errorf("base92解码失败: 无效字符 '%c'", cleanInput[i])
			}
			
			if i+1 >= len(cleanInput) {
				// 最后一个字符
				accumulator = (accumulator << 13) | uint64(index1)
				bits += 13
				break
			}
			
			index2 := decodeTable[cleanInput[i+1]]
			if index2 == -1 {
				return nil, fmt.Errorf("base92解码失败: 无效字符 '%c'", cleanInput[i+1])
			}
			
			value := index1 + index2*92
			
			if value < 8464 { // 92^2
				accumulator = (accumulator << 13) | uint64(value)
				bits += 13
				i += 2
			} else {
				if i+2 >= len(cleanInput) {
					return nil, fmt.Errorf("base92解码失败: 不完整的三字符组")
				}
				
				index3 := decodeTable[cleanInput[i+2]]
				if index3 == -1 {
					return nil, fmt.Errorf("base92解码失败: 无效字符 '%c'", cleanInput[i+2])
				}
				
				value = index1 + index2*92 + index3*92*92
				accumulator = (accumulator << 14) | uint64(value)
				bits += 14
				i += 3
			}
			
			for bits >= 8 {
				bits -= 8
				result = append(result, byte((accumulator>>bits)&0xFF))
				accumulator &= (1 << bits) - 1
			}
		}
		
		return result, nil
	}
}