package jsonutil

import (
	"encoding/json"

	"github.com/invopop/jsonschema"
)

func GetParameterSchema(t any) map[string]any {
	reflector := jsonschema.Reflector{DoNotReference: true}
	schema := reflector.Reflect(t)
	rawjson, _ := json.Marshal(schema)
	var result map[string]any
	json.Unmarshal(rawjson, &result)
	delete(result, "$id")
	delete(result, "$schema")
	return result
}
