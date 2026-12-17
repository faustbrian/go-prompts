# Release process

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API](api.md)

The stable v1 line began with v1.0.0. A release candidate must start from a
clean clone with `GOWORK=off`, pass `scripts/check.sh` and CI, retained fuzz budgets,
mutation review, benchmark budgets, documentation and example checks, platform
CI, dependency review, vulnerability and license review, SBOM generation,
reproducibility, provenance, and signing.

Freeze the release commit before evidence generation. Update the changelog with
every user-visible behavior and compatibility decision. Tag only the verified
commit, build archives from Git objects rather than a working tree, publish
checksums and an SBOM, attest provenance, sign the release, and verify every
artifact after download.

The source archive builder requires Git 2.40 or newer so root and module
subtree exports use the frozen commit timestamp rather than the build time.

Comparative engine and binary-size evidence is recorded in the isolated
benchmark module. The completed manual accessibility matrix and its exact claim
boundary are recorded in `docs/accessibility-review.md`.

CI's apidiff comparison validates the public API;
`scripts/check-reproducible-source.sh` retains source-archive determinism and
`scripts/check-docs.sh` includes the owned accessibility-review tool and
examples. See [contributor verification](../CONTRIBUTING.md#verification) for a
disposable-cache session. An intentional incompatible public change must follow
the stable-major compatibility policy.

The root module uses `v*` tags. Release operators run the complete release
gate, build and verify the archive, SBOM, checksums, signatures, and provenance,
then publish the verified tag and assets as a GitHub release. The repository CI
workflow covers pull requests, main pushes, scheduled checks, and manually
requested release rehearsals; it does not publish releases. CodeQL runs on
changes, main, and a weekly schedule; dependency review enforces
moderate-severity and license policy on module changes.
