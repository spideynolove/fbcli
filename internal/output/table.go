package output

import (
	"io"

	"github.com/jedib0t/go-pretty/v6/table"
)

type TableRenderer struct {
	Data    interface{}
	Headers []string
	Rows    [][]string
}

func (t *TableRenderer) Render(w io.Writer) error {
	tw := table.NewWriter()
	tw.SetOutputMirror(w)

	if len(t.Headers) > 0 {
		headerRow := make(table.Row, len(t.Headers))
		for i, h := range t.Headers {
			headerRow[i] = h
		}
		tw.AppendHeader(headerRow)
	}

	for _, row := range t.Rows {
		tableRow := make(table.Row, len(row))
		for i, cell := range row {
			tableRow[i] = cell
		}
		tw.AppendRow(tableRow)
	}

	tw.Render()
	return nil
}
