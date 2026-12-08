---
title: Release 1.22
description: 'cert-manager release notes: cert-manager 1.22'
---

cert-manager is the easiest way to automatically manage certificates in Kubernetes and OpenShift clusters.

cert-manager 1.22 includes:

- TODO

## Major Themes

### Experimental: use the external Vault issuer

The Vault issuer is moving out of cert-manager and into its own project,
[vault-issuer](https://github.com/cert-manager/vault-issuer).
This is the first step of the [issuer migration](https://github.com/cert-manager/community/blob/main/ROADMAP.md#issuer-migration) in the cert-manager roadmap.

The Helm chart has a new option, `externalIssuers.vault`.
When you set it to `true`, the chart installs vault-issuer next to cert-manager and turns off the built-in Vault signing controllers.
vault-issuer uses your existing Vault `Issuer` and `ClusterIssuer` resources, so you do not need to change them.
See [Using the external Vault issuer](../../configuration/vault.md#using-the-external-vault-issuer) for the steps and the known limitations.

> ⚠️ This option is experimental and vault-issuer is not yet ready for production use.
> The option is `false` by default, and the Vault issuer that is built in to cert-manager is still the default.

Please try it in a test cluster and [report any problems](https://github.com/cert-manager/vault-issuer/issues).
([#9566](https://github.com/cert-manager/cert-manager/pull/9566))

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
