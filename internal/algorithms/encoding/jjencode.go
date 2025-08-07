package encoding

import (
	"context"
	"fmt"
	"strings"
)

// JJEncode JJEncode编码算法
type JJEncode struct{}

func NewJJEncode() *JJEncode {
	return &JJEncode{}
}

func (j *JJEncode) Name() string {
	return "jjencode"
}

func (j *JJEncode) Description() string {
	return "JJEncode编码，将JavaScript代码转换为难以阅读的形式"
}

func (j *JJEncode) Category() string {
	return "encoding"
}

func (j *JJEncode) Aliases() []string {
	return []string{"jj-encode", "jje"}
}

func (j *JJEncode) IsReversible() bool {
	return false // JJEncode解码需要JavaScript引擎执行，这里不实现解码功能
}

func (j *JJEncode) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		text := string(input)
		
		// JJEncode的基本字符
		gv := "$" // 可以使用其他字符，如_、~等
		
		// 构建JJEncode前缀
		var result strings.Builder
		result.WriteString(fmt.Sprintf("var %s=\"\", ", gv))
		
		// 添加JJEncode特征字符
		result.WriteString(fmt.Sprintf("%s_=\"constructor\", ", gv))
		result.WriteString(fmt.Sprintf("%s__=$.__%s_, ", gv, gv))
		result.WriteString(fmt.Sprintf("%s___=[]+\"\", ", gv))
		result.WriteString(fmt.Sprintf("%s=\"\\\\\" + \"\", ", gv))
		result.WriteString(fmt.Sprintf("%s$_=%s_[%s](\"return escape\")()(\"\\r\"), ", gv, gv, gv))
		result.WriteString(fmt.Sprintf("%s$$$_=%s_[%s], ", gv, gv, gv))
		result.WriteString(fmt.Sprintf("%s$$$$=(%s$=\"\")[%s_][%s_], ", gv, gv, gv, gv))
		
		// 编码输入文本 - 使用字符代码而不是直接字符串
		result.WriteString(fmt.Sprintf("%s=\"", gv))
		
		// 将每个字符转换为ASCII码，然后使用JJEncode的方式表示
		for i, char := range text {
			if i > 0 {
				result.WriteString("+")
			}
			// 使用String.fromCharCode方式编码字符
			result.WriteString(fmt.Sprintf("String.fromCharCode(%d)", int(char)))
		}
		result.WriteString("\", ")
		
		// 添加JJEncode执行代码
		result.WriteString(fmt.Sprintf("%s=%s_[%s](\"return eval\")()(%s)", gv, gv, gv, gv))
		
		return []byte(result.String()), nil
	}
}

func (j *JJEncode) Decode(ctx context.Context, input []byte) ([]byte, error) {
	return nil, fmt.Errorf("JJEncode解码需要JavaScript引擎执行，不支持直接解码")
}