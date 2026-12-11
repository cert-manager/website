---
title: Release 1.22
description: 'cert-manager release notes: cert-manager 1.22'
---

cert-manager is the easiest way to automatically manage certificates in Kubernetes and OpenShift clusters.

:::warning
These are **draft release notes**. cert-manager v1.22 is currently a pre-release and is **not recommended for use in production**. The final release notes will be published when v1.22.0 is released.
:::

cert-manager 1.22 includes:

**New features:**
- Alpha support for ML-DSA (post-quantum) private keys, behind the `MLDSAPrivateKeys` feature gate
- Per-issuer control of ACME Renewal Information (ARI) with `renewalInformationSource`, and `status.acme.ari.certID` on Certificates
- Per-solver DNS-01 propagation check nameservers, including DNS-over-HTTPS
- An optional `workspaceID` field on the Venafi NGTS issuer
- An experimental Helm option, `externalIssuers.vault`, which installs the external [vault-issuer](https://github.com/cert-manager/vault-issuer) in place of the in-tree Vault issuer
- Configurable PEM size limits on the webhook
- Metrics for dynamically generated serving certificates, and a `certmanager_build_info` metric
- An `EXPIRATION` column in `kubectl get certificate -o wide`
- A PROXY protocol listener option on the ACME HTTP-01 solver

**Breaking and potentially breaking changes:**
- ECDSA Certificates now default to the P-384 curve instead of P-256
- ECDSA and Ed25519 Certificates with no `spec.usages` no longer request `key encipherment`
- Stricter validation of Certificates, CertificateRequests and Issuers in the webhook and the CA and SelfSigned issuers
- The CA and SelfSigned issuers no longer sign custom extended key usage OIDs
- `cnameStrategy: Follow` no longer follows CNAME records synthesized by a wildcard record
- ACME HTTP-01 solver images older than v1.22 crash when the controller uses a non-default log format

## Major Themes

### ECDSA Certificates now default to P-384

> ⚠️ Potentially breaking change

The default curve for ECDSA private keys has changed from P-256 to P-384. This
affects Certificates that set `spec.privateKey.algorithm: ECDSA` without
setting `spec.privateKey.size`. P-256 remains fully supported; only the
implicit default changes
([cert-manager/cert-manager#9685](https://github.com/cert-manager/cert-manager/pull/9685)).

Following Chrome's [announcement](https://blog.google/security/keeping-https-connections-safe-in-chrome/)
that it will distrust CAs using P-256, recent cryptographic developments make
it prudent to be wary of 256-bit elliptic curves for ECC.

P-384 is the new default, in line with the minimum requirements for CAs detailed
in the Chrome announcement.

A longer term replacement for ECDSA signatures is ML-DSA; using different curves is a stop-gap.
For more details on ML-DSA, see [Post-quantum certificates (ML-DSA)](../../usage/post-quantum.md).

Upgrading does not re-issue anything by itself: a stored P-256 key still
satisfies a Certificate that leaves `spec.privateKey.size` unset, so affected
Certificates stay `Ready` and keep their current key and certificate until
they are next issued.

> 📖 Read [Upgrading from v1.21 to v1.22](../upgrading/upgrading-1.21-1.22.md)
> for how to move a Certificate sooner, how to stay on P-256, and what to
> check before upgrading.
### ECDSA and Ed25519 Certificates no longer request `key encipherment`

> ⚠️ Action required

A Certificate with an ECDSA or Ed25519 private key and no `spec.usages` now requests the `digital signature` key usage only.
Previously it also requested `key encipherment`, which RFC 8813 and RFC 8410 do not allow for those keys.
This fixes issuance from CAs that reject it, such as AWS Certificate Manager
([cert-manager/cert-manager#9599](https://github.com/cert-manager/cert-manager/pull/9599)).

Existing certificates are not reissued. The new default applies when each Certificate is next renewed.

External issuers that check the CSR key usages with the cert-manager library will reject these requests until they are updated.
This includes issuers built with issuer-lib that call `CertificateTemplate()`
([cert-manager/issuer-lib#572](https://github.com/cert-manager/issuer-lib/issues/572)).
Until your issuer is updated, set `spec.usages` explicitly on affected Certificates.

### Stricter validation

> ⚠️ Potentially breaking change

Several checks that were held back from the 1.21 patch releases are in 1.22.
Each rejects input that previously produced a broken or unexpected certificate.
In most cases an existing resource that already breaks the new rule can still be updated, as long as you do not change the affected field.

- The webhook rejects duplicate `dnsNames` and `ipAddresses` on a Certificate
  ([cert-manager/cert-manager#9322](https://github.com/cert-manager/cert-manager/pull/9322)).
- The webhook validates `renewBeforePercentage` against the effective `renewBefore`, matching the renewal scheduler.
  A Certificate whose effective `renewBefore` is under 5 minutes is rejected
  ([cert-manager/cert-manager#9129](https://github.com/cert-manager/cert-manager/pull/9129)).
- The webhook rejects invalid CIDRs in `spec.nameConstraints`, and a `windowDuration` that is not greater than 0 in `spec.renewal.windows`
  ([cert-manager/cert-manager#9184](https://github.com/cert-manager/cert-manager/pull/9184),
  [cert-manager/cert-manager#9109](https://github.com/cert-manager/cert-manager/pull/9109)).
- The webhook rejects a DNS-01 solver that sets `acmeDNS` together with another provider
  ([cert-manager/cert-manager#9623](https://github.com/cert-manager/cert-manager/pull/9623)).
- PEM blocks with the wrong label are rejected, even if their contents are valid
  ([cert-manager/cert-manager#9156](https://github.com/cert-manager/cert-manager/pull/9156)).
- `spec.literalSubject` follows RFC 4514 more strictly, after an upgrade of go-ldap
  ([cert-manager/cert-manager#9127](https://github.com/cert-manager/cert-manager/pull/9127)).

### The CA and SelfSigned issuers no longer sign custom extended key usage OIDs

> ⚠️ Potentially breaking change

The CA and SelfSigned issuers now reject a CSR that contains an extended key usage OID that cert-manager does not recognize
([cert-manager/cert-manager#9676](https://github.com/cert-manager/cert-manager/pull/9676)).
The request fails with the reason `SigningError` (CA) or `ErrorGenerating` (SelfSigned).

Until now, you could build a CSR by hand with a custom OID, put it in a CertificateRequest, and these issuers signed it with the OID.
That was never a designed feature.
The OID was not checked against `spec.usages`, so an approver could not see it.

You are affected if you create CertificateRequest or CertificateSigningRequest resources with hand-built CSRs that contain such an OID.
The custom OIDs that users have asked for include the MongoDB cluster and client roles, the Open Connectivity Foundation device identity, and Active Directory smart card logon.

You are not affected if:

- you only use Certificate resources. cert-manager builds those CSRs from `spec.usages`, which has no custom OIDs;
- you use the Vault, Venafi or ACME issuers, or an external issuer. They forward the CSR, and the CA behind them decides.

There is now no way to get a custom extended key usage OID from the CA or SelfSigned issuers.
To fix a failing request, remove the OID from the CSR or use an issuer that supports it.

We want to design a supported way to request these OIDs.
If you need one, please add the OID and the issuer that you use to
[cert-manager/cert-manager#7751](https://github.com/cert-manager/cert-manager/issues/7751), where we are collecting the use cases.

### ML-DSA (post-quantum) private keys

cert-manager 1.22 adds alpha support for ML-DSA (FIPS 204) private keys for the SelfSigned and CA issuers.
It is behind the `MLDSAPrivateKeys` feature gate, which is off by default
([cert-manager/cert-manager#9469](https://github.com/cert-manager/cert-manager/pull/9469)).
See [Post-quantum cryptography](../../usage/post-quantum.md) for how to enable it and which issuers support it.

### ACME

- **Renewal Information (ARI):** a new ACME issuer field, `renewalInformationSource`, lets you turn ARI off for one issuer by setting it to `None`. It defaults to `ARI`, and ARI still needs the alpha `ACMEUseARI` feature gate
  ([cert-manager/cert-manager#9060](https://github.com/cert-manager/cert-manager/pull/9060)).
  The new `status.acme.ari.certID` field lets cert-manager fetch ARI again after each issuance
  ([cert-manager/cert-manager#9203](https://github.com/cert-manager/cert-manager/pull/9203)).
- **DNS-01 nameservers per solver:** a new `nameservers` field on the DNS-01 solver overrides the global `--dns01-recursive-nameservers` flag. It accepts plain DNS and DNS-over-HTTPS addresses
  ([cert-manager/cert-manager#8766](https://github.com/cert-manager/cert-manager/pull/8766)).
- **Wildcard CNAMEs:** `cnameStrategy: Follow` no longer follows a CNAME that a wildcard record such as `*.example.com` synthesizes.
  If you delegate DNS-01 challenges with a wildcard record, create an explicit CNAME at `_acme-challenge.<domain>` instead
  ([cert-manager/cert-manager#8639](https://github.com/cert-manager/cert-manager/pull/8639)).
- **Solver log format:** HTTP-01 solver Pods now use the controller's log format.
  Solver images older than v1.22 do not accept the new flag.
  If you pin `--acme-http01-solver-image` to an older tag and use a non-default log format, the solver Pod will crash-loop
  ([cert-manager/cert-manager#9428](https://github.com/cert-manager/cert-manager/pull/9428)).
- **Finalization:** cert-manager now handles ACME servers that omit the `Location` header from the finalize response, such as Pebble v2.9.0 and later. It also bounds the wait for an order stuck in the `processing` state
  ([cert-manager/cert-manager#9430](https://github.com/cert-manager/cert-manager/pull/9430),
  [cert-manager/cert-manager#9463](https://github.com/cert-manager/cert-manager/pull/9463)).

### Experimental: external Vault issuer

A new Helm option, `externalIssuers.vault`, installs [vault-issuer](https://github.com/cert-manager/vault-issuer) as a sub-chart.
It also turns off the in-tree Vault controllers.
The option is experimental and off by default
([cert-manager/cert-manager#9566](https://github.com/cert-manager/cert-manager/pull/9566)).

### Server-side apply fixes

With the `ServerSideApply` feature gate enabled, the ingress-shim and issuing controllers no longer drop Certificate spec fields such as `revisionHistoryLimit` and `status.failedIssuanceAttempts`
([cert-manager/cert-manager#8793](https://github.com/cert-manager/cert-manager/pull/8793)).
The ingress-shim now owns the whole Certificate spec it derives, so manual edits to those fields are reverted. Set them with annotations on the Ingress or Gateway instead
([cert-manager/cert-manager#9268](https://github.com/cert-manager/cert-manager/pull/9268)).

## Community

As always, we'd like to thank all of the community members who helped in this release cycle, including all below who merged a PR and anyone that helped by commenting on issues, testing, or getting involved in cert-manager meetings. We're lucky to have you involved.

A special thanks to:

{/* BEGIN contributors */}
- [`@A-RYAN-1`](https://github.com/A-RYAN-1)
- [`@Abmun`](https://github.com/Abmun)
- [`@BahaaMattar`](https://github.com/BahaaMattar)
- [`@DrFaust92`](https://github.com/DrFaust92)
- [`@FelixPhipps`](https://github.com/FelixPhipps)
- [`@KR-Ravindra`](https://github.com/KR-Ravindra)
- [`@LunaWhispers`](https://github.com/LunaWhispers)
- [`@NUAAwqy`](https://github.com/NUAAwqy)
- [`@NitinKumar004`](https://github.com/NitinKumar004)
- [`@SaiPisey2`](https://github.com/SaiPisey2)
- [`@SebTardif`](https://github.com/SebTardif)
- [`@annis-souames`](https://github.com/annis-souames)
- [`@arpitjain099`](https://github.com/arpitjain099)
- [`@askalf`](https://github.com/askalf)
- [`@bryne91`](https://github.com/bryne91)
- [`@cvas22`](https://github.com/cvas22)
- [`@efadeev`](https://github.com/efadeev)
- [`@ekanshbannsal`](https://github.com/ekanshbannsal)
- [`@hamodywe`](https://github.com/hamodywe)
- [`@huong8373tt-beep`](https://github.com/huong8373tt-beep)
- [`@joshbarros`](https://github.com/joshbarros)
- [`@jsoref`](https://github.com/jsoref)
- [`@kokhlo`](https://github.com/kokhlo)
- [`@lbarrosby`](https://github.com/lbarrosby)
- [`@lunarwhite`](https://github.com/lunarwhite)
- [`@mateenali66`](https://github.com/mateenali66)
- [`@mindw`](https://github.com/mindw)
- [`@nikolas-sapa`](https://github.com/nikolas-sapa)
- [`@ogulcanaydogan`](https://github.com/ogulcanaydogan)
- [`@pgmpofu`](https://github.com/pgmpofu)
- [`@pujitha24`](https://github.com/pujitha24)
- [`@rohansood10`](https://github.com/rohansood10)
- [`@roshpr`](https://github.com/roshpr)
- [`@sebrandon1`](https://github.com/sebrandon1)
- [`@shakapark`](https://github.com/shakapark)
- [`@shashankvarma499`](https://github.com/shashankvarma499)
- [`@sklirg`](https://github.com/sklirg)
- [`@somaz94`](https://github.com/somaz94)
- [`@speer`](https://github.com/speer)
- [`@spicysharkco`](https://github.com/spicysharkco)
- [`@sueun-dev`](https://github.com/sueun-dev)
- [`@thc1006`](https://github.com/thc1006)
- [`@usmanmateen`](https://github.com/usmanmateen)
- [`@wieghx`](https://github.com/wieghx)
- [`@yeonhwanp`](https://github.com/yeonhwanp)
- [`@yogeshbendre`](https://github.com/yogeshbendre)
- [`@zak905`](https://github.com/zak905)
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

{/* BEGIN changelog v1.22.0-beta.0 */}
## `v1.22.0-beta.0`

Changes since `v1.21.0`:

### Feature

- ACME HTTP-01 solver Pods now use the controller's log format: when the controller runs with a non-default format such as `json`, the solver gets `--logging-format` with the same value. Upgrade note: solver images older than v1.22 do not accept this flag, so if you use a non-default controller log format and pin `--acme-http01-solver-image` to an older tag, the solver Pod will crash-loop. Use a v1.22 or newer solver image, or keep the controller on `text`. ([`#9428`](https://github.com/cert-manager/cert-manager/pull/9428), [`@SaiPisey2`](https://github.com/SaiPisey2))
- Add `nameservers` field to the DNS01 solver configuration on Issuer and ClusterIssuer, allowing per-solver DNS01 propagation check nameservers that override the global `--dns01-recursive-nameservers` controller flag. Supports plain DNS (`<ip>:<port>`) and DNS-over-HTTPS (`https://...`) entries. ([`#8766`](https://github.com/cert-manager/cert-manager/pull/8766), [`@ThatsMrTalbot`](https://github.com/ThatsMrTalbot))
- Add a new flag --proxy-protocol on acmesolver binary to enable the proxy header on listener ([`#9412`](https://github.com/cert-manager/cert-manager/pull/9412), [`@shakapark`](https://github.com/shakapark))
- Add direct configurable `runtimeClassName` support for ACME HTTP01 solver pods. ([`#8976`](https://github.com/cert-manager/cert-manager/pull/8976), [`@jsoref`](https://github.com/jsoref))
- Add support for configurable PEM Limits on the Admissions Webhook. ([`#8971`](https://github.com/cert-manager/cert-manager/pull/8971), [`@yeonhwanp`](https://github.com/yeonhwanp))
- Add the `certmanager_build_info` metric to the controller, webhook and cainjector. ([`#9552`](https://github.com/cert-manager/cert-manager/pull/9552), [`@cvas22`](https://github.com/cvas22))
- Added alpha support for ML-DSA (FIPS 204) private keys behind the `MLDSAPrivateKeys` feature gate, for the SelfSigned and CA issuers. ([`#9469`](https://github.com/cert-manager/cert-manager/pull/9469), [`@FelixPhipps`](https://github.com/FelixPhipps))
- Added an EXPIRATION column to `kubectl get certificate -o wide` output, showing the certificate's `status.notAfter` time. ([`#9080`](https://github.com/cert-manager/cert-manager/pull/9080), [`@sebrandon1`](https://github.com/sebrandon1))
- Added the `renewalInformationSource` field to the ACME issuer, so that ACME Renewal Information can be turned off for one issuer with `None`. It defaults to `ARI` and needs the `ACMEUseARI` feature gate. ([`#9060`](https://github.com/cert-manager/cert-manager/pull/9060), [`@hjoshi123`](https://github.com/hjoshi123))
- Added the `certmanager_dynamic_serving_ca_expiration_timestamp_seconds`, `certmanager_dynamic_serving_certificate_expiration_timestamp_seconds` and `certmanager_dynamic_serving_certificate_signings_total` metrics to the webhook, cainjector and controller, which make it possible to alert on dynamically generated serving certificates (e.g. the webhook certificate) that are about to expire or fail to be renewed. ([`#9432`](https://github.com/cert-manager/cert-manager/pull/9432), [`@efadeev`](https://github.com/efadeev))
- Added the `externalIssuers` map and the `externalIssuers.vault` option (default `false`) to the Helm chart. When `true`, the chart installs vault-issuer (https://github.com/cert-manager/vault-issuer) as a sub-chart and disables the in-tree Vault CertificateRequest and CertificateSigningRequest controllers. `vault-issuer.app.issuer.clusterResourceNamespace` must match cert-manager's `clusterResourceNamespace`; the chart fails to render if they differ. This option is experimental. ([`#9566`](https://github.com/cert-manager/cert-manager/pull/9566), [`@hjoshi123`](https://github.com/hjoshi123))
- Change the default curve for ECDSA certificates to P-384 from P-256. Existing certificates keep their P-256 key until they are next issued. ([`#9685`](https://github.com/cert-manager/cert-manager/pull/9685), [`@SgtCoDFish`](https://github.com/SgtCoDFish))
- DNS Cache was refactored to no longer grow unbounded ([`#8973`](https://github.com/cert-manager/cert-manager/pull/8973), [`@ThatsMrTalbot`](https://github.com/ThatsMrTalbot))
- ListenerSets now inherit the `cert-manager.io/private-key-algorithm` and `cert-manager.io/private-key-size` annotations from their parent Gateway when neither is set on the ListenerSet. ([`#9684`](https://github.com/cert-manager/cert-manager/pull/9684), [`@bryne91`](https://github.com/bryne91))
- Venafi NGTS issuer: add an optional `workspaceID` field to `spec.venafi.ngts` to send certificate requests to a specific NGTS workspace. The go directive in all go.mod files is now 1.27.3, as required by vcert v5.14.0. ([`#9486`](https://github.com/cert-manager/cert-manager/pull/9486), [`@FelixPhipps`](https://github.com/FelixPhipps))

### Design

- Added a design for supporting ML-DSA private keys in cert-manager ([`#9436`](https://github.com/cert-manager/cert-manager/pull/9436), [`@FelixPhipps`](https://github.com/FelixPhipps))
- Made the Ingress and Gateway API shim record a `BadConfig` Warning event when a cert-manager annotation is invalid, instead of only logging the error. ([`#9532`](https://github.com/cert-manager/cert-manager/pull/9532), [`@FelixPhipps`](https://github.com/FelixPhipps))

### Bug or Regression

- ACME DNS-01: `cnameStrategy: Follow` no longer follows a CNAME record that a wildcard record such as `*.example.com` synthesizes. cert-manager now creates the challenge record at `_acme-challenge.` in the zone of that domain. If you use a wildcard record to delegate DNS-01 challenges, create an explicit CNAME record at `_acme-challenge.` instead. ([`#8639`](https://github.com/cert-manager/cert-manager/pull/8639), [`@rohansood10`](https://github.com/rohansood10))
- ACME DNS01: when `cnameStrategy: Follow` is set and the CNAME lookup fails (e.g. SERVFAIL from the configured recursive nameservers), the challenge now fails with a clear, retryable error instead of silently attempting to create the record under the original, unresolved name. ([`#9204`](https://github.com/cert-manager/cert-manager/pull/9204), [`@wallrj`](https://github.com/wallrj))
- ACME: when the `ACMEUseARI` feature gate is enabled, retry a renewal Order without `replaces` when the ACME server rejects it as `unauthorized`, as Let's Encrypt does if the replaced certificate was issued to another account, instead of failing the Order ([`#9514`](https://github.com/cert-manager/cert-manager/pull/9514), [`@usmanmateen`](https://github.com/usmanmateen))
- ACTION REQUIRED: Certificates with an ECDSA or Ed25519 private key and no `spec.usages` now request `digital signature` only, instead of `digital signature` and `key encipherment`, to comply with RFC 8813 and RFC 8410. This fixes issuance from CAs which reject `keyEncipherment` for those keys, such as AWS Certificate Manager. Existing certificates are not re-issued; the new default applies when each Certificate is next renewed. External issuers which check the key usages in the CSR with the cert-manager library will reject these requests until they are updated. This includes issuers built with issuer-lib which call `CertificateTemplate()`; see [cert-manager/issuer-lib#572](https://github.com/cert-manager/issuer-lib/issues/572). Until your issuer is updated, set `spec.usages` explicitly on affected Certificates. ([`#9599`](https://github.com/cert-manager/cert-manager/pull/9599), [`@nikolas-sapa`](https://github.com/nikolas-sapa))
- Added `status.acme.ari.certID` to track issuance of new certs and re-fetch ARI from CA. ([`#9203`](https://github.com/cert-manager/cert-manager/pull/9203), [`@hjoshi123`](https://github.com/hjoshi123))
- Adding, changing or removing `spec.nameConstraints` on a Certificate now triggers a reissue. Previously the issued certificate kept its old name constraints until it was renewed. After upgrading, a Certificate whose `spec.nameConstraints` were edited since it was last issued is reissued. The check is skipped when the `NameConstraints` feature gate is disabled in the controller. ([`#9626`](https://github.com/cert-manager/cert-manager/pull/9626), [`@BahaaMattar`](https://github.com/BahaaMattar))
- Avoid controller panic if a Certificate sets spec.renewal.policy=Disabled ([`#9032`](https://github.com/cert-manager/cert-manager/pull/9032), [`@sklirg`](https://github.com/sklirg))
- Bug fix: replace a failed CertificateRequest that carries no `failureTime` ([`#9328`](https://github.com/cert-manager/cert-manager/pull/9328), [`@kokhlo`](https://github.com/kokhlo))
- Bugfix: the readiness controller no longer records a false "ACME client for issuer not initialised/available" error (or Warning event) for ARI before an issuer's ACME account is ready. ([`#9517`](https://github.com/cert-manager/cert-manager/pull/9517), [`@NUAAwqy`](https://github.com/NUAAwqy))
- CA issuers now accept ECDSA private keys that include a leading `EC PARAMETERS` PEM block, as produced by `openssl ecparam -genkey`. ([`#9294`](https://github.com/cert-manager/cert-manager/pull/9294), [`@annis-souames`](https://github.com/annis-souames))
- Cap ACME server response bodies at 16 MiB to guard against unbounded-body denial-of-service. ([`#9010`](https://github.com/cert-manager/cert-manager/pull/9010), [`@FelixPhipps`](https://github.com/FelixPhipps))
- Cert-manager now records a Warning event on a `Certificate` when CSR generation fails during (re-)issuance, instead of only logging the failure. ([`#9140`](https://github.com/cert-manager/cert-manager/pull/9140), [`@yogeshbendre`](https://github.com/yogeshbendre))
- Changed the CertificateRequest validation message to match the Certificate field for postalCodes ([`#9488`](https://github.com/cert-manager/cert-manager/pull/9488), [`@spicysharkco`](https://github.com/spicysharkco))
- Cloud DNS: challenge cleanup no longer fails when no managed zone matches the domain, so such Challenges are no longer left behind. ([`#9490`](https://github.com/cert-manager/cert-manager/pull/9490), [`@cvas22`](https://github.com/cvas22))
- De-duplicate dnsNames when multiple Gateway/ListenerSet listeners share a Secret ([`#8978`](https://github.com/cert-manager/cert-manager/pull/8978), [`@speer`](https://github.com/speer))
- Do not emit a renewal event when issuance is blocked by the MLDSAPrivateKeys feature gate. ([`#9646`](https://github.com/cert-manager/cert-manager/pull/9646), [`@joshbarros`](https://github.com/joshbarros))
- Fix HTTP-01 stalling for Gateways whose Issuer relies on the ingress-shim for `parentRefs`, and a failed issuance being counted twice, which lengthened the retry backoff. With `ServerSideApply` enabled the shim now owns the whole Certificate spec it derives, so manual edits to those fields are reverted; set them through the ing-like resource's annotations. Enabling that gate where `status.failedIssuanceAttempts` is already set keeps the old value until the next successful issuance. ([`#9268`](https://github.com/cert-manager/cert-manager/pull/9268), [`@lunarwhite`](https://github.com/lunarwhite))
- Fix Issuer/ClusterIssuer stuck at Ready=False/InvalidSolver after a missing ACME DNS-01 solver Secret is created ([`#9042`](https://github.com/cert-manager/cert-manager/pull/9042), [`@SebTardif`](https://github.com/SebTardif))
- Fix Server-Side Apply silently dropping Certificate spec fields (e.g. RevisionHistoryLimit) in the ingress-shim controller, and FailedIssuanceAttempts in the issuing controller. ([`#8793`](https://github.com/cert-manager/cert-manager/pull/8793), [`@lunarwhite`](https://github.com/lunarwhite))
- Fix a nil pointer panic that could crash-loop the cert-manager controller when an existing Certificate had `spec.renewal.windows` with a `windowDuration` that was not greater than 0, an invalid cron expression, or an unknown timezone. Such a Certificate now renews on its `renewBefore` schedule and reports a `WindowError` Ready condition and a Warning event. With the alpha `ACMEUseARI` feature gate enabled, a Certificate that has ACME renewal information renews on that schedule instead, stays Ready, and reports the problem in `status.acme.ari.lastError`.
  The webhook now rejects a `windowDuration` that is not greater than 0 when a Certificate is created or its `spec.renewal` is changed. Existing Certificates are otherwise unaffected, but restoring or re-creating one from an old manifest fails until the value is fixed. ([`#9109`](https://github.com/cert-manager/cert-manager/pull/9109), [`@wallrj`](https://github.com/wallrj))
- Fix certificate renewal windows using February 29 cron schedules across non-leap century years. ([`#9170`](https://github.com/cert-manager/cert-manager/pull/9170), [`@wieghx`](https://github.com/wieghx))
- Fix log spam and dropped Secret informer events for non-cert-manager Secrets, caused by a generics regression introduced in 1.21.0. ([`#9004`](https://github.com/cert-manager/cert-manager/pull/9004), [`@wallrj-cyberark`](https://github.com/wallrj-cyberark))
- Fix the ACME HTTP-01 self check so that `--acme-http01-solver-nameservers` fails over to the next configured DNS server when one does not respond or replies with an error. ([`#9353`](https://github.com/cert-manager/cert-manager/pull/9353), [`@somaz94`](https://github.com/somaz94))
- Fix the Akamai DNS-01 solver treating every Akamai API error (for example 403, 429 or 5xx) as "record not found". `CleanUp` no longer reports success without deleting the TXT record, and `Present` no longer ignores the error. A Challenge whose `CleanUp` fails (for example with revoked or wrong Akamai credentials) now waits in `Terminating` until `CleanUp` succeeds or the finalizer is removed by hand; before, it was deleted and the TXT record was left behind. ([`#9628`](https://github.com/cert-manager/cert-manager/pull/9628), [`@BahaaMattar`](https://github.com/BahaaMattar))
- Fix the Vault issuer AWS auth sending its login request to `/v1/v1/auth/aws/login` when `mountPath` has the default `/v1/auth/aws` form. ([`#9609`](https://github.com/cert-manager/cert-manager/pull/9609), [`@ogulcanaydogan`](https://github.com/ogulcanaydogan))
- Fix validating webhook panics when AdmissionReview requests omit optional fields, by routing identity, approval, and resource validation on the always-present Resource/SubResource fields and denying (rather than silently allowing) requests with an unset or mismatched resource. As a side effect, validation is now also enforced for equivalent-converted requests on non-v1 API versions, which previously could skip validation. ([`#9086`](https://github.com/cert-manager/cert-manager/pull/9086), [`@lunarwhite`](https://github.com/lunarwhite))
- Fixed ACME order finalization against servers that omit the `Location` header from the finalize response, such as Pebble v2.9.0 and later. Previously each finalization failed once and was retried, and the retry could mark the Order as failed.
  The ACME client interface in `pkg/acme/client` gains a `CreateCertFromOrder` method, and `CreateOrderCert` is deprecated. ([`#9430`](https://github.com/cert-manager/cert-manager/pull/9430), [`@wallrj-cyberark`](https://github.com/wallrj-cyberark))
- Fixed HTTP-01 solver cleanup so that a solver ingress, pod or service that has already been deleted no longer fails the cleanup with a NotFound error. ([`#9228`](https://github.com/cert-manager/cert-manager/pull/9228), [`@arpitjain099`](https://github.com/arpitjain099))
- Fixed Helm chart rendering when `global.commonLabels`, `podLabels`, `serviceLabels` or `serviceAccount.labels` collided with a chart-owned label (for example `app.kubernetes.io/name` or `helm.sh/chart`): labels are now merged as a map instead of concatenated as YAML text. ([`#9497`](https://github.com/cert-manager/cert-manager/pull/9497), [`@pgmpofu`](https://github.com/pgmpofu))
- Fixed `spec.literalSubject` rejecting subjects that use lowercase attribute type names such as `cn=` or `o=`. ([`#9556`](https://github.com/cert-manager/cert-manager/pull/9556), [`@lbarrosby`](https://github.com/lbarrosby))
- Fixed a bug where ASN Unmarshal with SAN extension was not getting explicitly tagged for `directoryName` ([`#9130`](https://github.com/cert-manager/cert-manager/pull/9130), [`@sueun-dev`](https://github.com/sueun-dev))
- Fixed a bug where Certificate resources remained in Ready=True state after the certificate expired, because the readiness controller did not re-evaluate certificates at their expiry time. The controller now schedules a re-evaluation at the NotAfter time of each certificate. ([`#8529`](https://github.com/cert-manager/cert-manager/pull/8529), [`@rohansood10`](https://github.com/rohansood10))
- Fixed a bug where `replaces` field was being populated for the wrong issuer on issuer changes ([`#9124`](https://github.com/cert-manager/cert-manager/pull/9124), [`@hjoshi123`](https://github.com/hjoshi123))
- Fixed a bug where whitespace after a comma in the `cert-manager.io/alt-names` annotation was kept in the Certificate's DNS names. ([`#9306`](https://github.com/cert-manager/cert-manager/pull/9306), [`@pujitha24`](https://github.com/pujitha24))
- Fixed a cainjector warning log message that rendered `<panic: runtime error: invalid memory address or nil pointer dereference>` instead of the annotation value when the target Secret lacks the `cert-manager.io/certificate-name` annotation. The panic was caught and recovered by the logging library; cainjector did not crash. ([`#9120`](https://github.com/cert-manager/cert-manager/pull/9120), [`@wallrj`](https://github.com/wallrj))
- Fixed a data race in the ACME HTTP-01 self-check that could occur when custom DNS servers were configured. ([`#9274`](https://github.com/cert-manager/cert-manager/pull/9274), [`@shashankvarma499`](https://github.com/shashankvarma499))
- Fixed a panic in the certificates-issuing controller when a CertificateRequest has a failure time set but no Ready condition. ([`#9118`](https://github.com/cert-manager/cert-manager/pull/9118), [`@thc1006`](https://github.com/thc1006))
- Fixed a race in pkg/scheduler where the cleanup of a fired timer could cancel a newer timer scheduled for the same object, silently dropping a rescheduled poll. ([`#9270`](https://github.com/cert-manager/cert-manager/pull/9270), [`@shashankvarma499`](https://github.com/shashankvarma499))
- Fixed an issuance that could stall indefinitely when an issuer sets `status.failureTime` on a CertificateRequest without a `Ready` condition. Such a request is now treated as a failure: the issuance is failed with reason `Stalled`, retried under the existing exponential backoff, and the CertificateRequest is replaced on the next attempt. ([`#9287`](https://github.com/cert-manager/cert-manager/pull/9287), [`@thc1006`](https://github.com/thc1006))
- Fixed an issue where a Certificate with a non-canonical URI in `spec.uris` (an uppercase scheme, a trailing `#`, etc.) was never issued, because cert-manager kept deleting and recreating the CertificateRequest it had just created from that spec. ([`#9419`](https://github.com/cert-manager/cert-manager/pull/9419), [`@NitinKumar004`](https://github.com/NitinKumar004))
- Fixed an issue where rotating a Certificate's next private key while a CertificateRequest was in flight could mark the issuance as failed and delay it by a backoff, instead of waiting for the request to be rebuilt against the new key. ([`#9116`](https://github.com/cert-manager/cert-manager/pull/9116), [`@thc1006`](https://github.com/thc1006))
- Fixed misleading `<panic: runtime error: invalid memory address or nil pointer dereference>` placeholders in the certificate readiness controller's debug log message "updating status fields", seen when a Certificate's notAfter, notBefore or renewalTime status fields were empty. The panic was caught and recovered by the logging library; cert-manager did not crash. ([`#9117`](https://github.com/cert-manager/cert-manager/pull/9117), [`@wallrj`](https://github.com/wallrj))
- Fixed the ACME orders controller blocking a worker indefinitely when an ACME server leaves a finalized order in the `processing` state. The wait for issuance is now bounded, and processing orders are re-queued and marked as errored once the ACME order expires. ([`#9463`](https://github.com/cert-manager/cert-manager/pull/9463), [`@A-RYAN-1`](https://github.com/A-RYAN-1))
- Fixed the commented Gateway API config example in the Helm chart values to use `gatewayAPI.enabled` instead of the invalid `gatewayAPI.enable`. ([`#9008`](https://github.com/cert-manager/cert-manager/pull/9008), [`@mateenali66`](https://github.com/mateenali66))
- HTTP01 and DNS01 self-check waits now stop promptly when cert-manager begins shutting down, instead of sleeping through their current delay. ([`#9207`](https://github.com/cert-manager/cert-manager/pull/9207), [`@sebrandon1`](https://github.com/sebrandon1))
- Helm chart: quote the `http_proxy`, `https_proxy` and `no_proxy` values when rendering the controller Deployment env vars, so values like `*.example.com` no longer break the manifest. ([`#9402`](https://github.com/cert-manager/cert-manager/pull/9402), [`@pujitha24`](https://github.com/pujitha24))
- Ingress-shim no longer removes the applyset label from cached Ingress and Gateway objects ([`#9303`](https://github.com/cert-manager/cert-manager/pull/9303), [`@KR-Ravindra`](https://github.com/KR-Ravindra))
- Potentially breaking: fix a bug where a certificate bundle or CSR containing a valid certificate/request followed by a mislabelled PEM block (e.g. a private key in a combined cert+key file) was rejected with a misleading "malformed certificate" error; it now fails with an error naming the actual PEM block type found. Legacy but valid PEM labels (`X509 CERTIFICATE`, `X.509 CERTIFICATE`, `NEW CERTIFICATE REQUEST`) are still accepted. Note: a PEM block whose label doesn't match its expected type is now rejected even if its contents happen to be valid X.509 DER, which was previously accepted. ([`#9156`](https://github.com/cert-manager/cert-manager/pull/9156), [`@pujitha24`](https://github.com/pujitha24))
- Potentially breaking: the CA and SelfSigned issuers now reject a CSR that contains an unrecognized Extended Key Usage OID, so that an unapproved OID cannot reach a signed certificate. The request fails with reason `SigningError` (CA) or `ErrorGenerating` (SelfSigned). Only hand-built CSRs in CertificateRequest and CertificateSigningRequest resources are affected; Certificate resources are not. To fix a failing request, remove the OID from the CSR or use an issuer that supports it. CertificateRequest admission still accepts these CSRs, because Vault, Venafi, ACME and external issuers may support OIDs that `spec.usages` cannot express. For Go code that imports `pkg/util/pki`: `CertificateTemplateValidateAndOverrideKeyUsages` now returns an error for these CSRs, and so do `CertificateTemplateFromCertificateRequest` and `CertificateTemplateFromCertificateSigningRequest`, which use it. To keep unknown OIDs, call `CertificateTemplateFromCSR` with `CertificateTemplateValidateAndOverrideKeyUsagesAllowUnknownExtKeyUsage`. ([`#9676`](https://github.com/cert-manager/cert-manager/pull/9676), [`@ekanshbannsal`](https://github.com/ekanshbannsal))
- Potentially breaking: the Certificate webhook now rejects duplicate `dnsNames` and `ipAddresses`. IP addresses are compared by parsed value, so two spellings of one IPv6 address count as a duplicate. Existing Certificates that already contain duplicates remain updateable while those fields are unchanged. ([`#9322`](https://github.com/cert-manager/cert-manager/pull/9322), [`@roshpr`](https://github.com/roshpr))
- Potentially breaking: the Certificate webhook now validates `renewBeforePercentage` against the effective `renewBefore` (`duration * renewBeforePercentage / 100`), matching the renewal scheduler; it previously checked the complement. Creating a Certificate whose effective `renewBefore` is below the 5 minute minimum (for example `duration: 1h` with `renewBeforePercentage: 5`) is now rejected, and values outside 1-99 are rejected by the CRD schema. Existing Certificates remain updateable while `duration` and `renewBeforePercentage` are unchanged. ([`#9129`](https://github.com/cert-manager/cert-manager/pull/9129), [`@sueun-dev`](https://github.com/sueun-dev))
- Record Secret data failures, temporary certificate signing failures, and conflicting CertificateRequests as Warning events on the `Certificate` instead of only logging them. The certificates-request-manager controller now waits for the keymanager when the next private key does not match the Certificate spec, instead of repeatedly building a CSR that cannot be signed. ([`#9199`](https://github.com/cert-manager/cert-manager/pull/9199), [`@lunarwhite`](https://github.com/lunarwhite))
- Static CRD manifests no longer include the Helm keep annotation. ([`#9547`](https://github.com/cert-manager/cert-manager/pull/9547), [`@huong8373tt-beep`](https://github.com/huong8373tt-beep))
- The ACME HTTP-01 self-check no longer reflects the fetched response body in `Challenge.status.reason`, preventing disclosure of internal response contents reachable via redirects. The response is still available in the controller's debug logs. ([`#9035`](https://github.com/cert-manager/cert-manager/pull/9035), [`@FelixPhipps`](https://github.com/FelixPhipps))
- The DigitalOcean DNS-01 solver no longer leaves stale `_acme-challenge` TXT records behind when a zone has more than 20 TXT records. Previously, `CleanUp` silently failed to find (and therefore delete) challenge records in zones above that size because record lookups were not paginated. ([`#9101`](https://github.com/cert-manager/cert-manager/pull/9101), [`@Abmun`](https://github.com/Abmun))
- The Ingress, Gateway and ListenerSet shims deduplicate SANs after merging hosts and annotations, preserving first-seen order. DNS names and email addresses use exact-string comparison; IP addresses use parsed-address comparison. Existing Certificates with duplicate DNS names are updated. This can trigger re-issuance when the current CertificateRequest contains the duplicate names. IP-only differences do not trigger an update, so existing duplicate IP SANs can remain until another compared field changes. ([`#9627`](https://github.com/cert-manager/cert-manager/pull/9627), [`@askalf`](https://github.com/askalf))
- The Issuer and ClusterIssuer webhook now rejects a DNS01 solver that sets `acmeDNS` together with another provider. Previously the other provider was used and `acmeDNS` was silently ignored. Issuers that already have this combination can still be updated as long as that solver is not changed. ([`#9623`](https://github.com/cert-manager/cert-manager/pull/9623), [`@BahaaMattar`](https://github.com/BahaaMattar))
- The `IPAddressesFromStrings` function in the `pkg/util/pki` Go package now returns an error for an IPv6 address with a zone identifier, such as `fe80::1%eth0`, instead of returning no addresses and no error. ([`#9104`](https://github.com/cert-manager/cert-manager/pull/9104), [`@LunaWhispers`](https://github.com/LunaWhispers))
- The `requestmanager` and `issuing` controllers now only consume the Secret named by `status.nextPrivateKeySecretName` when it carries the `cert-manager.io/next-private-key` label and is owned by the Certificate, matching the invariant the `keymanager` controller already enforces. Previously a principal able to write the `certificates/status` subresource, but not to read Secrets, could name any Secret in the namespace and have its private key copied into `spec.secretName`. The `keymanager` controller no longer creates the next private key Secret under the name in `status.nextPrivateKeySecretName`. It always uses a generated name, records a `NotOwned` Warning event when the field names a Secret it does not own, and repoints the field at the Secret it owns rather than deleting that Secret when the two disagree. The Secret named by `spec.secretName` is never treated as a next private key Secret, even if `spec.secretTemplate` labels it as one. ([`#9224`](https://github.com/cert-manager/cert-manager/pull/9224), [`@wallrj`](https://github.com/wallrj))
- The acmesolver binary now registers the standard logging flags (`--logging-format`, `--log-flush-frequency`, `-v`, `--vmodule`), which were built but never bound to the command. Setting them on a solver Pod still requires controller-side changes tracked in #6021. ([`#9358`](https://github.com/cert-manager/cert-manager/pull/9358), [`@SaiPisey2`](https://github.com/SaiPisey2))
- The webhook now rejects Certificates whose `spec.nameConstraints.permitted.ipRanges` or `spec.nameConstraints.excluded.ipRanges` contain an invalid CIDR, rather than accepting a spec that can never be issued. ([`#9184`](https://github.com/cert-manager/cert-manager/pull/9184), [`@lunarwhite`](https://github.com/lunarwhite))
- Vault issuer: when Vault returns a certificate whose public key does not match the CSR, cert-manager now fails the CertificateRequest with a clear message. This mismatch comes from an issuer path that uses the `issue` endpoint instead of the `sign` endpoint. ([`#8630`](https://github.com/cert-manager/cert-manager/pull/8630), [`@rohansood10`](https://github.com/rohansood10))
- `MarshalSANs` now verifies that the SubjectAlternativeName extension it produces can be parsed back, and returns an error instead of emitting one that cannot. This rejects `otherName` and `x400Address` values supplied without the context-specific tag RFC 5280 requires, which previously produced an unreadable extension or, for `x400Address`, one that parsed back as a different name type. ([`#9192`](https://github.com/cert-manager/cert-manager/pull/9192), [`@hamodywe`](https://github.com/hamodywe))
- `SplitWithEscapeCSV` now rejects input that CSV parsing cannot read back unchanged — a CRLF inside a quoted field, or a trailing carriage return — instead of silently altering the value. A certificate subject value that cannot be encoded no longer fails issuance: only the affected Secret annotation is omitted. A certificate with a single empty subject value now stores that annotation as `""` instead of an empty string, so any existing Secret with one is rewritten once on upgrade. ([`#9157`](https://github.com/cert-manager/cert-manager/pull/9157), [`@hamodywe`](https://github.com/hamodywe))
- `cert-manager` now emits a Warning `Stalled` Event and an Info-level log on a Certificate when its current CertificateRequest has a `failureTime` set but no `Ready` condition, a state that previously stalled issuance silently. ([`#9128`](https://github.com/cert-manager/cert-manager/pull/9128), [`@pujitha24`](https://github.com/pujitha24))

### Other (Cleanup or Flake)

- Bumped the go directive in all go.mod files to 1.27 ([`#9440`](https://github.com/cert-manager/cert-manager/pull/9440), [`@FelixPhipps`](https://github.com/FelixPhipps))
- Ignore GO-2026-5932 in Trivy scans: the advisory flags `golang.org/x/crypto/openpgp` as unmaintained, but cert-manager does not use the `openpgp` sub-package ([`#8983`](https://github.com/cert-manager/cert-manager/pull/8983), [`@wallrj-cyberark`](https://github.com/wallrj-cyberark))
- It's possible now the get the request context from ChallengeRequest (package pkg/acme/webhook/apis/acme/v1alpha1) using the new Context() method ([`#9112`](https://github.com/cert-manager/cert-manager/pull/9112), [`@zak905`](https://github.com/zak905))
- Re-enabled the golangci-lint modernize/embedlit check and simplified struct literals to omit embedded field types ([`#9441`](https://github.com/cert-manager/cert-manager/pull/9441), [`@FelixPhipps`](https://github.com/FelixPhipps))
- Restore GOMAXPROCS handling to the default go runtime. ([`#9094`](https://github.com/cert-manager/cert-manager/pull/9094), [`@mindw`](https://github.com/mindw))
- The ACME client now uses upstream golang.org/x/crypto's support for ACME profiles. The failure reason recorded on an Order that requests an unsupported profile has new wording, and now lists the profiles the ACME server supports. Go code which imports `third_party/forked/acme` must replace `WithOrderProfile` with `WithOrderIssuanceProfile`; `Profiles`, `ErrCADoesNotSupportProfiles` and `ErrProfileNotInSetOfSupportedProfiles` are removed. ([`#9431`](https://github.com/cert-manager/cert-manager/pull/9431), [`@wallrj-cyberark`](https://github.com/wallrj-cyberark))
- The TTL of Cloudflare DNS01 challenge records is lowered from 120 seconds to 60 seconds — the minimum Cloudflare allows — so that stale challenge records expire from caching resolvers sooner. ([`#9161`](https://github.com/cert-manager/cert-manager/pull/9161), [`@wallrj`](https://github.com/wallrj))
- The cainjector leader election Role no longer grants access to the unused `cert-manager-cainjector-leader-election-core` lease. ([`#9667`](https://github.com/cert-manager/cert-manager/pull/9667), [`@DrFaust92`](https://github.com/DrFaust92))
- Upgrade go-ldap to v3.4.14, which introduces stricter validation of literal DNs in accordance with RFC 4514. This affects validation of the Certificate literalSubject field, which may now reject values that were previously accepted. ([`#9127`](https://github.com/cert-manager/cert-manager/pull/9127), [`@erikgb`](https://github.com/erikgb))
{/* END changelog v1.22.0-beta.0 */}
