package cipher

import (
	"context"
	"strings"
)

// Atbash Atbash密码算法
type Atbash struct{}

func NewAtbash() *Atbash {
	return &Atbash{}
}

func (a *Atbash) Name() string {
	return "atbash"
}

func (a *Atbash) Description() string {
	return "Atbash密码，将字母表反转（A对应Z，B对应Y，以此类推）"
}

func (a *Atbash) Category() string {
	return "cipher"
}

func (a *Atbash) Aliases() []string {
	return []string{"atbash-cipher", "reverse-alphabet"}
}

func (a *Atbash) IsReversible() bool {
	return true
}

func (a *Atbash) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		text := string(input)
		var result strings.Builder
		
		for _, char := range text {
			if char >= 'A' && char <= 'Z' {
				// 大写字母：A(65) -> Z(90), B(66) -> Y(89), ...
				result.WriteRune('Z' - (char - 'A'))
			} else if char >= 'a' && char <= 'z' {
				// 小写字母：a(97) -> z(122), b(98) -> y(121), ...
				result.WriteRune('z' - (char - 'a'))
			} else {
				// 非字母字符保持不变
				result.WriteRune(char)
			}
		}
		
		return []byte(result.String()), nil
	}
}

func (a *Atbash) Decode(ctx context.Context, input []byte) ([]byte, error) {
	// Atbash密码是自反的，编码和解码操作相同
	return a.Encode(ctx, input)
}