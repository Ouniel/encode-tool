package charset

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Binary 二进制编码算法
type Binary struct{}

func NewBinary() *Binary {
	return &Binary{}
}

func (b *Binary) Name() string {
	return "binary"
}

func (b *Binary) Description() string {
	return "二进制编码，将字节转换为8位二进制表示，空格分隔"
}

func (b *Binary) Category() string {
	return "charset"
}

func (b *Binary) IsReversible() bool {
	return true
}

func (b *Binary) Aliases() []string {
	return []string{"bin", "binary-string"}
}

func (b *Binary) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []string
		for _, b := range input {
			result = append(result, fmt.Sprintf("%08b", b))
		}
		
		return []byte(strings.Join(result, " ")), nil
	}
}

func (b *Binary) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 清理输入，移除多余的空格
		cleaned := strings.TrimSpace(string(input))
		if cleaned == "" {
			return []byte{}, nil
		}
		
		// 分割二进制字符串
		parts := strings.Fields(cleaned)
		var result []byte
		
		for _, part := range parts {
			// 验证是否为有效的二进制字符串
			if len(part) != 8 {
				return nil, fmt.Errorf("invalid binary length: %s (expected 8 bits)", part)
			}
			
			for _, char := range part {
				if char != '0' && char != '1' {
					return nil, fmt.Errorf("invalid binary character: %c", char)
				}
			}
			
			// 转换为字节
			val, err := strconv.ParseUint(part, 2, 8)
			if err != nil {
				return nil, fmt.Errorf("failed to parse binary: %s", part)
			}
			
			result = append(result, byte(val))
		}
		
		return result, nil
	}
}

// Octal 八进制编码算法
type Octal struct{}

func NewOctal() *Octal {
	return &Octal{}
}

func (o *Octal) Name() string {
	return "octal"
}

func (o *Octal) Description() string {
	return "八进制编码，将字节转换为八进制表示，空格分隔"
}

func (o *Octal) Category() string {
	return "charset"
}

func (o *Octal) IsReversible() bool {
	return true
}

func (o *Octal) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []string
		for _, b := range input {
			result = append(result, fmt.Sprintf("%03o", b))
		}
		
		return []byte(strings.Join(result, " ")), nil
	}
}

func (o *Octal) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 清理输入
		cleaned := strings.TrimSpace(string(input))
		if cleaned == "" {
			return []byte{}, nil
		}
		
		// 分割八进制字符串
		parts := strings.Fields(cleaned)
		var result []byte
		
		for _, part := range parts {
			// 验证是否为有效的八进制字符串
			for _, char := range part {
				if char < '0' || char > '7' {
					return nil, fmt.Errorf("invalid octal character: %c", char)
				}
			}
			
			// 转换为字节
			val, err := strconv.ParseUint(part, 8, 8)
			if err != nil {
				return nil, fmt.Errorf("failed to parse octal: %s", part)
			}
			
			result = append(result, byte(val))
		}
		
		return result, nil
	}
}

// Decimal 十进制编码算法
type Decimal struct{}

func NewDecimal() *Decimal {
	return &Decimal{}
}

func (d *Decimal) Name() string {
	return "decimal"
}

func (d *Decimal) Description() string {
	return "十进制编码，将字节转换为十进制表示，空格分隔"
}

func (d *Decimal) Category() string {
	return "charset"
}

func (d *Decimal) IsReversible() bool {
	return true
}

func (d *Decimal) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result []string
		for _, b := range input {
			result = append(result, fmt.Sprintf("%d", b))
		}
		
		return []byte(strings.Join(result, " ")), nil
	}
}

func (d *Decimal) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 清理输入
		cleaned := strings.TrimSpace(string(input))
		if cleaned == "" {
			return []byte{}, nil
		}
		
		// 分割十进制字符串
		parts := strings.Fields(cleaned)
		var result []byte
		
		for _, part := range parts {
			// 转换为字节
			val, err := strconv.ParseUint(part, 10, 8)
			if err != nil {
				return nil, fmt.Errorf("failed to parse decimal: %s", part)
			}
			
			if val > 255 {
				return nil, fmt.Errorf("decimal value out of byte range: %d", val)
			}
			
			result = append(result, byte(val))
		}
		
		return result, nil
	}
}