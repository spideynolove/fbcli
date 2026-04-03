package output

import (
	"encoding/json"
	"io"
)

type JSONRenderer struct {
	Data interface{}
}

func (j *JSONRenderer) Render(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j.Data)
}
