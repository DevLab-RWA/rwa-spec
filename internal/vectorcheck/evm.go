package vectorcheck

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/devlab-rwa/rwa-spec/go/eip712"
)

func (c *checker) uint(name, s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() < 0 || n.BitLen() > 256 {
		c.err(name, fmt.Errorf("%q is not a decimal uint256", s))
		return new(big.Int)
	}
	return n
}

func checkArithmetic(c *checker, raw []byte) {
	var v struct {
		Cases []struct {
			Name            string `json:"name"`
			TokenDecimals   int64  `json:"tokenDecimals"`
			PurchasePrice   string `json:"purchasePricePerWholeToken"`
			RedemptionPrice string `json:"redemptionPricePerWholeToken"`
			TokenAmount     string `json:"tokenAmount"`
			PurchaseQuote   string `json:"expectedPurchaseQuote"`
			RedemptionQuote string `json:"expectedRedemptionQuote"`
		} `json:"cases"`
	}
	if !c.decode(raw, &v) {
		return
	}
	c.nonEmpty("cases", len(v.Cases))
	for _, k := range v.Cases {
		if k.TokenDecimals < 0 || k.TokenDecimals > 36 {
			c.err(k.Name, errors.New("tokenDecimals is out of range"))
			continue
		}
		unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(k.TokenDecimals), nil)
		amount := c.uint(k.Name+" tokenAmount", k.TokenAmount)

		up := new(big.Int).Mul(amount, c.uint(k.Name+" purchase price", k.PurchasePrice))
		up.Add(up, unit).Sub(up, big.NewInt(1)).Div(up, unit)
		c.eq(k.Name+" purchase quote", up.String(), k.PurchaseQuote)

		down := new(big.Int).Mul(amount, c.uint(k.Name+" redemption price", k.RedemptionPrice))
		c.eq(k.Name+" redemption quote", down.Div(down, unit).String(), k.RedemptionQuote)
	}
}

func checkTypeHashes(c *checker, raw []byte) {
	var v struct {
		DomainName        string `json:"domainName"`
		DomainVersion     string `json:"domainVersion"`
		DomainTypehash    string `json:"domainTypehash"`
		DomainNameHash    string `json:"domainNameHash"`
		DomainVersionHash string `json:"domainVersionHash"`
		MintTypehash      string `json:"mintTypehash"`
		BurnTypehash      string `json:"burnTypehash"`
	}
	if !c.decode(raw, &v) {
		return
	}
	c.eq("domainName", eip712.DomainName, v.DomainName)
	c.eq("domainVersion", eip712.DomainVersion, v.DomainVersion)
	c.hex("domainTypehash", eip712.DomainTypeHash().Bytes(), v.DomainTypehash)
	c.hex("domainNameHash", crypto.Keccak256([]byte(eip712.DomainName)), v.DomainNameHash)
	c.hex("domainVersionHash", crypto.Keccak256([]byte(eip712.DomainVersion)), v.DomainVersionHash)
	c.hex("mintTypehash", eip712.MintTypeHash().Bytes(), v.MintTypehash)
	c.hex("burnTypehash", eip712.BurnTypeHash().Bytes(), v.BurnTypehash)
}

type attestationVector struct {
	Domain struct {
		Name              string `json:"name"`
		Version           string `json:"version"`
		ChainID           int64  `json:"chainId"`
		VerifyingContract string `json:"verifyingContract"`
	} `json:"domain"`
	Message struct {
		Auditor        string `json:"auditor"`
		ProfileDigest  string `json:"profileDigest"`
		RecordID       string `json:"recordId"`
		RecordKey      string `json:"recordKey"`
		BurnID         string `json:"burnId"`
		OperationID    string `json:"operationId"`
		MetadataDigest string `json:"metadataDigest"`
		Amount         string `json:"amount"`
		Nonce          string `json:"nonce"`
		ValidUntil     uint64 `json:"validUntil"`
		Vault          string `json:"vault"`
	} `json:"message"`
	DomainSeparator  string `json:"domainSeparator"`
	HashStruct       string `json:"hashStruct"`
	Digest           string `json:"digest"`
	SignerPrivateKey string `json:"signerPrivateKey"`
	Signature        string `json:"signature"`
}

// domain checks the domain fields and separator
func (c *checker) domain(v attestationVector) common.Hash {
	c.eq("domain.name", eip712.DomainName, v.Domain.Name)
	c.eq("domain.version", eip712.DomainVersion, v.Domain.Version)
	sep, err := eip712.Domain{
		ChainID:           big.NewInt(v.Domain.ChainID),
		VerifyingContract: c.address("domain.verifyingContract", v.Domain.VerifyingContract),
	}.Separator()
	c.err("domain", err)
	c.hex("domainSeparator", sep.Bytes(), v.DomainSeparator)
	return sep
}

