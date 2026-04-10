package output

import (
	"fmt"
	"io"
)

type Renderer interface {
	Render(w io.Writer) error
}

func NewRenderer(format string, data interface{}, headers []string, rows [][]string) (Renderer, error) {
	switch format {
	case "json":
		return &JSONRenderer{Data: data}, nil
	case "table":
		return &TableRenderer{Data: data, Headers: headers, Rows: rows}, nil
	case "plain":
		return &PlainRenderer{Headers: headers, Rows: rows}, nil
	default:
		return nil, fmt.Errorf("unsupported output format: %s", format)
	}
}
