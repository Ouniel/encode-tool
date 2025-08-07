package base

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
)

// Base16 Base16/Hex算法
type Base16 struct{}

func NewBase16() *Base16 {
	return &Base16{}
}

func (b *Base16) Name() string {
	return "base16"
}

func (b *Base16) Description() string {
	return "Base16/Hex编码算法，使用0-9、A-F字符集"
}

func (b *Base16) Category() string {
	return "base"
}

func (b *Base16) Aliases() []string {
	return []string{"hex", "hexadecimal", "b16"}
}

func (b *Base16) IsReversible() bool {
	return true
}

func (b *Base16) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := hex.EncodeToString(input)
		return []byte(strings.ToUpper(encoded)), nil
	}
}

func (b *Base16) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// 移除可能的空白字符和分隔符
		cleanInput := strings.ReplaceAll(string(input), " ", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\n", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\r", "")
		cleanInput = strings.ReplaceAll(cleanInput, ":", "")
		cleanInput = strings.ReplaceAll(cleanInput, "-", "")
		cleanInput = strings.ReplaceAll(cleanInput, "0x", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\\x", "")
		
		decoded, err := hex.DecodeString(cleanInput)
		if err != nil {
			return nil, fmt.Errorf("base16解码失败: %w", err)
		}
		return decoded, nil
	}
}

// Base16Lower 小写Base16算法
type Base16Lower struct{}

func NewBase16Lower() *Base16Lower {
	return &Base16Lower{}
}

func (b *Base16Lower) Name() string {
	return "base16lower"
}

func (b *Base16Lower) Description() string {
	return "小写Base16/Hex编码算法，使用0-9、a-f字符集"
}

func (b *Base16Lower) Category() string {
	return "base"
}

func (b *Base16Lower) Aliases() []string {
	return []string{"hexlower", "hex-lower", "b16lower"}
}

func (b *Base16Lower) IsReversible() bool {
	return true
}

func (b *Base16Lower) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := hex.EncodeToString(input)
		return []byte(strings.ToLower(encoded)), nil
	}
}

func (b *Base16Lower) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// 移除可能的空白字符和分隔符
		cleanInput := strings.ReplaceAll(string(input), " ", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\n", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\r", "")
		cleanInput = strings.ReplaceAll(cleanInput, ":", "")
		cleanInput = strings.ReplaceAll(cleanInput, "-", "")
		cleanInput = strings.ReplaceAll(cleanInput, "0x", "")
		cleanInput = strings.ReplaceAll(cleanInput, "\\x", "")
		
		decoded, err := hex.DecodeString(cleanInput)
		if err != nil {
			return nil, fmt.Errorf("base16解码失败: %w", err)
		}
		return decoded, nil
	}
}