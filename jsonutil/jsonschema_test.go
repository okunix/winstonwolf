package jsonutil

import (
	"encoding/json"
	"testing"
)

type testStruct struct {
	Path string `json:"path" jsonschema:"description=Directory path,example=/,example=./,example=/home/user"`
}

func TestGetParameterSchema(t *testing.T) {
	def := GetParameterSchema(&testStruct{})
	res, _ := json.MarshalIndent(def, "", "  ")
	t.Logf("%+v", string(res))
}
