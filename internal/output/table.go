package output

import (
	"io"
)

type TableRenderer struct {
	Data    interface{}
	Headers []string
	Rows    [][]string
}

func (t *TableRenderer) Render(w io.Writer) error {
	panic("not yet implemented")
}
