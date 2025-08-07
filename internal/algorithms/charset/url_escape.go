package charset

import (
	"context"
	"net/url"
	"strings"
)

// URLEscape URL编码转义
type URLEscape struct{}

func NewURLEscape() *URLEscape {
	return &URLEscape{}
}

func (u *URLEscape) Name() string {
	return "url-escape"
}

func (u *URLEscape) Description() string {
	return "URL编码转义，将特殊字符转换为%XX格式"
}

func (u *URLEscape) Category() string {
	return "charset"
}

func (u *URLEscape) Aliases() []string {
	return []string{"urlencode", "urldecode", "url"}
}

func (u *URLEscape) IsReversible() bool {
	return true
}

// Encode 将文本转换为URL编码
func (u *URLEscape) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 使用标准库进行URL编码
		encoded := url.QueryEscape(string(input))
		
		// 处理空格字符，标准库会将空格编码为+，但在某些场景下需要%20
		encoded = strings.ReplaceAll(encoded, "+", "%20")
		
		return []byte(encoded), nil
	}
}

// Decode 将URL编码转换为原始文本
func (u *URLEscape) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		// 处理%20和+的情况，两者都可以表示空格
		text := string(input)
		
		// 先将%20转换为+，以便使用标准库解码
		text = strings.ReplaceAll(text, "%20", "+")
		
		// 使用标准库进行URL解码
		decoded, err := url.QueryUnescape(text)
		if err != nil {
			return nil, err
		}
		
		return []byte(decoded), nil
	}
}