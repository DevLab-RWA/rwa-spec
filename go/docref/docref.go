// Package docref implements the document reference {uri, sha256}. It never fetches the URI.
package docref

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/devlab-rwa/rwa-spec/go/canon"
	"github.com/devlab-rwa/rwa-spec/internal/textsafe"
)

// MaxURILength is the longest URI allowed, in Unicode code points
const MaxURILength = 2048

// ErrMismatch means the document's bytes do not have the referenced SHA-256
var ErrMismatch = errors.New("docref: document does not match the referenced sha256")

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Ref points at a document and pins its content
type Ref struct {
	URI    string `json:"uri"`
	SHA256 string `json:"sha256"` // 64 lowercase hex characters, no 0x prefix
}

// New builds a reference to content published at uri
func New(uri string, content []byte) (Ref, error) {
	sum := sha256.Sum256(content)
	r := Ref{URI: uri, SHA256: hex.EncodeToString(sum[:])}
	return r, r.Validate()
}

// Parse reads a JSON reference; unknown, repeated and missing members are errors
func Parse(raw []byte) (Ref, error) {
	v, err := canon.ParseWithLimits(raw, canon.DefaultLimits())
	if err != nil {
		return Ref{}, fmt.Errorf("docref: %w", err)
	}
	o, ok := v.(*canon.Object)
	if !ok {
		return Ref{}, errors.New("docref: must be a JSON object")
	}
	var r Ref
	for _, k := range o.Keys() {
		v, _ := o.Get(k)
		s, isString := v.(string)
		switch k {
		case "uri":
			r.URI = s
		case "sha256":
			r.SHA256 = s
		default:
			return Ref{}, fmt.Errorf("docref: additional property %q is not allowed", k)
		}
		if !isString {
			return Ref{}, fmt.Errorf("docref: %s must be a string", k)
		}
	}
	if err := r.Validate(); err != nil {
		return Ref{}, err
	}
	return r, nil
}

// Validate checks the form only. Any URI scheme passes: check for https before linking.
func (r Ref) Validate() error {
	if n := utf8.RuneCountInString(r.URI); n < 1 || n > MaxURILength {
		return fmt.Errorf("docref: uri length %d is out of bounds [1,%d]", n, MaxURILength)
	}
	if strings.IndexFunc(r.URI, unicode.IsSpace) >= 0 {
		return errors.New("docref: uri must not contain whitespace")
	}
	if !textsafe.IsPrintable(r.URI) {
		return errors.New("docref: uri contains a control or non-printable character")
	}
	if !sha256Pattern.MatchString(r.SHA256) {
		return errors.New("docref: sha256 must be 64 lowercase hex characters")
	}
	return nil
}

// Verify returns ErrMismatch when the content differs. It sets no size limit.
func (r Ref) Verify(document io.Reader) error {
	if err := r.Validate(); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(h, document); err != nil {
		return fmt.Errorf("docref: reading document: %w", err)
	}
	if hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
		return ErrMismatch
	}
	return nil
}
