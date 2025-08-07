package encoding

import (
	"context"
	"fmt"
	"io"
	"mime/quotedprintable"
	"strings"
)

// QuotedPrintable Quoted-Printable编码算法
type QuotedPrintable struct{}

func NewQuotedPrintable() *QuotedPrintable {
	return &QuotedPrintable{}
}

func (q *QuotedPrintable) Name() string {
	return "quoted-printable"
}

func (q *QuotedPrintable) Description() string {
	return "Quoted-Printable编码，常用于电子邮件，将非ASCII字符编码为=XX格式"
}

func (q *QuotedPrintable) Category() string {
	return "encoding"
}

func (q *QuotedPrintable) Aliases() []string {
	return []string{"qp", "quoted"}
}

func (q *QuotedPrintable) IsReversible() bool {
	return true
}

func (q *QuotedPrintable) Encode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		var result strings.Builder
		writer := quotedprintable.NewWriter(&result)
		
		if _, err := writer.Write(input); err != nil {
			return nil, fmt.Errorf("quoted-printable编码失败: %w", err)
		}
		
		if err := writer.Close(); err != nil {
			return nil, fmt.Errorf("quoted-printable编码关闭失败: %w", err)
		}
		
		return []byte(result.String()), nil
	}
}

func (q *QuotedPrintable) Decode(ctx context.Context, input []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(input) == 0 {
			return []byte{}, nil
		}
		
		reader := quotedprintable.NewReader(strings.NewReader(string(input)))
		result, err := io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("quoted-printable解码失败: %w", err)
		}
		
		return result, nil
	}
}