# Versioning

Releases follow semantic versioning. One version covers the schemas, type strings, vectors, texts and
Go packages.

| Change | Version |
| --- | --- |
| A file format changes so that a valid document becomes invalid, or the reverse | major |
| An EIP-712 domain value or type string changes | major |
| Canonicalization gives different bytes, a different digest or a different CID | major |
| An existing vector changes or is removed | major |
| An exported Go identifier is removed or changes incompatibly | major |
| A new format, vector or Go package is added | minor |
| Text is clarified, or a bug is fixed without any effect listed above | patch |

If the code disagrees with a vector, the vector is right and the code is fixed.

A new format that is not yet stable has version `v0` and can change in a minor release. The formats in
`v1.0.0` are all stable.

From `v2` on, the Go module path ends in the major version: `github.com/devlab-rwa/rwa-spec/v2`.

## Format versions

These values are part of the documents and do not follow the release number.

| Format | Version |
| --- | --- |
| Asset profile, `profileVersion` | `1.0` |
| Metadata, `platformVersion` | `1.0` |
| `.rwa` package manifest, `packageVersion` | `1.0` |
| Asset schema dialect | `rwa-profile-assetSchema/1` |
| EIP-712 domain `RWA-Supply-Attestation` | `1` |
