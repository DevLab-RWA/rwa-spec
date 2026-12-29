package dialect

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// maxExponent bounds the power of ten of the last digit of a number in a schema
const maxExponent = 1_000_000

// decimal is the exact value 0.digits * 10^exp. It never expands the exponent, so a short
// literal such as 1e-999999 stays cheap.
type decimal struct {
	neg    bool
	digits string // without zeros at either end; empty means zero
	exp    int64
	text   string // the literal
}

// schemaNumber reads a number written in the schema, such as a bound or an enum member.
// A literal outside the float64 range or maxExponent is refused.
func schemaNumber(n json.Number) (decimal, error) {
	if _, err := strconv.ParseFloat(string(n), 64); err != nil {
		return decimal{}, fmt.Errorf("number %q is outside the float64 range", string(n))
	}
	return parseDecimal(string(n))
}

// instanceNumber returns the exact decimal of the number rounded to float64
func instanceNumber(n json.Number) (decimal, error) {
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil {
		return decimal{}, fmt.Errorf("number %q is outside the float64 range", string(n))
	}
	return parseDecimal(strconv.FormatFloat(f, 'g', -1, 64))
}

func parseDecimal(s string) (decimal, error) {
	d := decimal{text: s}
	invalid := fmt.Errorf("invalid number %q", s)
	rest, neg := strings.CutPrefix(s, "-")
	mantissa, exponent := rest, int64(0)
	if i := strings.IndexAny(rest, "eE"); i >= 0 {
		e, err := strconv.ParseInt(rest[i+1:], 10, 64)
		if err != nil {
			return decimal{}, invalid
		}
		mantissa, exponent = rest[:i], e
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits := whole + fraction
	if whole == "" || strings.Trim(digits, "0123456789") != "" {
		return decimal{}, invalid
	}
	significant := strings.TrimLeft(digits, "0")
	if significant == "" {
		return d, nil
	}
	if e := exponent - int64(len(fraction)); e > maxExponent || e < -maxExponent {
		return decimal{}, invalid
	}
	d.neg = neg
	d.exp = exponent + int64(len(whole)) - int64(len(digits)-len(significant))
	d.digits = strings.TrimRight(significant, "0")
	return d, nil
}

func (d decimal) sign() int {
	switch {
	case d.digits == "":
		return 0
	case d.neg:
		return -1
	}
	return 1
}

func (d decimal) isInt() bool { return int64(len(d.digits)) <= d.exp || d.digits == "" }

func (d decimal) cmp(o decimal) int {
	if s := cmp.Compare(d.sign(), o.sign()); s != 0 || d.sign() == 0 {
		return s
	}
	return d.sign() * cmp.Or(cmp.Compare(d.exp, o.exp), strings.Compare(d.digits, o.digits))
}

// key is equal exactly for equal values
func (d decimal) key() string {
	return fmt.Sprintf("%d:%se%d", d.sign(), d.digits, d.exp)
}
