// Package vectorcheck recomputes every value in vectors/
package vectorcheck

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// Result is the outcome for one vector file
type Result struct {
	File   string
	Checks int
	Errs   []error
}

var sets = []struct {
	file  string
	check func(*checker, []byte)
}{
	{"arithmetic.json", checkArithmetic},
	{"burn-eip712.json", checkBurn},
	{"erc7943-abi.json", checkERC7943},
	{"income-merkle.json", checkIncomeMerkle},
	{"jcs-cid.json", checkJCSCID},
	{"mint-eip712.json", checkMint},
	{"safe-auditor.json", checkSafeAuditor},
	{"schema-dialect-conformance.json", checkDialect},
	{"typehashes.json", checkTypeHashes},
}

// Verify checks all vector files at the root of dir
func Verify(dir fs.FS) []Result {
	results := make([]Result, 0, len(sets))
	for _, s := range sets {
		c := &checker{}
		raw, err := fs.ReadFile(dir, s.file)
		if err != nil {
			c.err("read", err)
		} else {
			s.check(c, raw)
		}
		results = append(results, Result{s.file, c.n, c.errs})
	}
	return results
}

type checker struct {
	n    int
	errs []error
}

func (c *checker) err(name string, err error) {
	c.n++
	if err != nil {
		c.errs = append(c.errs, fmt.Errorf("%s: %w", name, err))
	}
}

func (c *checker) eq(name, got, want string) {
	c.n++
	if got != want {
		c.errs = append(c.errs, fmt.Errorf("%s: computed %s, file has %s", name, got, want))
	}
}

// hex compares case-insensitively
func (c *checker) hex(name string, got []byte, want string) {
	c.eq(name, "0x"+hex.EncodeToString(got), strings.ToLower(want))
}

// verdict expects err == nil exactly when valid
func (c *checker) verdict(name string, err error, valid bool) {
	switch {
	case valid:
		c.err(name, err)
	case err == nil:
		c.err(name, errors.New("accepted, want rejection"))
	default:
		c.err(name, nil)
	}
}

func (c *checker) decode(raw []byte, v any) bool {
	err := json.Unmarshal(raw, v)
	if err != nil {
		c.err("parse", err)
	}
	return err == nil
}

func (c *checker) nonEmpty(name string, n int) {
	if n == 0 {
		c.err(name, errors.New("no cases"))
	}
}

func (c *checker) bytes(name, s string, size int) []byte {
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err == nil && len(b) != size {
		err = fmt.Errorf("%d bytes, want %d", len(b), size)
	}
	if err != nil {
		c.err(name, err)
		return make([]byte, size)
	}
	return b
}

func (c *checker) hash(name, s string) common.Hash {
	return common.BytesToHash(c.bytes(name, s, 32))
}

func (c *checker) address(name, s string) common.Address {
	return common.BytesToAddress(c.bytes(name, s, 20))
}
