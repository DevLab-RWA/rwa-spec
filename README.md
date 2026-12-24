# rwa-spec

Formats, EIP-712 types, JSON schemas, test vectors and the shared Go library behind the DevLab RWA
tools.

Several programs handle the same asset profile, metadata and auditor signature. They must all compute
the same bytes and hashes, or a valid signature fails on chain. This repository defines those formats
and holds known answers to check any implementation against. The formats come from
[rwa-platform-evm](https://github.com/DevLab-RWA/rwa-platform-evm).

## Quick start

Go 1.26.12 or later is required. Check the vectors:

```
go install github.com/devlab-rwa/rwa-spec/cmd/rwa-spec@latest
rwa-spec vectors verify
```

If your repository keeps a copy of the vectors, check it in CI. The command fails when a file
differs from the released one:

```
rwa-spec vectors verify --dir path/to/vectors
```

Use the library:

```
go get github.com/devlab-rwa/rwa-spec
```

```go
canonical, err := canon.Canonicalize(profileJSON) // RFC 8785
if err != nil {
	return err
}
id, digest := cid.FromCanonical(canonical) // CIDv1 and profileDigest
```

## Contents

| Path | What it holds |
| --- | --- |
| `schemas/` | JSON schemas and structural limits |
| `eip712/` | signing domain, type strings and digest construction |
| `vectors/` | nine sets of test vectors |
| `spec/` | asset profile, schema dialect, roles and redemption rules |
| `VERSIONING.md` | what can change in which version |

| Go package | What it does |
| --- | --- |
| `go/canon` | RFC 8785 canonical JSON with size and depth limits |
| `go/cid` | SHA-256 digest and CIDv1 of canonical bytes |
| `go/dialect` | compiles an `assetSchema` and validates asset data |
| `go/eip712` | type hashes, digests, Safe message hash, signer recovery |
| `go/docref` | document reference `{uri, sha256}` and content check |
| `go/lei` | LEI format and check digits |

The root package embeds `schemas/`, `eip712/` and `vectors/` as `rwaspec.Files`.

## Writing another implementation

Start with `spec/asset-profile.md` and `eip712/types.md`, then reproduce every file in `vectors/`.
Each file describes its own fields. Treat them as read-only: some comments inside still name paths
in the platform repository, because the files are kept byte for byte.

The private keys in `vectors/` are the public Anvil development keys. Never send funds to them.

## Limitations

- The library checks form and hashes. It does not check that an asset exists, that a document is
  true, or that an LEI is registered.
- `go/eip712` recovers signatures of ordinary accounts. Checking an ERC-1271 contract signature needs a
  call to the chain, which this library does not make.
- `go/docref` never downloads a document. You supply the bytes.
- Canonicalization rounds JSON numbers to float64, as RFC 8785 requires. Put amounts in strings.
- Only Go packages are provided. The schemas alone do not express every rule, such as the LEI check
  digits; `spec/` has the full list.
- The code has not had an external security review.

## License

Apache-2.0. See [LICENSE](LICENSE).
