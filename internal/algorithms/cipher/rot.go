package cipher

import (
	"context"
	"fmt"
	"strings"
)

// ROT13 ROT13密码算法
type ROT13 struct{}

func NewROT13() *ROT13 {
	return &ROT13{}
}

func (r *ROT13) Name() string {
	return "rot13"
}

func (r *ROT13) Description() string {
	return "ROT13密码，将字母向后移动13位，数字和特殊字符保持不变"
}

func (r *ROT13) Category() string {
	return "cipher"
}

func (r *ROT13) IsReversible() bool {
	return true
}

func (r *ROT13) Aliases() []string {
	return []string{"rot-13", "caesar13"}
}

func (r *ROT13) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return r.transform(input), nil
	}
}

func (r *ROT13) Decode(ctx context.Context, input []byte) ([]byte, error) {
	// ROT13是自逆的，编码和解码相同
	return r.Encode(ctx, input)
}

func (r *ROT13) transform(input []byte) []byte {
	result := make([]byte, len(input))
	for i, b := range input {
		switch {
		case b >= 'A' && b <= 'Z':
			result[i] = 'A' + (b-'A'+13)%26
		case b >= 'a' && b <= 'z':
			result[i] = 'a' + (b-'a'+13)%26
		default:
			result[i] = b
		}
	}
	return result
}

// ROT47 ROT47密码算法
type ROT47 struct{}

func NewROT47() *ROT47 {
	return &ROT47{}
}

func (r *ROT47) Name() string {
	return "rot47"
}

func (r *ROT47) Description() string {
	return "ROT47密码，将ASCII 33-126范围内的字符向后移动47位"
}

func (r *ROT47) Category() string {
	return "cipher"
}

func (r *ROT47) IsReversible() bool {
	return true
}

func (r *ROT47) Aliases() []string {
	return []string{"rot-47"}
}

func (r *ROT47) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return r.transform(input), nil
	}
}

func (r *ROT47) Decode(ctx context.Context, input []byte) ([]byte, error) {
	// ROT47是自逆的，编码和解码相同
	return r.Encode(ctx, input)
}

func (r *ROT47) transform(input []byte) []byte {
	result := make([]byte, len(input))
	for i, b := range input {
		if b >= 33 && b <= 126 {
			result[i] = 33 + (b-33+47)%94
		} else {
			result[i] = b
		}
	}
	return result
}

// Caesar 凯撒密码算法
type Caesar struct {
	shift int
}

func NewCaesar(shift int) *Caesar {
	return &Caesar{shift: shift}
}

func NewCaesar3() *Caesar {
	return NewCaesar(3)
}

func (c *Caesar) Name() string {
	return fmt.Sprintf("caesar%d", c.shift)
}

func (c *Caesar) Description() string {
	return fmt.Sprintf("凯撒密码，将字母向后移动%d位", c.shift)
}

func (c *Caesar) Category() string {
	return "cipher"
}

func (c *Caesar) IsReversible() bool {
	return true
}

func (c *Caesar) Aliases() []string {
	return []string{"caesar", "shift"}
}

func (c *Caesar) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return c.transform(input, c.shift), nil
	}
}

func (c *Caesar) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return c.transform(input, -c.shift), nil
	}
}

func (c *Caesar) transform(input []byte, shift int) []byte {
	result := make([]byte, len(input))
	for i, b := range input {
		switch {
		case b >= 'A' && b <= 'Z':
			result[i] = 'A' + byte((int(b-'A')+shift+26)%26)
		case b >= 'a' && b <= 'z':
			result[i] = 'a' + byte((int(b-'a')+shift+26)%26)
		default:
			result[i] = b
		}
	}
	return result
}

// Vigenere 维吉尼亚密码算法
type Vigenere struct {
	key string
}

func NewVigenere(key string) *Vigenere {
	return &Vigenere{key: strings.ToUpper(key)}
}

func NewVigenereDefault() *Vigenere {
	return NewVigenere("KEY")
}

func (v *Vigenere) Name() string {
	return "vigenere"
}

func (v *Vigenere) Description() string {
	return fmt.Sprintf("维吉尼亚密码，使用密钥'%s'进行多表替换加密", v.key)
}

func (v *Vigenere) Category() string {
	return "cipher"
}

func (v *Vigenere) IsReversible() bool {
	return true
}

func (v *Vigenere) Aliases() []string {
	return []string{"vigenere", "polyalphabetic"}
}

func (v *Vigenere) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(v.key) == 0 {
			return nil, fmt.Errorf("vigenere key cannot be empty")
		}
		return v.transform(input, false), nil
	}
}

func (v *Vigenere) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(v.key) == 0 {
			return nil, fmt.Errorf("vigenere key cannot be empty")
		}
		return v.transform(input, true), nil
	}
}

func (v *Vigenere) transform(input []byte, decode bool) []byte {
	result := make([]byte, len(input))
	keyIndex := 0
	
	for i, b := range input {
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
			keyChar := v.key[keyIndex%len(v.key)]
			shift := int(keyChar - 'A')
			
			if decode {
				shift = -shift
			}
			
			switch {
			case b >= 'A' && b <= 'Z':
				result[i] = 'A' + byte((int(b-'A')+shift+26)%26)
			case b >= 'a' && b <= 'z':
				result[i] = 'a' + byte((int(b-'a')+shift+26)%26)
			}
			keyIndex++
		} else {
			result[i] = b
		}
	}
	return result
}