package encoding

import (
	"context"
	"fmt"
	"strings"
)

// BrainFuck BrainFuck编码算法
type BrainFuck struct{}

func NewBrainFuck() *BrainFuck {
	return &BrainFuck{}
}

func (b *BrainFuck) Name() string {
	return "brainfuck"
}

func (b *BrainFuck) Description() string {
	return "BrainFuck编码，使用8个符号（+-><[].,）组成的极简编程语言"
}

func (b *BrainFuck) Category() string {
	return "encoding"
}

func (b *BrainFuck) Aliases() []string {
	return []string{"bf", "brain-fuck"}
}

func (b *BrainFuck) IsReversible() bool {
	return true
}

func (b *BrainFuck) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result strings.Builder
		
		// 对每个字符进行编码
		for _, char := range input {
			// 直接生成对应ASCII值的BrainFuck代码
			result.WriteString(">")
			result.WriteString(strings.Repeat("+", int(char)))
			result.WriteString(".")
			result.WriteString(">")
		}
		
		return []byte(result.String()), nil
	}
}

func (b *BrainFuck) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// 解析并执行BrainFuck代码
		code := string(input)
		
		// 过滤掉非BrainFuck指令
		var validCode strings.Builder
		for _, c := range code {
			if strings.ContainsRune("+-><[].,", c) {
				validCode.WriteRune(c)
			}
		}
		code = validCode.String()
		
		// 如果没有有效代码，返回空
		if len(code) == 0 {
			return []byte{}, nil
		}
		
		// 初始化BrainFuck虚拟机
		memory := make([]byte, 30000) // 标准BrainFuck使用30000个单元格
		dataPointer := 0
		codePointer := 0
		var output strings.Builder
		
		// 检查括号匹配
		bracketStack := 0
		for i, c := range code {
			if c == '[' {
				bracketStack++
			} else if c == ']' {
				bracketStack--
				if bracketStack < 0 {
					return nil, fmt.Errorf("在位置 %d 处有不匹配的右括号", i)
				}
			}
		}
		if bracketStack > 0 {
			return nil, fmt.Errorf("有 %d 个不匹配的左括号", bracketStack)
		}
		
		// 执行代码
		for codePointer < len(code) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
				switch code[codePointer] {
				case '>':
					dataPointer++
					if dataPointer >= len(memory) {
						dataPointer = 0 // 循环回到开始
					}
				case '<':
					dataPointer--
					if dataPointer < 0 {
						dataPointer = len(memory) - 1 // 循环到末尾
					}
				case '+':
					memory[dataPointer]++
				case '-':
					memory[dataPointer]--
				case '.':
					output.WriteByte(memory[dataPointer])
				case ',':
					// 输入操作在这里不支持，跳过
				case '[':
					if memory[dataPointer] == 0 {
						// 跳到匹配的]
						bracketCount := 1
						for bracketCount > 0 {
							codePointer++
							if codePointer >= len(code) {
								return nil, fmt.Errorf("不匹配的[括号")
							}
							if code[codePointer] == '[' {
								bracketCount++
							} else if code[codePointer] == ']' {
								bracketCount--
							}
						}
					}
				case ']':
					if memory[dataPointer] != 0 {
						// 跳回匹配的[
						bracketCount := 1
						for bracketCount > 0 {
							codePointer--
							if codePointer < 0 {
								return nil, fmt.Errorf("不匹配的]括号")
							}
							if code[codePointer] == ']' {
								bracketCount++
							} else if code[codePointer] == '[' {
								bracketCount--
							}
						}
					}
				}
				codePointer++
			}
		}
		
		return []byte(output.String()), nil
	}
}