package base

import (
	"context"
	"fmt"
	"math/big"
	"strings"
)

// Base62 Base62编码算法
type Base62 struct{}

func NewBase62() *Base62 {
	return &Base62{}
}

func (b *Base62) Name() string {
	return "base62"
}

func (b *Base62) Description() string {
	return "Base62编码算法，使用0-9、A-Z、a-z字符集，常用于短URL生成"
}

func (b *Base62) Category() string {
	return "base"
}

func (b *Base62) IsReversible() bool {
	return true
}

func (b *Base62) Aliases() []string {
	return []string{"b62"}
}

const base62Charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func (b *Base62) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 将字节数组转换为大整数
		num := new(big.Int).SetBytes(input)
		
		if num.Cmp(big.NewInt(0)) == 0 {
			return []byte("0"), nil
		}
		
		var result strings.Builder
		base := big.NewInt(62)
		
		for num.Cmp(big.NewInt(0)) > 0 {
			remainder := new(big.Int)
			num.DivMod(num, base, remainder)
			result.WriteByte(base62Charset[remainder.Int64()])
		}
		
		// 反转结果
		encoded := result.String()
		runes := []rune(encoded)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		
		return []byte(string(runes)), nil
	}
}

func (b *Base62) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		str := string(input)
		if str == "" {
			return []byte{}, nil
		}
		
		num := big.NewInt(0)
		base := big.NewInt(62)
		
		for _, char := range str {
			index := strings.IndexRune(base62Charset, char)
			if index == -1 {
				return nil, fmt.Errorf("invalid character in Base62 string: %c", char)
			}
			
			num.Mul(num, base)
			num.Add(num, big.NewInt(int64(index)))
		}
		
		return num.Bytes(), nil
	}
}