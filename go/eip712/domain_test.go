package eip712

import (
	"path/filepath"
	"strings"
	"testing"
)

// The type strings in the code must match eip712/domain.json field by field
func TestTypeStringsMatchDomainJSON(t *testing.T) {
	d := loadJSON[struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Types   map[string][]struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"types"`
	}](t, filepath.Join("..", "..", "eip712", "domain.json"))

	if d.Name != DomainName || d.Version != DomainVersion {
		t.Errorf("domain = %q version %q, want %q version %q", d.Name, d.Version, DomainName, DomainVersion)
	}
	want := map[string]string{
		"EIP712Domain":    DomainTypeString,
		"MintAttestation": MintTypeString,
		"BurnAttestation": BurnTypeString,
	}
	if len(d.Types) != len(want) {
		t.Errorf("domain.json has %d types, want %d", len(d.Types), len(want))
	}
	for name, typeString := range want {
		var fields []string
		for _, f := range d.Types[name] {
			fields = append(fields, f.Type+" "+f.Name)
		}
		if got := name + "(" + strings.Join(fields, ",") + ")"; got != typeString {
			t.Errorf("%s in domain.json encodes as %s, want %s", name, got, typeString)
		}
	}
}
