// Package rwaspec embeds the schemas, EIP-712 types and test vectors
package rwaspec

import "embed"

// Files keeps the repository paths
//
//go:embed schemas/*.json eip712/domain.json eip712/types.md vectors/*.json
var Files embed.FS
