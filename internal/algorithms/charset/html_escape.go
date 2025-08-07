package charset

import (
	"context"
	"html"
	"strings"
)

// HTMLEscape HTML编码转义
type HTMLEscape struct{}

func NewHTMLEscape() *HTMLEscape {
	return &HTMLEscape{}
}

func (h *HTMLEscape) Name() string {
	return "html-escape"
}

func (h *HTMLEscape) Description() string {
	return "HTML编码转义，将特殊字符转换为HTML实体"
}

func (h *HTMLEscape) Category() string {
	return "charset"
}

func (h *HTMLEscape) Aliases() []string {
	return []string{"htmlencode", "htmldecode", "html"}
}

func (h *HTMLEscape) IsReversible() bool {
	return true
}

// Encode 将文本转换为HTML实体编码
func (h *HTMLEscape) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 使用标准库进行HTML转义
		encoded := html.EscapeString(string(input))
		
		return []byte(encoded), nil
	}
}

// Decode 将HTML实体编码转换为原始文本
func (h *HTMLEscape) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 使用标准库进行HTML解码
		decoded := html.UnescapeString(string(input))
		
		// 处理一些额外的HTML实体
		decoded = strings.ReplaceAll(decoded, "&nbsp;", " ")
		
		return []byte(decoded), nil
	}
}