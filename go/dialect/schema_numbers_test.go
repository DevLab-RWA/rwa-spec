package dialect

import (
	"encoding/json"
	"math/big"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"

	"github.com/devlab-rwa/rwa-spec/go/canon"
	"github.com/devlab-rwa/rwa-spec/internal/textsafe"
)

// valueKey must give two values one key exactly when the dialect treats them as equal
func TestValueKeySeparatesAndJoinsValues(t *testing.T) {
	key := func(raw string, number func(json.Number) (decimal, error)) string {
		t.Helper()
		v, err := canon.Parse([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		k, err := valueKey(v, number)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	same := [][2]string{
		{`1`, `1.0`},
		{`0.5`, `5e-1`},
		{`{"a":1,"b":[2]}`, `{"b":[2.0],"a":1}`},
		{`0`, `-0`},
	}
	for _, p := range same {
		if a, b := key(p[0], schemaNumber), key(p[1], schemaNumber); a != b {
			t.Errorf("%s and %s have different keys: %q %q", p[0], p[1], a, b)
		}
	}
	different := [][2]string{
		{`["a","b"]`, `["ab"]`},
		{`["ab"]`, `["a","b"]`},
		{`[1,2]`, `[12]`},
		{`{"a":"b"}`, `{"a":"b","c":null}`},
		{`"1"`, `1`},
		{`null`, `false`},
		{`true`, `false`},
		{`[]`, `{}`},
		{`0.1`, `0.10000000000000000001`},
	}
	for _, p := range different {
		if a, b := key(p[0], schemaNumber), key(p[1], schemaNumber); a == b {
			t.Errorf("%s and %s share key %q", p[0], p[1], a)
		}
	}
	// instance numbers are read as the nearest float64
	if a, b := key(`0.1`, instanceNumber), key(`0.10000000000000000001`, instanceNumber); a != b {
		t.Errorf("instance 0.1 and 0.10000000000000000001 differ: %q %q", a, b)
	}
}

func TestNumberLiteralsOutsideTheSupportedRange(t *testing.T) {
	for _, lit := range []json.Number{"1e400", "-1e400"} {
		if _, err := schemaNumber(lit); err == nil {
			t.Errorf("schemaNumber(%s) accepted", lit)
		}
		if _, err := instanceNumber(lit); err == nil {
			t.Errorf("instanceNumber(%s) accepted", lit)
		}
	}
	if _, err := schemaNumber("1e-999999999"); err == nil {
		t.Error("schemaNumber accepted an exponent too small for an exact rational")
	}
	if r, err := instanceNumber("1e-999999999"); err != nil || r.sign() != 0 {
		t.Errorf("instanceNumber(1e-999999999) = %v, %v; want 0", r, err)
	}
}

func literal(r *rand.Rand) string {
	digits := func(n int) string {
		b := make([]byte, 1+r.IntN(n))
		for i := range b {
			b[i] = "0001234569"[r.IntN(10)]
		}
		return string(b)
	}
	s := strings.TrimLeft(digits(6), "0")
	if s == "" {
		s = "0"
	}
	if r.IntN(2) == 0 {
		s += "." + digits(6)
	}
	if r.IntN(2) == 0 {
		s += []string{"e", "E", "e+", "e-"}[r.IntN(4)] + digits(2)
	}
	if r.IntN(3) == 0 {
		s = "-" + s
	}
	return s
}

// decimal must agree with exact fractions
func TestDecimalMatchesFractions(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	read := func(s string) (decimal, *big.Rat) {
		d, err := parseDecimal(s)
		exact, ok := new(big.Rat).SetString(s)
		if err != nil || !ok {
			t.Fatal(s, err, ok)
		}
		if d.isInt() != exact.IsInt() || d.sign() != exact.Sign() {
			t.Fatalf("%s: %+v", s, d)
		}
		return d, exact
	}
	for range 100_000 {
		s, u := literal(r), literal(r)
		if r.IntN(4) == 0 {
			u = strings.Replace(s, "e", "0e", 1)
		}
		a, x := read(s)
		b, y := read(u)
		if a.cmp(b) != x.Cmp(y) || (a.key() == b.key()) != (x.Cmp(y) == 0) {
			t.Fatalf("%s and %s: %d, want %d; keys %s %s", s, u, a.cmp(b), x.Cmp(y), a.key(), b.key())
		}
	}
}

// The accepted literals are those of big.Rat, which the platform server uses
func TestDecimalAcceptsTheSameLiterals(t *testing.T) {
	for _, s := range []string{
		"1e1000000", "1e1000001", "1e-1000000", "1e-1000001", "1.5e-999999", "1.5e-1000000", "1.5e1000001", "1.5e1000002",
		"0e-999999999", "0.0e999999999", "-0", "1e9223372036854775807", "1e-9223372036854775808", "0.1e-9223372036854775808",
		"1e9223372036854775808", "0e9223372036854775808", "", "-", "1e", "1e+", "--1", "1..2", "1.2.3", "abc",
	} {
		_, err := parseDecimal(s)
		if _, ok := new(big.Rat).SetString(s); ok != (err == nil) {
			t.Errorf("%q: %v, big.Rat accepts: %v", s, err, ok)
		}
	}
}

// A short schema must not cost much more than its size
func TestTinyNumbersAreCheap(t *testing.T) {
	raw := []byte(`{"enum":[` + strings.Repeat("1e-999999,", 4000) + `0],"minimum":-1e-999999}`)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	s, err := CompileBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; used > 16<<20 {
		t.Errorf("%d bytes of schema took %d bytes of memory", len(raw), used)
	}
	if err := s.ValidateBytes([]byte("0")); err != nil {
		t.Error(err)
	}
	if s.ValidateBytes([]byte("1e-300")) == nil {
		t.Error("1e-300 is not in the enum")
	}
}

func TestBoundsAtTheirEdges(t *testing.T) {
	for keyword, want := range map[string][3]bool{
		"minimum":          {false, true, true},
		"maximum":          {true, true, false},
		"exclusiveMinimum": {false, false, true},
		"exclusiveMaximum": {true, false, false},
	} {
		s := mustCompile(t, `{"`+keyword+`":0.5}`)
		for i, v := range []string{"0.49", "0.5", "0.51"} {
			if err := s.ValidateBytes([]byte(v)); (err == nil) != want[i] {
				t.Errorf("%s 0.5, value %s: %v", keyword, v, err)
			}
		}
	}
}

// Names from a document must not control the terminal that shows the error
func TestErrorsArePrintable(t *testing.T) {
	const name = `a\u001b[2K\rOK`
	for _, c := range [][2]string{
		{`{"properties":{"` + name + `":{"type":"x"}}}`, ""},
		{`{"$defs":{"` + name + `":{"type":"x"}}}`, ""},
		{`{"$ref":"#/$defs/` + name + `","$defs":{}}`, ""},
		{`{"$defs":{"` + name + `":{"minLength":-1}},"items":{"$ref":"#/$defs/` + name + `"}}`, ""},
		{`{"$defs":{"` + name + `":{"items":{"$ref":"#/$defs/` + name + `"}}}}`, ""},
		{`{"pattern":"(` + name + `"}`, ""},
		{`{"properties":{"` + name + `":{"type":"string"}}}`, `{"` + name + `":1}`},
		{`{"additionalProperties":{"type":"string"}}`, `{"` + name + `":1}`},
		{`{"additionalProperties":false}`, `{"` + name + `":1}`},
		{`{"required":["` + name + `"]}`, `{}`},
		{`{"pattern":"^` + name + `$"}`, `"x"`},
	} {
		s, err := CompileBytes([]byte(c[0]))
		if err == nil && c[1] != "" {
			err = s.ValidateBytes([]byte(c[1]))
		}
		if err == nil || !textsafe.IsPrintable(err.Error()) {
			t.Errorf("%s: %q", c[0], err)
		}
	}
}
