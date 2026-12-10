---
title: Release 1.22
description: 'cert-manager release notes: cert-manager 1.22'
---

cert-manager is the easiest way to automatically manage certificates in Kubernetes and OpenShift clusters.

cert-manager 1.22 includes:

- A new default curve for ECDSA private keys: P-384 instead of P-256
- TODO

## Major Themes

### ECDSA Certificates now default to P-384

The default curve for ECDSA private keys has changed from P-256 to P-384. This
affects Certificates that set `spec.privateKey.algorithm: ECDSA` without
setting `spec.privateKey.size`. P-256 remains fully supported; only the
implicit default changes.

Following Chrome's [announcement](https://blog.google/security/keeping-https-connections-safe-in-chrome/)
that it will distrust CAs using P-256, recent cryptographic developments make
it prudent to be wary of 256-bit elliptic curves for ECC.

P-384 is the new default, in line with the minimum requirements for CAs.

A longer term replacement for ECDSA signatures is ML-DSA; using different curves is a stop-gap.
For more details on ML-DSA, see [Post-quantum certificates (ML-DSA)](../../usage/post-quantum.md).

Upgrading does not re-issue anything by itself: a stored P-256 key still
satisfies a Certificate that leaves `spec.privateKey.size` unset, so affected
Certificates stay `Ready` and keep their current key and certificate until
they are next issued.

Note that the current assumption is that all curves of a similar size to P-256 are impacted by the development
which led to Chrome's announcement. That implies that Ed25519 is also affected.

Ed25519 certificates will remain supported the same as P-256; if using Ed25519, consider
moving to a different curve, to RSA or ideally to ML-DSA.

> 📖 Read [Upgrading from v1.21 to v1.22](../upgrading/upgrading-1.21-1.22.md)
> for how to move a Certificate sooner, how to stay on P-256, and what to
> check before upgrading.

### TODO

## Community

As always, we'd like to thank all of the community members who helped in this release cycle, including all below who merged a PR and anyone that helped by commenting on issues, testing, or getting involved in cert-manager meetings. We're lucky to have you involved.

A special thanks to:

{/* BEGIN contributors */}
- TODO
{/* END contributors */}

for their contributions, comments and support!

Also, thanks to the cert-manager maintainer team for their help in this release:

{/* BEGIN maintainers */}
- [`@SgtCoDFish`](https://github.com/SgtCoDFish)
- [`@ThatsMrTalbot`](https://github.com/ThatsMrTalbot)
- [`@erikgb`](https://github.com/erikgb)
- [`@hjoshi123`](https://github.com/hjoshi123)
- [`@inteon`](https://github.com/inteon)
- [`@maelvls`](https://github.com/maelvls)
- [`@munnerz`](https://github.com/munnerz)
- [`@wallrj`](https://github.com/wallrj)
- [`@wallrj-cyberark`](https://github.com/wallrj-cyberark)
{/* END maintainers */}

And finally, thanks to the cert-manager steering committee for their feedback in this release cycle:

{/* BEGIN steerers */}
- [`@FlorianLiebhart`](https://github.com/FlorianLiebhart)
- [`@TrilokGeer`](https://github.com/TrilokGeer)
- [`@ianarsenault`](https://github.com/ianarsenault)
- [`@ssyno`](https://github.com/ssyno)
{/* END steerers */}

{/* BEGIN changelog v1.22.0 */}
## `v1.22.0`

### Feature

TODO

### Documentation

TODO

### Bug or Regression

TODO

### Other (Cleanup or Flake)

TODO

{/* END changelog v1.22.0 */}
