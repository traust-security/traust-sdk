// Code generated from traust-contracts 431a4ecfe40823ffec13c53a5f38c26c88e48b35. DO NOT EDIT.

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
