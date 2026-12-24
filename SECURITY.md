# Security policy

## Reporting a vulnerability

Report vulnerabilities privately through GitHub: open the repository's **Security** tab and choose
**Report a vulnerability**. Do not open a public issue, pull request or discussion for a security
problem.

Include the version, an input that reproduces the problem, the result you got and the result you
expected. You should get a first response within a week. Fixes go into the next release; older
releases do not get backported fixes.

## What counts as a vulnerability

- Two different documents get the same digest, other than by differing only in JSON formatting or
  in number spellings that round to the same float64.
- One document gets different digests, or is accepted by one implementation of the dialect and
  rejected by another.
- `go/eip712` computes a digest that differs from the contracts, or recovers a wrong signer.
- A small input makes the library crash or use unbounded time or memory.
- `rwa-spec vectors verify` passes on a changed vector.

The private keys in `vectors/` are public development keys, not a leak.
