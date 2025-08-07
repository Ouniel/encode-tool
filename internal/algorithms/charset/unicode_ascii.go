package charset

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// UnicodeASCII Unicode和ASCII之间的转换
type UnicodeASCII struct{}

func NewUnicodeASCII() *UnicodeASCII {
	return &UnicodeASCII{}
}

func (u *UnicodeASCII) Name() string {
	return "unicode-ascii"
}

func (u *UnicodeASCII) Description() string {
	return "Unicode和ASCII之间的转换，支持多种Unicode表示形式"
}

func (u *UnicodeASCII) Category() string {
	return "charset"
}

func (u *UnicodeASCII) Aliases() []string {
	return []string{"unicode", "ascii", "utf8"}
}

func (u *UnicodeASCII) IsReversible() bool {
	return true
}

// Encode 将普通文本转换为Unicode编码形式
func (u *UnicodeASCII) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result strings.Builder
		
		// 将每个字符转换为Unicode表示
		for _, r := range string(input) {
			// 对于ASCII可打印字符，保持原样
			if r >= 32 && r <= 126 {
				result.WriteRune(r)
			} else {
				// 对于其他字符，使用Unicode转义序列
				result.WriteString(fmt.Sprintf("\\u%04x", r))
			}
		}
		
		return []byte(result.String()), nil
	}
}

// Decode 将Unicode编码形式转换为普通文本
func (u *UnicodeASCII) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		text := string(input)
		var result strings.Builder
		
		// 查找并解析所有Unicode转义序列
		for i := 0; i < len(text); {
			// 检查是否是Unicode转义序列
			if i+1 < len(text) && text[i] == '\\' {
				if i+5 < len(text) && text[i+1] == 'u' {
					// \uXXXX 形式
					hexStr := text[i+2 : i+6]
					if val, err := strconv.ParseInt(hexStr, 16, 32); err == nil {
						result.WriteRune(rune(val))
						i += 6
						continue
					}
				} else if i+3 < len(text) && text[i+1] == 'x' {
					// \xXX 形式
					hexStr := text[i+2 : i+4]
					if val, err := strconv.ParseInt(hexStr, 16, 32); err == nil {
						result.WriteRune(rune(val))
						i += 4
						continue
					}
				} else if i+1 < len(text) && text[i+1] == 'n' {
					// \n 换行符
					result.WriteRune('\n')
					i += 2
					continue
				} else if i+1 < len(text) && text[i+1] == 't' {
					// \t 制表符
					result.WriteRune('\t')
					i += 2
					continue
				} else if i+1 < len(text) && text[i+1] == 'r' {
					// \r 回车符
					result.WriteRune('\r')
					i += 2
					continue
				} else if i+1 < len(text) && text[i+1] == '\\' {
					// \\ 反斜杠
					result.WriteRune('\\')
					i += 2
					continue
				}
			}
			
			// 处理普通字符
			r, size := utf8.DecodeRuneInString(text[i:])
			result.WriteRune(r)
			i += size
		}
		
		return []byte(result.String()), nil
	}
}