func (c *checker) mintHash(v attestationVector) common.Hash {
	m := v.Message
	key := eip712.RecordKey(m.RecordID)
	c.hex("recordKey", key[:], m.RecordKey)
	h, err := eip712.MintAttestation{
		Auditor:        c.address("auditor", m.Auditor),
		ProfileDigest:  c.hash("profileDigest", m.ProfileDigest),
		RecordKey:      key,
		MetadataDigest: c.hash("metadataDigest", m.MetadataDigest),
		Amount:         c.uint("amount", m.Amount),
		Nonce:          c.uint("nonce", m.Nonce),
		ValidUntil:     m.ValidUntil,
		Vault:          c.address("vault", m.Vault),
	}.HashStruct()
	c.err("message", err)
	return h
}

func (c *checker) signature(name string, digest common.Hash, privateKey, sig, signer string) {
	want := strings.ToLower(signer)
	key, err := crypto.HexToECDSA(strings.TrimPrefix(privateKey, "0x"))
	if err != nil {
		c.err(name+" key", err)
	} else {
		c.hex(name+" key address", crypto.PubkeyToAddress(key.PublicKey).Bytes(), want)
	}
	got, err := eip712.Recover(digest, c.bytes(name, sig, 65))
	c.err(name, err)
	c.hex(name+" signer", got.Bytes(), want)
}

func (c *checker) attestation(v attestationVector, structHash func() common.Hash) {
	sep := c.domain(v)
	hs := structHash()
	c.hex("hashStruct", hs.Bytes(), v.HashStruct)
	digest := eip712.Digest(sep, hs)
	c.hex("digest", digest.Bytes(), v.Digest)
	c.signature("signature", digest, v.SignerPrivateKey, v.Signature, v.Message.Auditor)
}

func checkMint(c *checker, raw []byte) {
	var v attestationVector
	if c.decode(raw, &v) {
		c.attestation(v, func() common.Hash { return c.mintHash(v) })
	}
}

func checkBurn(c *checker, raw []byte) {
	var v attestationVector
	if !c.decode(raw, &v) {
		return
	}
	c.attestation(v, func() common.Hash {
		m := v.Message
		id := crypto.Keccak256Hash([]byte(m.BurnID))
		c.hex("operationId", id.Bytes(), m.OperationID)
		h, err := eip712.BurnAttestation{
			Auditor:        c.address("auditor", m.Auditor),
			ProfileDigest:  c.hash("profileDigest", m.ProfileDigest),
			OperationID:    id,
			MetadataDigest: c.hash("metadataDigest", m.MetadataDigest),
			Amount:         c.uint("amount", m.Amount),
			Nonce:          c.uint("nonce", m.Nonce),
			ValidUntil:     m.ValidUntil,
			Vault:          c.address("vault", m.Vault),
		}.HashStruct()
		c.err("message", err)
		return h
	})
}

func checkSafeAuditor(c *checker, raw []byte) {
	var v struct {
		attestationVector
		Safe struct {
			Address   string   `json:"address"`
			Owners    []string `json:"owners"`
			Threshold int      `json:"threshold"`
		} `json:"safe"`
		SafeDomainTypehash  string `json:"safeDomainTypehash"`
		SafeMessageTypehash string `json:"safeMessageTypehash"`
		SafeDomainSeparator string `json:"safeDomainSeparator"`
		SafeMessageHash     string `json:"safeMessageHash"`
		OwnerSignatures     []struct {
			Owner      string `json:"owner"`
			PrivateKey string `json:"privateKey"`
			Signature  string `json:"signature"`
		} `json:"ownerSignatures"`
		CombinedSignature string `json:"combinedSignature"`
	}
	if !c.decode(raw, &v) {
		return
	}
	digest := eip712.Digest(c.domain(v.attestationVector), c.mintHash(v.attestationVector))
	c.hex("digest", digest.Bytes(), v.Digest)

	safe := c.address("safe.address", v.Safe.Address)
	c.hex("auditor is the Safe", safe.Bytes(), v.Message.Auditor)
	c.hex("safeDomainTypehash", crypto.Keccak256([]byte(eip712.SafeDomainTypeString)), v.SafeDomainTypehash)
	c.hex("safeMessageTypehash", crypto.Keccak256([]byte(eip712.SafeMessageTypeString)), v.SafeMessageTypehash)
	chainID := big.NewInt(v.Domain.ChainID)
	sep, err := eip712.SafeDomainSeparator(chainID, safe)
	c.err("safe domain", err)
	c.hex("safeDomainSeparator", sep.Bytes(), v.SafeDomainSeparator)
	msg, err := eip712.SafeMessageHash(chainID, safe, digest)
	c.err("safe message", err)
	c.hex("safeMessageHash", msg.Bytes(), v.SafeMessageHash)

	sigs := map[common.Address][]byte{}
	for _, s := range v.OwnerSignatures {
		name := "owner " + s.Owner
		if !slices.Contains(v.Safe.Owners, s.Owner) {
			c.err(name, errors.New("not in safe.owners"))
		}
		c.signature(name, msg, s.PrivateKey, s.Signature, s.Owner)
		sigs[c.address(name, s.Owner)] = c.bytes(name, s.Signature, 65)
	}
	if len(sigs) < v.Safe.Threshold {
		c.err("ownerSignatures", errors.New("fewer than safe.threshold"))
	}
	combined, err := eip712.CombineSafeSignatures(sigs)
	c.err("combine", err)
	c.hex("combinedSignature", combined, v.CombinedSignature)
}

