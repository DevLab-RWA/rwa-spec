package docref

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

// SHA-256 of "hello"
const helloSum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

func TestVerify(t *testing.T) {
	r, err := New("https://example.com/terms.pdf", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if r.SHA256 != helloSum {
		t.Errorf("SHA256 = %s, want %s", r.SHA256, helloSum)
	}
	if err := r.Verify(strings.NewReader("hello")); err != nil {
		t.Errorf("unchanged document rejected: %v", err)
	}
	for _, changed := range []string{"hello ", "Hello", "hell", ""} {
		if err := r.Verify(strings.NewReader(changed)); !errors.Is(err, ErrMismatch) {
			t.Errorf("Verify(%q) = %v, want ErrMismatch", changed, err)
		}
	}
	broken := errors.New("broken")
	if err := r.Verify(iotest.ErrReader(broken)); !errors.Is(err, broken) || errors.Is(err, ErrMismatch) {
		t.Errorf("read failure = %v, want the read error", err)
	}
	if err := (Ref{URI: "https://a"}).Verify(strings.NewReader("")); err == nil || errors.Is(err, ErrMismatch) {
		t.Errorf("malformed reference = %v, want a validation error", err)
	}
}

func TestParse(t *testing.T) {
	sum := `"sha256":"` + helloSum + `"`
	if r, err := Parse([]byte(`{"uri":"ipfs://x",` + sum + `}`)); err != nil || r.URI != "ipfs://x" || r.SHA256 != helloSum {
		t.Errorf("Parse = %+v, %v", r, err)
	}
	if _, err := Parse([]byte(`{"uri":"` + strings.Repeat("é", MaxURILength) + `",` + sum + `}`)); err != nil {
		t.Errorf("uri at the length limit rejected: %v", err)
	}
	for name, raw := range map[string]string{
		"not an object":   `[]`,
		"no uri":          `{` + sum + `}`,
		"no sha256":       `{"uri":"https://a"}`,
		"extra member":    `{"uri":"https://a",` + sum + `,"x":1}`,
		"other case":      `{"URI":"https://a",` + sum + `}`,
		"repeated member": `{"uri":"https://a","uri":"https://b",` + sum + `}`,
		"uri not string":  `{"uri":1,` + sum + `}`,
		"empty uri":       `{"uri":"",` + sum + `}`,
		"space in uri":    `{"uri":"https://a/b c",` + sum + `}`,
		"long uri":        `{"uri":"` + strings.Repeat("a", MaxURILength+1) + `",` + sum + `}`,
		"uppercase sum":   `{"uri":"https://a","sha256":"` + strings.ToUpper(helloSum) + `"}`,
		"0x sum":          `{"uri":"https://a","sha256":"0x` + helloSum[2:] + `"}`,
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
