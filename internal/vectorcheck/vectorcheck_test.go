package vectorcheck

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

var vectors = os.DirFS("../../vectors")

func TestVerify_AllVectorsPass(t *testing.T) {
	for _, r := range Verify(vectors) {
		if r.Checks == 0 {
			t.Errorf("%s: nothing checked", r.File)
		}
		for _, err := range r.Errs {
			t.Errorf("%s: %v", r.File, err)
		}
	}
}

func TestVerify_CoversEveryFile(t *testing.T) {
	files, err := fs.Glob(vectors, "*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(sets) {
		t.Fatalf("vectors/ has %d files, %d are checked", len(files), len(sets))
	}
	for i, f := range files {
		if f != sets[i].file {
			t.Errorf("file %s, checked set %s", f, sets[i].file)
		}
	}
}

func TestVerify_DetectsChanges(t *testing.T) {
	for _, tt := range []struct{ file, old, new string }{
		{"arithmetic.json", `"expectedPurchaseQuote": "333334"`, `"expectedPurchaseQuote": "333333"`},
		{"burn-eip712.json", `"nonce": "43"`, `"nonce": "44"`},
		{"mint-eip712.json", `"validUntil": 1`, `"validUntil": 2`},
		{"erc7943-abi.json", "0x3edbb4c4", "0x3edbb4c5"},
		{"erc7943-abi.json", "canSend(address)", "canSend(uint256)"},
		{"income-merkle.json", `"amount": "750000"`, `"amount": "750001"`},
		{"jcs-cid.json", `"z": "last"`, `"z": "Last"`},
		{"safe-auditor.json", `"nonce": "7"`, `"nonce": "8"`},
		{"schema-dialect-conformance.json", `"name": "reject-oneOf", "expect": "reject"`, `"name": "reject-oneOf", "expect": "accept"`},
		{"typehashes.json", "0xf12e40dc", "0xf12e40dd"},
		{"typehashes.json", "{", ""},
	} {
		raw, err := fs.ReadFile(vectors, tt.file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), tt.old) {
			t.Fatalf("%s does not contain %q", tt.file, tt.old)
		}
		changed := strings.Replace(string(raw), tt.old, tt.new, 1)
		for _, r := range Verify(fstest.MapFS{tt.file: {Data: []byte(changed)}}) {
			if r.File == tt.file && len(r.Errs) == 0 {
				t.Errorf("%s: change %q -> %q not detected", tt.file, tt.old, tt.new)
			}
		}
	}
}

func TestVerify_MissingFilesFail(t *testing.T) {
	for _, r := range Verify(fstest.MapFS{}) {
		if len(r.Errs) == 0 {
			t.Errorf("%s: missing file not reported", r.File)
		}
	}
}
