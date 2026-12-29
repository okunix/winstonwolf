package tagutil

import (
	"encoding/json"
	"testing"
)

type testStruct struct {
	Path string `json:"path" jsonschema:"description=Directory path,example=/,example=./,example=/home/user"`
}

func TestToParameters(t *testing.T) {
	def := ToParameters(&testStruct{})
	res, _ := json.MarshalIndent(def, "", "  ")
	t.Logf("%+v", string(res))
}
