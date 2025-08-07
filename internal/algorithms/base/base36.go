package base

import (
	"context"
	"fmt"
	"math/big"
	"strings"
)

// Base36 Base36编码算法
type Base36 struct{}

func NewBase36() *Base36 {
	return &Base36{}
}

func (b *Base36) Name() string {
	return "base36"
}

func (b *Base36) Description() string {
	return "Base36编码算法，使用0-9、A-Z字符集，共36个字符"
}

func (b *Base36) Category() string {
	return "base"
}

func (b *Base36) IsReversible() bool {
	return true
}

func (b *Base36) Aliases() []string {
	return []string{"b36"}
}

func (b *Base36) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 将字节转换为大整数
		num := new(big.Int).SetBytes(input)
		
		// 转换为Base36
		result := strings.ToUpper(num.Text(36))
		return []byte(result), nil
	}
}

func (b *Base36) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 从Base36字符串解析大整数
		num, ok := new(big.Int).SetString(string(input), 36)
		if !ok {
			return nil, fmt.Errorf("invalid base36 input: %s", string(input))
		}
		
		return num.Bytes(), nil
	}
}

