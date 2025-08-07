package base

import (
	"context"
	"fmt"
	"strings"
)

const (
	// ASCII85字符集
	ascii85Alphabet = "!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstu"
	// Z85字符集 (ZeroMQ Base85)
	z85Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ.-:+=^!/*?&<>()[]{}@%$#"
)

// ASCII85 ASCII85算法
type ASCII85 struct{}

func NewASCII85() *ASCII85 {
	return &ASCII85{}
}

func (a *ASCII85) Name() string {
	return "ascii85"
}

func (a *ASCII85) Description() string {
	return "ASCII85编码算法，也称为Base85，使用85个ASCII字符"
}

func (a *ASCII85) Category() string {
	return "base"
}

func (a *ASCII85) Aliases() []string {
	return []string{"base85", "a85"}
}

func (a *ASCII85) IsReversible() bool {
	return true
}

func (a *ASCII85) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []byte
		
		// 处理每4个字节为一组
		for i := 0; i < len(input); i += 4 {
			// 获取当前组的字节
			group := make([]byte, 4)
			groupLen := 0
			for j := 0; j < 4 && i+j < len(input); j++ {
				group[j] = input[i+j]
				groupLen++
			}
			
			// 转换为32位整数
			var value uint32
			for j := 0; j < 4; j++ {
				value = value<<8 + uint32(group[j])
			}
			
			// 特殊情况：全零组编码为'z'
			if value == 0 && groupLen == 4 {
				result = append(result, 'z')
				continue
			}
			
			// 转换为Base85
			encoded := make([]byte, 5)
			for j := 4; j >= 0; j-- {
				encoded[j] = ascii85Alphabet[value%85]
				value /= 85
			}
			
			// 根据实际字节数调整输出长度
			outputLen := groupLen + 1
			result = append(result, encoded[:outputLen]...)
		}
		
		return result, nil
	}
}

func (a *ASCII85) Decode(ctx context.Context, input []byte) ([]byte, error) {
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
		
		var result []byte
		
		for i := 0; i < len(cleanInput); {
			// 处理特殊字符'z'（表示4个零字节）
			if cleanInput[i] == 'z' {
				result = append(result, 0, 0, 0, 0)
				i++
				continue
			}
			
			// 获取5个字符组
			group := make([]byte, 5)
			groupLen := 0
			for j := 0; j < 5 && i+j < len(cleanInput); j++ {
				char := cleanInput[i+j]
				index := strings.IndexByte(ascii85Alphabet, char)
				if index == -1 {
					return nil, fmt.Errorf("ascii85解码失败: 无效字符 '%c'", char)
				}
				group[j] = byte(index)
				groupLen++
			}
			
			// 转换为32位整数
			var value uint32
			for j := 0; j < groupLen; j++ {
				value = value*85 + uint32(group[j])
			}
			
			// 转换为字节
			decoded := make([]byte, 4)
			for j := 3; j >= 0; j-- {
				decoded[j] = byte(value & 0xFF)
				value >>= 8
			}
			
			// 根据实际字符数调整输出长度
			outputLen := groupLen - 1
			if outputLen > 0 {
				result = append(result, decoded[:outputLen]...)
			}
			
			i += groupLen
		}
		
		return result, nil
	}
}

// Z85 ZeroMQ Base85算法
type Z85 struct{}

func NewZ85() *Z85 {
	return &Z85{}
}

func (z *Z85) Name() string {
	return "z85"
}

func (z *Z85) Description() string {
	return "ZeroMQ Base85编码算法，使用85个字符的特定字符集"
}

func (z *Z85) Category() string {
	return "base"
}

func (z *Z85) Aliases() []string {
	return []string{"zeromq85", "zmq85"}
}

func (z *Z85) IsReversible() bool {
	return true
}

func (z *Z85) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// Z85要求输入长度必须是4的倍数
		if len(input)%4 != 0 {
			return nil, fmt.Errorf("z85编码失败: 输入长度必须是4的倍数")
		}
		
		var result []byte
		
		// 处理每4个字节为一组
		for i := 0; i < len(input); i += 4 {
			// 转换为32位整数（大端序）
			var value uint32
			for j := 0; j < 4; j++ {
				value = value<<8 + uint32(input[i+j])
			}
			
			// 转换为Z85
			encoded := make([]byte, 5)
			for j := 4; j >= 0; j-- {
				encoded[j] = z85Alphabet[value%85]
				value /= 85
			}
			
			result = append(result, encoded...)
		}
		
		return result, nil
	}
}

func (z *Z85) Decode(ctx context.Context, input []byte) ([]byte, error) {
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
		
		// Z85要求输入长度必须是5的倍数
		if len(cleanInput)%5 != 0 {
			return nil, fmt.Errorf("z85解码失败: 输入长度必须是5的倍数")
		}
		
		var result []byte
		
		// 处理每5个字符为一组
		for i := 0; i < len(cleanInput); i += 5 {
			// 转换为32位整数
			var value uint32
			for j := 0; j < 5; j++ {
				char := cleanInput[i+j]
				index := strings.IndexByte(z85Alphabet, char)
				if index == -1 {
					return nil, fmt.Errorf("z85解码失败: 无效字符 '%c'", char)
				}
				value = value*85 + uint32(index)
			}
			
			// 转换为字节（大端序）
			decoded := make([]byte, 4)
			for j := 3; j >= 0; j-- {
				decoded[j] = byte(value & 0xFF)
				value >>= 8
			}
			
			result = append(result, decoded...)
		}
		
		return result, nil
	}
}