package base

import (
	"context"
	"encoding/base32"
	"fmt"
	"strings"
)

// Base32Standard 标准Base32算法
type Base32Standard struct{}

func NewBase32Standard() *Base32Standard {
	return &Base32Standard{}
}

func (b *Base32Standard) Name() string {
	return "base32"
}

func (b *Base32Standard) Description() string {
	return "标准Base32编码算法，使用A-Z、2-7字符集"
}

func (b *Base32Standard) Category() string {
	return "base"
}

func (b *Base32Standard) Aliases() []string {
	return []string{"b32", "base32std"}
}

func (b *Base32Standard) IsReversible() bool {
	return true
}

func (b *Base32Standard) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := base32.StdEncoding.EncodeToString(input)
		return []byte(encoded), nil
	}
}

func (b *Base32Standard) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// 移除可能的空白字符
		cleanInput := strings.ReplaceAll(string(input), " ", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\n", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\r", "")
		
		decoded, err := base32.StdEncoding.DecodeString(cleanInput)
		if err != nil {
			return nil, fmt.Errorf("base32解码失败: %w", err)
		}
		return decoded, nil
	}
}

// Base32Hex Base32Hex算法
type Base32Hex struct{}

func NewBase32Hex() *Base32Hex {
	return &Base32Hex{}
}

func (b *Base32Hex) Name() string {
	return "base32hex"
}

func (b *Base32Hex) Description() string {
	return "Base32Hex编码算法，使用0-9、A-V字符集"
}

func (b *Base32Hex) Category() string {
	return "base"
}

func (b *Base32Hex) Aliases() []string {
	return []string{"b32hex", "base32-hex"}
}

func (b *Base32Hex) IsReversible() bool {
	return true
}

func (b *Base32Hex) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := base32.HexEncoding.EncodeToString(input)
		return []byte(encoded), nil
	}
}

func (b *Base32Hex) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// 移除可能的空白字符
		cleanInput := strings.ReplaceAll(string(input), " ", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\n", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\r", "")
		
		decoded, err := base32.HexEncoding.DecodeString(cleanInput)
		if err != nil {
			return nil, fmt.Errorf("base32hex解码失败: %w", err)
		}
		return decoded, nil
	}
}