package output_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/spideynolove/fbcli/internal/output"
)

type testItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestJSONRenderer_Render(t *testing.T) {
	item := testItem{ID: "123", Name: "Test"}
	r := &output.JSONRenderer{Data: item}
	var buf bytes.Buffer
	err := r.Render(&buf)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	var result testItem
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, buf.String())
	}
	if result.ID != "123" {
		t.Errorf("expected id=123, got %s", result.ID)
	}
	if result.Name != "Test" {
		t.Errorf("expected name=Test, got %s", result.Name)
	}

	trimmed := strings.TrimSpace(buf.String())
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		t.Errorf("expected indented JSON, got:\n%s", buf.String())
	}
	if !strings.Contains(trimmed, "  ") {
		t.Errorf("expected indented JSON with spaces, got:\n%s", buf.String())
	}
}

func TestJSONRenderer_StableSchema(t *testing.T) {
	item := testItem{ID: "123", Name: "Test"}
	r := &output.JSONRenderer{Data: item}

	var buf1, buf2 bytes.Buffer
	if err := r.Render(&buf1); err != nil {
		t.Fatalf("first render error: %v", err)
	}
	if err := r.Render(&buf2); err != nil {
		t.Fatalf("second render error: %v", err)
	}

	if buf1.String() != buf2.String() {
		t.Errorf("JSON output not stable:\nfirst:  %s\nsecond: %s", buf1.String(), buf2.String())
	}
}

func TestPlainRenderer_Render(t *testing.T) {
	headers := []string{"ID", "Name"}
	rows := [][]string{{"123", "Test"}}
	r := &output.PlainRenderer{Headers: headers, Rows: rows}

	var buf bytes.Buffer
	err := r.Render(&buf)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	expected := "ID\tName\n123\tTest\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestStreamSeparation(t *testing.T) {
	item := testItem{ID: "123", Name: "Test"}
	r := &output.JSONRenderer{Data: item}

	var buf bytes.Buffer
	err := r.Render(&buf)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("expected output in writer, got empty buffer")
	}
}

func TestRendererSelection_ByFormat(t *testing.T) {
	tests := []struct {
		format    string
		wantType  string
		wantError bool
	}{
		{"json", "*output.JSONRenderer", false},
		{"table", "*output.TableRenderer", false},
		{"plain", "*output.PlainRenderer", false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			r, err := output.NewRenderer(tt.format, nil, nil, nil)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error for format %q, got nil", tt.format)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			typeName := fmt.Sprintf("%T", r)
			if typeName != tt.wantType {
				t.Errorf("NewRenderer(%q) = %s, want %s", tt.format, typeName, tt.wantType)
			}
		})
	}
}

func TestTableRenderer_Render(t *testing.T) {
	headers := []string{"ID", "Name", "Category"}
	rows := [][]string{{"123", "Test Page", "Brand"}}
	r := &output.TableRenderer{Headers: headers, Rows: rows}

	var buf bytes.Buffer
	err := r.Render(&buf)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	output := buf.String()
	outputLower := strings.ToLower(output)
	for _, h := range headers {
		if !strings.Contains(outputLower, strings.ToLower(h)) {
			t.Errorf("table output missing header %q:\n%s", h, output)
		}
	}
	for _, cell := range rows[0] {
		if !strings.Contains(output, cell) {
			t.Errorf("table output missing cell value %q:\n%s", cell, output)
		}
	}
}
