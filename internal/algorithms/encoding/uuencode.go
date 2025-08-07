package encoding

import (
	"context"
	"fmt"
	"strings"
)

// UUEncode UUEncode编码算法
type UUEncode struct{}

func NewUUEncode() *UUEncode {
	return &UUEncode{}
}

func (u *UUEncode) Name() string {
	return "uuencode"
}

func (u *UUEncode) Description() string {
	return "UUEncode编码算法，将二进制数据转换为ASCII文本，常用于邮件传输"
}

func (u *UUEncode) Category() string {
	return "encoding"
}

func (u *UUEncode) IsReversible() bool {
	return true
}

func (u *UUEncode) Aliases() []string {
	return []string{"uu", "uuenc"}
}

func (u *UUEncode) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result strings.Builder
		
		// 按每45字节一行处理
		for i := 0; i < len(input); i += 45 {
			end := i + 45
			if end > len(input) {
				end = len(input)
			}
			
			chunk := input[i:end]
			line := u.encodeLine(chunk)
			result.WriteString(line)
			result.WriteByte('\n')
		}
		
		return []byte(result.String()), nil
	}
}

func (u *UUEncode) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		lines := strings.Split(strings.TrimSpace(string(input)), "\n")
		var result []byte
		
		for _, line := range lines {
			if len(line) == 0 {
				continue
			}
			
			decoded, err := u.decodeLine(line)
			if err != nil {
				return nil, fmt.Errorf("failed to decode line: %w", err)
			}
			result = append(result, decoded...)
		}
		
		return result, nil
	}
}

func (u *UUEncode) encodeLine(data []byte) string {
	if len(data) == 0 {
		return string(rune(32)) // 长度为0的行
	}
	
	var result strings.Builder
	
	// 写入长度字符
	result.WriteByte(byte(len(data) + 32))
	
	// 按每3字节一组处理
	for i := 0; i < len(data); i += 3 {
		group := make([]byte, 3)
		groupLen := 0
		
		for j := 0; j < 3 && i+j < len(data); j++ {
			group[j] = data[i+j]
			groupLen++
		}
		
		// 转换为4个6位值
		val := (uint32(group[0]) << 16) | (uint32(group[1]) << 8) | uint32(group[2])
		
		for j := 0; j < 4; j++ {
			sixBit := (val >> (18 - j*6)) & 0x3F
			char := byte(sixBit + 32)
			if char == 32 {
				char = 96 // 空格用`替代
			}
			result.WriteByte(char)
		}
	}
	
	return result.String()
}

func (u *UUEncode) decodeLine(line string) ([]byte, error) {
	if len(line) == 0 {
		return []byte{}, nil
	}
	
	// 获取长度
	length := int(line[0]) - 32
	if length < 0 || length > 45 {
		return nil, fmt.Errorf("invalid line length: %d", length)
	}
	
	if length == 0 {
		return []byte{}, nil
	}
	
	data := line[1:]
	var result []byte
	
	// 按每4字符一组处理
	for i := 0; i < len(data); i += 4 {
		if i+4 > len(data) {
			break
		}
		
		group := data[i : i+4]
		var val uint32
		
		for j, char := range group {
			sixBit := int(char) - 32
			if char == 96 { // `字符
				sixBit = 0
			}
			if sixBit < 0 || sixBit > 63 {
				return nil, fmt.Errorf("invalid character: %c", char)
			}
			val |= uint32(sixBit) << (18 - j*6)
		}
		
		// 提取3个字节
		for j := 0; j < 3; j++ {
			if len(result) < length {
				result = append(result, byte(val>>(16-j*8)))
			}
		}
	}
	
	// 截取到正确长度
	if len(result) > length {
		result = result[:length]
	}
	
	return result, nil
}

// XXEncode XXEncode编码算法
type XXEncode struct{}

func NewXXEncode() *XXEncode {
	return &XXEncode{}
}

func (x *XXEncode) Name() string {
	return "xxencode"
}

func (x *XXEncode) Description() string {
	return "XXEncode编码算法，类似UUEncode但使用不同的字符集"
}

func (x *XXEncode) Category() string {
	return "encoding"
}

func (x *XXEncode) IsReversible() bool {
	return true
}

func (x *XXEncode) Aliases() []string {
	return []string{"xx", "xxenc"}
}

const xxencodeTable = "+-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func (x *XXEncode) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result strings.Builder
		
		// 按每45字节一行处理
		for i := 0; i < len(input); i += 45 {
			end := i + 45
			if end > len(input) {
				end = len(input)
			}
			
			chunk := input[i:end]
			line := x.encodeLine(chunk)
			result.WriteString(line)
			result.WriteByte('\n')
		}
		
		return []byte(result.String()), nil
	}
}

func (x *XXEncode) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		lines := strings.Split(strings.TrimSpace(string(input)), "\n")
		var result []byte
		
		for _, line := range lines {
			if len(line) == 0 {
				continue
			}
			
			decoded, err := x.decodeLine(line)
			if err != nil {
				return nil, fmt.Errorf("failed to decode line: %w", err)
			}
			result = append(result, decoded...)
		}
		
		return result, nil
	}
}

func (x *XXEncode) encodeLine(data []byte) string {
	if len(data) == 0 {
		return string(xxencodeTable[0]) // 长度为0的行
	}
	
	var result strings.Builder
	
	// 写入长度字符
	result.WriteByte(xxencodeTable[len(data)])
	
	// 按每3字节一组处理
	for i := 0; i < len(data); i += 3 {
		group := make([]byte, 3)
		
		for j := 0; j < 3 && i+j < len(data); j++ {
			group[j] = data[i+j]
		}
		
		// 转换为4个6位值
		val := (uint32(group[0]) << 16) | (uint32(group[1]) << 8) | uint32(group[2])
		
		for j := 0; j < 4; j++ {
			sixBit := (val >> (18 - j*6)) & 0x3F
			result.WriteByte(xxencodeTable[sixBit])
		}
	}
	
	return result.String()
}

func (x *XXEncode) decodeLine(line string) ([]byte, error) {
	if len(line) == 0 {
		return []byte{}, nil
	}
	
	// 获取长度
	lengthChar := line[0]
	length := strings.IndexByte(xxencodeTable, lengthChar)
	if length < 0 || length > 45 {
		return nil, fmt.Errorf("invalid line length character: %c", lengthChar)
	}
	
	if length == 0 {
		return []byte{}, nil
	}
	
	data := line[1:]
	var result []byte
	
	// 按每4字符一组处理
	for i := 0; i < len(data); i += 4 {
		if i+4 > len(data) {
			break
		}
		
		group := data[i : i+4]
		var val uint32
		
		for j, char := range group {
			sixBit := strings.IndexByte(xxencodeTable, byte(char))
			if sixBit < 0 {
				return nil, fmt.Errorf("invalid character: %c", char)
			}
			val |= uint32(sixBit) << (18 - j*6)
		}
		
		// 提取3个字节
		for j := 0; j < 3; j++ {
			if len(result) < length {
				result = append(result, byte(val>>(16-j*8)))
			}
		}
	}
	
	// 截取到正确长度
	if len(result) > length {
		result = result[:length]
	}
	
	return result, nil
}