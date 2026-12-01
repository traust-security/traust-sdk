// Code generated from traust-contracts 6fcceecbc15f473c7777c979dfc72b15e97b8add. DO NOT EDIT.

package types

type SessionTask struct {
	Args            []string          `json:"args"`
	Input           []string          `json:"input"`
	LeaseGeneration interface{}       `json:"lease_generation,omitempty"`
	Mode            string            `json:"mode"`
	Models          map[string]string `json:"models"`
	Output          SessionTaskOutput `json:"output"`
	RunId           interface{}       `json:"run_id"`
	SchemaVersion   interface{}       `json:"schema_version"`
	Skill           string            `json:"skill"`
}

type SessionTaskOutput struct {
	Path   interface{} `json:"path"`
	Schema string      `json:"schema"`
}
