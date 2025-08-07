package encoding

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Punycode Punycode编码算法
type Punycode struct{}

func NewPunycode() *Punycode {
	return &Punycode{}
}

func (p *Punycode) Name() string {
	return "punycode"
}

func (p *Punycode) Description() string {
	return "Punycode编码算法，用于国际化域名编码，将Unicode字符转换为ASCII"
}

func (p *Punycode) Category() string {
	return "encoding"
}

func (p *Punycode) IsReversible() bool {
	return true
}

func (p *Punycode) Aliases() []string {
	return []string{"puny", "idn"}
}

// Punycode参数
const (
	base         = 36
	tmin         = 1
	tmax         = 26
	skew         = 38
	damp         = 700
	initialBias  = 72
	initialN     = 128
	delimiter    = '-'
)

func (p *Punycode) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		str := string(input)
		if !utf8.ValidString(str) {
			return nil, fmt.Errorf("invalid UTF-8 input")
		}
		
		encoded, err := p.encode(str)
		if err != nil {
			return nil, err
		}
		
		return []byte(encoded), nil
	}
}

func (p *Punycode) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		decoded, err := p.decode(string(input))
		if err != nil {
			return nil, err
		}
		
		return []byte(decoded), nil
	}
}

func (p *Punycode) encode(input string) (string, error) {
	runes := []rune(input)
	n := initialN
	delta := 0
	bias := initialBias
	
	// 提取基本字符（ASCII）
	var basic []rune
	for _, r := range runes {
		if r < 0x80 {
			basic = append(basic, r)
		}
	}
	
	output := string(basic)
	h := len(basic)
	b := h
	
	// 如果有基本字符，添加分隔符
	if b > 0 {
		output += string(delimiter)
	}
	
	// 处理非基本字符
	for h < len(runes) {
		// 找到最小的非基本字符
		m := 0x10FFFF
		for _, r := range runes {
			if int(r) >= n && int(r) < m {
				m = int(r)
			}
		}
		
		// 增加delta
		delta += (m - n) * (h + 1)
		n = m
		
		for _, r := range runes {
			if int(r) < n {
				delta++
			} else if int(r) == n {
				// 编码delta
				q := delta
				for k := base; ; k += base {
					t := k - bias
					if t < tmin {
						t = tmin
					} else if t > tmax {
						t = tmax
					}
					
					if q < t {
						break
					}
					
					output += string(rune(digitToChar(t + (q-t)%(base-t))))
					q = (q - t) / (base - t)
				}
				
				output += string(rune(digitToChar(q)))
				bias = p.adapt(delta, h+1, h == b)
				delta = 0
				h++
			}
		}
		
		delta++
		n++
	}
	
	return output, nil
}

func (p *Punycode) decode(input string) (string, error) {
	n := initialN
	i := 0
	bias := initialBias
	
	// 分离基本字符和编码部分
	delimiterPos := strings.LastIndex(input, string(delimiter))
	var basic string
	var encoded string
	
	if delimiterPos >= 0 {
		basic = input[:delimiterPos]
		encoded = input[delimiterPos+1:]
	} else {
		encoded = input
	}
	
	// 验证基本字符都是ASCII
	for _, r := range basic {
		if r >= 0x80 {
			return "", fmt.Errorf("non-ASCII character in basic part")
		}
	}
	
	output := []rune(basic)
	
	// 解码非基本字符
	pos := 0
	for pos < len(encoded) {
		oldi := i
		w := 1
		
		for k := base; ; k += base {
			if pos >= len(encoded) {
				return "", fmt.Errorf("incomplete encoded sequence")
			}
			
			digit := charToDigit(rune(encoded[pos]))
			if digit < 0 {
				return "", fmt.Errorf("invalid character in encoded sequence")
			}
			pos++
			
			i += digit * w
			
			t := k - bias
			if t < tmin {
				t = tmin
			} else if t > tmax {
				t = tmax
			}
			
			if digit < t {
				break
			}
			
			w *= base - t
		}
		
		bias = p.adapt(i-oldi, len(output)+1, oldi == 0)
		n += i / (len(output) + 1)
		i %= len(output) + 1
		
		// 插入字符
		output = append(output[:i], append([]rune{rune(n)}, output[i:]...)...)
		i++
	}
	
	return string(output), nil
}

func (p *Punycode) adapt(delta, numpoints int, firsttime bool) int {
	if firsttime {
		delta /= damp
	} else {
		delta /= 2
	}
	
	delta += delta / numpoints
	k := 0
	
	for delta > ((base-tmin)*tmax)/2 {
		delta /= base - tmin
		k += base
	}
	
	return k + ((base-tmin+1)*delta)/(delta+skew)
}

func digitToChar(digit int) int {
	if digit < 26 {
		return digit + 'a'
	}
	return digit - 26 + '0'
}

func charToDigit(char rune) int {
	if char >= 'a' && char <= 'z' {
		return int(char - 'a')
	}
	if char >= '0' && char <= '9' {
		return int(char - '0' + 26)
	}
	return -1
}