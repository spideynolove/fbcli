package schema

import (
	"encoding/json"
	"io"
)

type Exporter struct{}

func NewExporter() *Exporter {
	return &Exporter{}
}

func (e *Exporter) Export(w io.Writer, typeName string) error {
	return nil
}

func (e *Exporter) ExportAll(w io.Writer) error {
	return nil
}

func generateSchema(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
