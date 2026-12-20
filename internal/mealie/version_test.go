package mealie

import (
	"encoding/json"
	"os"
	"testing"
)

func TestSpecVersionMatchesSpec(t *testing.T) {
	raw, err := os.ReadFile("../../api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.Info.Version != SpecVersion {
		t.Errorf("SpecVersion = %s, spec is %s", SpecVersion, spec.Info.Version)
	}
}
