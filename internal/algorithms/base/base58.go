package base

import (
	"context"
	"fmt"
	"math/big"
	"strings"
)

const (
	// Base58 字符集（比特币风格）
	base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

// Base58 Base58算法
type Base58 struct{}

func NewBase58() *Base58 {
	return &Base58{}
}

func (b *Base58) Name() string {
	return "base58"
}

func (b *Base58) Description() string {
	return "Base58编码算法，常用于比特币地址编码"
}

func (b *Base58) Category() string {
	return "base"
}

func (b *Base58) Aliases() []string {
	return []string{"b58", "bitcoin"}
}

func (b *Base58) IsReversible() bool {
	return true
}

func (b *Base58) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 计算前导零的数量
		leadingZeros := 0
		for i := 0; i < len(input) && input[i] == 0; i++ {
			leadingZeros++
		}
		
		// 转换为大整数
		num := new(big.Int).SetBytes(input)
		
		// Base58编码
		var result []byte
		base := big.NewInt(58)
		zero := big.NewInt(0)
		
		for num.Cmp(zero) > 0 {
			mod := new(big.Int)
			num.DivMod(num, base, mod)
			result = append([]byte{base58Alphabet[mod.Int64()]}, result...)
		}
		
		// 添加前导零对应的'1'字符
		for i := 0; i < leadingZeros; i++ {
			result = append([]byte{'1'}, result...)
		}
		
		return result, nil
	}
}

func (b *Base58) Decode(ctx context.Context, input []byte) ([]byte, error) {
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
		
		// 计算前导'1'的数量
		leadingOnes := 0
		for i := 0; i < len(cleanInput) && cleanInput[i] == '1'; i++ {
			leadingOnes++
		}
		
		// 转换为大整数
		num := big.NewInt(0)
		base := big.NewInt(58)
		
		for _, char := range cleanInput {
			index := strings.IndexRune(base58Alphabet, char)
			if index == -1 {
				return nil, fmt.Errorf("base58解码失败: 无效字符 '%c'", char)
			}
			num.Mul(num, base)
			num.Add(num, big.NewInt(int64(index)))
		}
		
		// 转换为字节数组
		decoded := num.Bytes()
		
		// 添加前导零
		for i := 0; i < leadingOnes; i++ {
			decoded = append([]byte{0}, decoded...)
		}
		
		return decoded, nil
	}
}