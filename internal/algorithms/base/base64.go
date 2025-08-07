package base

import (
	"context"
	"encoding/base64"
	"fmt"
)

// Base64Standard 标准Base64算法
type Base64Standard struct{}

func NewBase64Standard() *Base64Standard {
	return &Base64Standard{}
}

func (b *Base64Standard) Name() string {
	return "base64"
}

func (b *Base64Standard) Description() string {
	return "标准Base64编码算法，使用A-Z、a-z、0-9、+、/字符集"
}

func (b *Base64Standard) Category() string {
	return "base"
}

func (b *Base64Standard) Aliases() []string {
	return []string{"b64", "base64std"}
}

func (b *Base64Standard) IsReversible() bool {
	return true
}

func (b *Base64Standard) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := base64.StdEncoding.EncodeToString(input)
		return []byte(encoded), nil
	}
}

func (b *Base64Standard) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		decoded, err := base64.StdEncoding.DecodeString(string(input))
		if err != nil {
			return nil, fmt.Errorf("base64解码失败: %w", err)
		}
		return decoded, nil
	}
}

// Base64URL URL安全的Base64算法
type Base64URL struct{}

func NewBase64URL() *Base64URL {
	return &Base64URL{}
}

func (b *Base64URL) Name() string {
	return "base64url"
}

func (b *Base64URL) Description() string {
	return "URL安全的Base64编码算法，使用A-Z、a-z、0-9、-、_字符集"
}

func (b *Base64URL) Category() string {
	return "base"
}

func (b *Base64URL) Aliases() []string {
	return []string{"b64url", "base64-url"}
}

func (b *Base64URL) IsReversible() bool {
	return true
}

func (b *Base64URL) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		encoded := base64.URLEncoding.EncodeToString(input)
		return []byte(encoded), nil
	}
}

func (b *Base64URL) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		decoded, err := base64.URLEncoding.DecodeString(string(input))
		if err != nil {
			return nil, fmt.Errorf("base64url解码失败: %w", err)
		}
		return decoded, nil
	}
}