package output

import (
	"fmt"
	"io"
	"strings"
)

type PlainRenderer struct {
	Headers []string
	Rows    [][]string
}

func (p *PlainRenderer) Render(w io.Writer) error {
	if len(p.Headers) > 0 {
		fmt.Fprintln(w, strings.Join(p.Headers, "\t"))
	}
	for _, row := range p.Rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	return nil
}
