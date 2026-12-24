package vectorcheck

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/devlab-rwa/rwa-spec/go/canon"
	"github.com/devlab-rwa/rwa-spec/go/cid"
	"github.com/devlab-rwa/rwa-spec/go/dialect"
	"github.com/devlab-rwa/rwa-spec/internal/metadata"
	"github.com/devlab-rwa/rwa-spec/internal/profile"
)

func checkJCSCID(c *checker, raw []byte) {
	var v struct {
		Input          json.RawMessage `json:"input"`
		CanonicalUTF8  string          `json:"canonicalBytesUtf8"`
		CanonicalHex   string          `json:"canonicalBytesHex"`
		SHA256         string          `json:"sha256"`
		CIDv1          string          `json:"cidv1"`
		SurrogateCases struct {
			Cases []struct {
				Name          string `json:"name"`
				Input         string `json:"input"`
				Expect        string `json:"expect"`
				CanonicalUTF8 string `json:"canonicalBytesUtf8"`
			} `json:"cases"`
		} `json:"surrogateCases"`
	}
	if !c.decode(raw, &v) {
		return
	}
	got, err := canon.Canonicalize(v.Input)
	c.err("input", err)
	c.eq("canonicalBytesUtf8", string(got), v.CanonicalUTF8)
	c.eq("canonicalBytesHex", hex.EncodeToString(got), v.CanonicalHex)
	id, digest := cid.FromCanonical(got)
	c.hex("sha256", digest[:], v.SHA256)
	c.eq("cidv1", id, v.CIDv1)

	c.nonEmpty("surrogateCases", len(v.SurrogateCases.Cases))
	for _, k := range v.SurrogateCases.Cases {
		valid, err := parseVerdict(k.Expect)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		got, err := canon.Canonicalize([]byte(k.Input))
		c.verdict(k.Name, err, valid)
		if valid {
			c.eq(k.Name, string(got), k.CanonicalUTF8)
		}
	}
}

func parseVerdict(s string) (bool, error) {
	switch s {
	case "accept", "valid":
		return true, nil
	case "reject", "invalid":
		return false, nil
	}
	return false, fmt.Errorf("unknown verdict %q", s)
}

func checkDialect(c *checker, raw []byte) {
	var v struct {
		Dialect string `json:"dialect"`
		Cases   []struct {
			Name   string          `json:"name"`
			Expect string          `json:"expect"`
			Schema json.RawMessage `json:"schema"`
		} `json:"cases"`
		InstanceCases []struct {
			Name        string          `json:"name"`
			Schema      json.RawMessage `json:"schema"`
			Instance    json.RawMessage `json:"instance"`
			ExpectValid string          `json:"expectValid"`
		} `json:"instanceCases"`
		EnvelopeCases []struct {
			Name        string          `json:"name"`
			Target      string          `json:"target"`
			ExpectValid string          `json:"expectValid"`
			Document    json.RawMessage `json:"document"`
		} `json:"envelopeCases"`
		LimitCases []struct {
			Name  string `json:"name"`
			Kind  string `json:"kind"`
			Limit int    `json:"limit"`
		} `json:"limitCases"`
		Limits struct {
			Bytes  int64 `json:"maxUncompressedBytes"`
			Depth  int   `json:"maxDepth"`
			String int   `json:"maxStringLength"`
			Array  int   `json:"maxArrayItems"`
			Object int   `json:"maxObjectProperties"`
		} `json:"limits"`
	}
	if !c.decode(raw, &v) {
		return
	}
	c.eq("dialect", "rwa-profile-assetSchema/1", v.Dialect)

	c.nonEmpty("cases", len(v.Cases))
	for _, k := range v.Cases {
		valid, err := parseVerdict(k.Expect)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		_, err = dialect.CompileBytes(k.Schema)
		c.verdict(k.Name, err, valid)
	}

	c.nonEmpty("instanceCases", len(v.InstanceCases))
	for _, k := range v.InstanceCases {
		valid, err := parseVerdict(k.ExpectValid)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		s, err := dialect.CompileBytes(k.Schema)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		c.verdict(k.Name, s.ValidateBytes(k.Instance), valid)
	}

	c.nonEmpty("envelopeCases", len(v.EnvelopeCases))
	for _, k := range v.EnvelopeCases {
		valid, err := parseVerdict(k.ExpectValid)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		switch k.Target {
		case "profile":
			_, err = profile.Validate(k.Document)
		case "metadata":
			_, err = metadata.Validate(k.Document)
		default:
			c.err(k.Name, fmt.Errorf("unknown target %q", k.Target))
			continue
		}
		c.verdict(k.Name, err, valid)
	}

	want := canon.DefaultLimits()
	l := v.Limits
	c.eq("limits", fmt.Sprint(want.MaxBytes, want.MaxDepth, want.MaxStringLen, want.MaxArrayLen, want.MaxObjectKeys),
		fmt.Sprint(l.Bytes, l.Depth, l.String, l.Array, l.Object))

	c.nonEmpty("limitCases", len(v.LimitCases))
	for _, k := range v.LimitCases {
		// Bounds the input built below
		if k.Limit < 2 || k.Limit > 1<<21 {
			c.err(k.Name, fmt.Errorf("limit %d is out of range", k.Limit))
			continue
		}
		lim, build, err := limitInput(k.Kind, k.Limit)
		if err != nil {
			c.err(k.Name, err)
			continue
		}
		_, err = canon.ParseWithLimits([]byte(build(k.Limit)), lim)
		c.verdict(k.Name+" at limit", err, true)
		_, err = canon.ParseWithLimits([]byte(build(k.Limit+1)), lim)
		c.verdict(k.Name+" over limit", err, false)
	}
}

// limitInput sets one limit and returns a builder of documents of a given size
func limitInput(kind string, limit int) (canon.Limits, func(int) string, error) {
	quoted := func(r rune) func(int) string {
		return func(n int) string { return `"` + fill(r, n) + `"` }
	}
	key := func(r rune) func(int) string {
		return func(n int) string { return `{"` + fill(r, n) + `":0}` }
	}
	str := canon.Limits{MaxStringLen: limit}
	switch kind {
	case "string":
		return str, quoted('a'), nil
	case "string-2byte":
		return str, quoted('é'), nil
	case "string-3byte":
		return str, quoted('中'), nil
	case "string-4byte":
		return str, quoted('😀'), nil
	case "object-key":
		return str, key('k'), nil
	case "object-key-4byte":
		return str, key('😀'), nil
	case "bytes":
		return canon.Limits{MaxBytes: int64(limit)}, func(n int) string { return quoted('a')(n - 2) }, nil
	case "array":
		return canon.Limits{MaxArrayLen: limit}, func(n int) string {
			return "[0" + strings.Repeat(",0", n-1) + "]"
		}, nil
	case "object":
		return canon.Limits{MaxObjectKeys: limit}, func(n int) string {
			members := make([]string, n)
			for i := range members {
				members[i] = fmt.Sprintf(`"k%d":0`, i)
			}
			return "{" + strings.Join(members, ",") + "}"
		}, nil
	case "depth":
		return canon.Limits{MaxDepth: limit}, func(n int) string {
			return strings.Repeat("[", n+1) + strings.Repeat("]", n+1)
		}, nil
	}
	return canon.Limits{}, nil, fmt.Errorf("unknown limit kind %q", kind)
}

// fill returns exactly n bytes: whole r runes, then ASCII padding
func fill(r rune, n int) string {
	w := utf8.RuneLen(r)
	return strings.Repeat(string(r), n/w) + strings.Repeat("x", n%w)
}