func checkERC7943(c *checker, raw []byte) {
	type entry struct {
		Signature string `json:"signature"`
		Selector  string `json:"selector"`
		Topic0    string `json:"topic0"`
	}
	var v struct {
		InterfaceID    string           `json:"interfaceId"`
		Functions      map[string]entry `json:"functions"`
		Events         map[string]entry `json:"events"`
		Errors         map[string]entry `json:"errors"`
		PlatformErrors map[string]entry `json:"platformErrors"`
	}
	if !c.decode(raw, &v) {
		return
	}
	check := func(kind string, m map[string]entry, want func(entry) string, size int) {
		c.nonEmpty(kind, len(m))
		for name, e := range m {
			c.eq(kind+" name", strings.SplitN(e.Signature, "(", 2)[0], name)
			c.hex(kind+" "+name, crypto.Keccak256([]byte(e.Signature))[:size], want(e))
		}
	}
	selector := func(e entry) string { return e.Selector }
	check("function", v.Functions, selector, 4)
	check("event", v.Events, func(e entry) string { return e.Topic0 }, 32)
	check("error", v.Errors, selector, 4)
	check("platform error", v.PlatformErrors, selector, 4)

	// ERC-165: XOR of all selectors
	id := make([]byte, 4)
	for _, f := range v.Functions {
		for i, b := range crypto.Keccak256([]byte(f.Signature))[:4] {
			id[i] ^= b
		}
	}
	c.hex("interfaceId", id, v.InterfaceID)
}

func hashPair(a, b []byte) []byte {
	if bytes.Compare(a, b) > 0 {
		a, b = b, a
	}
	return crypto.Keccak256(a, b)
}

func checkIncomeMerkle(c *checker, raw []byte) {
	var v struct {
		LeafEncoding []string `json:"leafEncoding"`
		Cases        []struct {
			Name    string `json:"name"`
			Root    string `json:"root"`
			Entries []struct {
				Account string   `json:"account"`
				Amount  string   `json:"amount"`
				Leaf    string   `json:"leaf"`
				Proof   []string `json:"proof"`
			} `json:"entries"`
		} `json:"cases"`
	}
	if !c.decode(raw, &v) {
		return
	}
	c.eq("leafEncoding", "address,uint256", strings.Join(v.LeafEncoding, ","))
	c.nonEmpty("cases", len(v.Cases))
	for _, k := range v.Cases {
		n := len(k.Entries)
		c.nonEmpty(k.Name, n)
		if n == 0 {
			continue
		}
		leaves := make([][]byte, n)
		for i, e := range k.Entries {
			account := c.address(k.Name+" account", e.Account)
			amount := c.uint(k.Name+" amount", e.Amount)
			leaves[i] = crypto.Keccak256(crypto.Keccak256(
				common.LeftPadBytes(account.Bytes(), 32), common.LeftPadBytes(amount.Bytes(), 32)))
			c.hex(k.Name+" leaf "+e.Account, leaves[i], e.Leaf)
		}

		// StandardMerkleTree layout: sorted leaves fill the array from its end
		sorted := slices.Clone(leaves)
		slices.SortFunc(sorted, bytes.Compare)
		nodes := make([][]byte, 2*n-1)
		for i, l := range sorted {
			nodes[len(nodes)-1-i] = l
		}
		for i := n - 2; i >= 0; i-- {
			nodes[i] = hashPair(nodes[2*i+1], nodes[2*i+2])
		}
		c.hex(k.Name+" root", nodes[0], k.Root)

		for i, e := range k.Entries {
			var proof []string
			at := slices.IndexFunc(nodes, func(b []byte) bool { return bytes.Equal(b, leaves[i]) })
			for ; at > 0; at = (at - 1) / 2 {
				sibling := at + 1
				if at%2 == 0 {
					sibling = at - 1
				}
				proof = append(proof, common.BytesToHash(nodes[sibling]).Hex())
			}
			c.eq(k.Name+" proof "+e.Account, strings.Join(proof, ","), strings.ToLower(strings.Join(e.Proof, ",")))
		}
	}
}
