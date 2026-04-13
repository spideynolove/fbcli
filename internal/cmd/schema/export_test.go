package schema

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaExportValid(t *testing.T) {
	var buf bytes.Buffer
	err := runExport(&buf, "post")
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err, "output should be valid JSON")

	assert.Contains(t, result, "$schema", "schema should contain $schema key")
}

func TestSchemaExportPost(t *testing.T) {
	var buf bytes.Buffer
	err := runExport(&buf, "post")
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)

	defs, ok := result["$defs"].(map[string]interface{})
	require.True(t, ok, "schema should have $defs object")

	postDef, ok := defs["Post"].(map[string]interface{})
	require.True(t, ok, "$defs should contain Post definition")

	props, ok := postDef["properties"].(map[string]interface{})
	require.True(t, ok, "Post definition should have properties object")

	assert.Contains(t, props, "id", "Post schema should have 'id' property")
	assert.Contains(t, props, "message", "Post schema should have 'message' property")
	assert.Contains(t, props, "created_time", "Post schema should have 'created_time' property")
}

func TestSchemaExportAll(t *testing.T) {
	var buf bytes.Buffer
	err := runExport(&buf, "all")
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)

	defs, ok := result["definitions"].(map[string]interface{})
	require.True(t, ok, "combined schema should have definitions object")

	assert.Contains(t, defs, "Post", "combined schema should contain Post definition")
}
