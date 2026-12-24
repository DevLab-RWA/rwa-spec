// Package lei checks the format and check digits of an ISO 17442 LEI, not its registration
package lei

import "regexp"

var pattern = regexp.MustCompile(`^[A-Z0-9]{18}[0-9]{2}$`)

// Valid checks the pattern and ISO 7064 MOD 97-10 check digits
func Valid(s string) bool {
	if !pattern.MatchString(s) {
		return false
	}
	rem := 0
	for i := 0; i < len(s); i++ {
		if c := int(s[i]); c >= 'A' {
			rem = (rem*100 + c - 'A' + 10) % 97
		} else {
			rem = (rem*10 + c - '0') % 97
		}
	}
	return rem == 1
}
