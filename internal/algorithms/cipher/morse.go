package cipher

import (
	"context"
	"fmt"
	"strings"
)

// Morse 摩斯密码算法
type Morse struct{}

// 摩斯密码映射表
var morseCodeMap = map[rune]string{
	'A': ".-",   'B': "-...", 'C': "-.-.", 'D': "-..",  'E': ".",
	'F': "..-.", 'G': "--.",  'H': "....", 'I': "..",   'J': ".---",
	'K': "-.-",  'L': ".-..", 'M': "--",   'N': "-.",   'O': "---",
	'P': ".--.", 'Q': "--.-", 'R': ".-.",  'S': "...",  'T': "-",
	'U': "..-",  'V': "...-", 'W': ".--",  'X': "-..-", 'Y': "-.--",
	'Z': "--..",
	'0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
	'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
	'.': ".-.-.-", ',': "--..--", '?': "..--..", '\'': ".----.",
	'!': "-.-.--", '/': "-..-.", '(': "-.--.", ')': "-.--.-",
	'&': ".-...", ':': "---...", ';': "-.-.-.", '=': "-...-",
	'+': ".-.-.", '-': "-....-", '_': "..--.-", '"': ".-..-.",
	'$': "...-..-", '@': ".--.-.", ' ': "/",
}

// 反向映射表（用于解码）
var reverseMorseCodeMap map[string]rune

func init() {
	reverseMorseCodeMap = make(map[string]rune)
	for char, code := range morseCodeMap {
		reverseMorseCodeMap[code] = char
	}
}

func NewMorse() *Morse {
	return &Morse{}
}

func (m *Morse) Name() string {
	return "morse"
}

func (m *Morse) Description() string {
	return "摩斯密码，使用点(.)和划(-)表示字符，空格分隔字符，/表示单词分隔"
}

func (m *Morse) Category() string {
	return "cipher"
}

func (m *Morse) Aliases() []string {
	return []string{"morsecode", "morse-code", "dot-dash"}
}

func (m *Morse) IsReversible() bool {
	return true
}

func (m *Morse) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		text := strings.ToUpper(string(input))
		var result []string
		
		for _, char := range text {
			if code, exists := morseCodeMap[char]; exists {
				result = append(result, code)
			} else if char == ' ' {
				// 连续空格只添加一个单词分隔符
				if len(result) > 0 && result[len(result)-1] != "/" {
					result = append(result, "/")
				}
			} else {
				// 未知字符跳过或用特殊标记
				continue
			}
		}
		
		return []byte(strings.Join(result, " ")), nil
	}
}

func (m *Morse) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		text := strings.TrimSpace(string(input))
		codes := strings.Fields(text) // 按空格分割
		
		var result strings.Builder
		
		for _, code := range codes {
			if code == "/" {
				result.WriteRune(' ')
			} else if char, exists := reverseMorseCodeMap[code]; exists {
				result.WriteRune(char)
			} else {
				return nil, fmt.Errorf("摩斯密码解码失败: 无效的摩斯码 '%s'", code)
			}
		}
		
		return []byte(result.String()), nil
	}
}