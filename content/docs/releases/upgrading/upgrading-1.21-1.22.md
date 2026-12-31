---
title: Upgrading from v1.21 to v1.22
description: 'cert-manager installation: Upgrading v1.21 to v1.22'
---

Before upgrading cert-manager from 1.21 to 1.22, please read the following important notes about breaking changes in 1.22.

Upgrading does not reissue most existing certificates. Most of these changes take effect when a Certificate is next issued, or when you next edit it. There are four exceptions:

- A Certificate whose `spec.nameConstraints` changed since it was last issued is reissued, unless the `NameConstraints` feature gate is disabled ([cert-manager/cert-manager#9626](https://github.com/cert-manager/cert-manager/pull/9626)).
- If you upgrade from v1.21.3 or earlier, a Certificate managed by the Ingress, Gateway or ListenerSet shim whose DNS names contain duplicates is updated, which can trigger a reissue ([cert-manager/cert-manager#9627](https://github.com/cert-manager/cert-manager/pull/9627)).
- A Certificate managed by the Ingress, Gateway or ListenerSet shim whose `cert-manager.io/alt-names` annotation has whitespace after a comma is updated, which can trigger a reissue ([cert-manager/cert-manager#9306](https://github.com/cert-manager/cert-manager/pull/9306)).
- If you enable the alpha `ListenerSets` feature gate, a Certificate managed by the ListenerSet shim is updated, which can trigger a reissue, if its parent Gateway sets `cert-manager.io/private-key-algorithm` or `cert-manager.io/private-key-size` and the ListenerSet sets neither, because a ListenerSet now inherits them ([cert-manager/cert-manager#9684](https://github.com/cert-manager/cert-manager/pull/9684)). To keep the current key, set `cert-manager.io/private-key-algorithm: RSA` on the ListenerSet before you upgrade, and also `cert-manager.io/private-key-size` if the Certificate does not use the default RSA size of 2048, so that the ListenerSet does not inherit the Gateway's values.

1. **The default curve for ECDSA private keys has changed from P-256 to P-384.**

   This affects Certificates that set `spec.privateKey.algorithm: ECDSA`
   without setting `spec.privateKey.size`. P-256 remains fully supported; only
   the implicit default has changed.

   **This change does not re-issue anything by itself.** A stored P-256 key still
   satisfies a Certificate that leaves `spec.privateKey.size` unset, so
   affected Certificates stay `Ready` and keep their current key and
   certificate. They move to P-384 the next time they are issued.

   **Before you upgrade**, check any admission policy written against the old
   default. A policy that pins the ECDSA key size — for example an
   approver-policy `maxSize` of `256` — will deny the new P-384 requests once
   affected Certificates start renewing. Also check any limit on key type or
   curve at your issuer or CA, for example the `AllowedKeyAlgorithms` of an
   AWS ACM ACME endpoint. If the CA will not sign a P-384 request, the renewal
   fails and the certificate eventually expires.

   > 📖 See [ECDSA default key size](#ecdsa-default-key-size) below for the
   > full details, and
   > [Release 1.22 notes](../release-notes/release-notes-1.22.md) for more
   > information.

2. **ECDSA and Ed25519 Certificates no longer request `key encipherment`.**

   A Certificate with an ECDSA or Ed25519 private key and no `spec.usages` now
   requests only the `digital signature` key usage, as RFC 8813 and RFC 8410
   require. Previously it also requested `key encipherment`.

   Certificates managed by the Ingress or Gateway shim always have
   `spec.usages` set. In v1.22 the shim sets `digital signature` only when the
   Ingress, Gateway or ListenerSet sets `cert-manager.io/private-key-algorithm`
   to `ECDSA`, `Ed25519` or `MLDSA` and does not set `cert-manager.io/usages`. The shim
   does not change the usages of a Certificate it created before the upgrade,
   so that Certificate keeps requesting `key encipherment` until the shim
   updates it for another reason. To move it sooner, delete the Certificate,
   let the shim re-create it, and then run `cmctl renew` on it. If the
   controller runs with `--enable-certificate-owner-ref` (Helm value
   `enableCertificateOwnerRef: true`), deleting the Certificate also deletes
   its Secret, so the Ingress or Gateway has no certificate until the new one
   is issued.

   External issuers that check the CSR key usages with the cert-manager
   library will reject requests from ECDSA and Ed25519 Certificates with no
   `spec.usages` until they are updated. This includes
   issuers built with issuer-lib that call `CertificateTemplate()`
   ([cert-manager/issuer-lib#572](https://github.com/cert-manager/issuer-lib/issues/572)).
   If you use such an issuer, check that it has been updated before you
   upgrade. Until it has, set `spec.usages` explicitly on the affected
   Certificates, for example:

   ```yaml
   spec:
     usages:
       - digital signature
       - key encipherment
   ```

   Certificates managed by the Ingress or Gateway shim are not affected,
   because the shim always sets `spec.usages`, and the CertificateRequest
   carries those usages.

   > 📖 Read [ECDSA and Ed25519 Certificates no longer request `key encipherment`](../release-notes/release-notes-1.22.md#ecdsa-and-ed25519-certificates-no-longer-request-key-encipherment)
   > for more information.

3. **The webhook validates more strictly.**

   These checks reject input that used to produce a broken or unexpected
   certificate. In most cases you can still update an existing resource that
   breaks a rule, as long as you do not change the affected field. Before you
   upgrade, check any manifests you apply, for example in GitOps repositories,
   for:

   - duplicate entries in `spec.dnsNames` or `spec.ipAddresses`;
   - a `spec.renewBeforePercentage` that makes the effective `renewBefore`
     shorter than 5 minutes, or a value outside 1 to 99;
   - invalid CIDRs in `spec.nameConstraints`;
   - a `windowDuration` that is not greater than 0 in `spec.renewal.windows`;
   - a DNS-01 solver that sets `acmeDNS` together with another provider;
   - a `spec.literalSubject` that does not follow RFC 4514.

   The `spec.literalSubject` check also applies to Certificates that already
   exist. cert-manager parses `spec.literalSubject` whenever it creates a CSR,
   and the webhook checks it on every update. So a Certificate whose
   `literalSubject` no longer parses fails to renew, and cannot be updated
   until you fix the field. Check the `spec.literalSubject` of your existing
   Certificates, not only your manifests.

   cert-manager also rejects PEM certificate data that contains a block not
   labelled `CERTIFICATE` (or the legacy `X509 CERTIFICATE` or
   `X.509 CERTIFICATE`), and a CSR whose block is not labelled
   `CERTIFICATE REQUEST` (or the legacy `NEW CERTIFICATE REQUEST`), even if
   the block's contents are valid. This applies wherever cert-manager reads
   the data, for example a CA Issuer's Secret, not only
   in the webhook, so the exception for existing resources does not apply.
   Check those Secrets before you upgrade.

   > 📖 Read [Stricter validation](../release-notes/release-notes-1.22.md#stricter-validation)
   > for more information.

4. **`cnameStrategy: Follow` no longer follows CNAME records synthesized by a
   wildcard record.**

   If you delegate DNS-01 challenges with a wildcard record such as
   `*.example.com`, create an explicit CNAME record at
   `_acme-challenge.<domain>` instead. Its target must differ from the
   wildcard record's target: cert-manager treats a CNAME whose target matches
   the wildcard record's target as synthesized, and does not follow it.

   > 📖 Read [ACME](../release-notes/release-notes-1.22.md#acme) for more
   > information.

5. **ACME HTTP-01 solver Pods use the controller's log format.**

   When the controller runs with a non-default log format, such as `json`, the
   solver Pod gets the same `--logging-format` flag. Solver images older than
   v1.22 do not accept this flag.

   If you pin `--acme-http01-solver-image` to an older image and use a
   non-default log format, update the solver image to v1.22 as part of the
   upgrade. Otherwise the solver Pods will crash-loop.

   > 📖 Read [ACME](../release-notes/release-notes-1.22.md#acme) for more
   > information.

6. **With `ServerSideApply` enabled, the ingress-shim owns the whole
   Certificate spec it creates.**

   This only affects you if you enable the `ServerSideApply` feature gate. The
   ingress-shim now reverts manual edits to the Certificates it creates from
   Ingress and Gateway resources. Set those fields with annotations on the
   Ingress or Gateway instead.

   > 📖 Read [Server-side apply fixes](../release-notes/release-notes-1.22.md#server-side-apply-fixes)
   > for more information.

7. **A failed CNAME lookup now stops a DNS-01 challenge.**

   Before cert-manager looks for the TXT record of a DNS-01 challenge, it asks
   the nameserver whether the challenge name has a CNAME record. If the
   nameserver answers with an error such as `SERVFAIL` or `REFUSED`,
   cert-manager v1.22 reports the error and retries. Earlier versions ignored
   the error and carried on. This applies to the propagation check of every
   DNS-01 challenge, and to solvers that set `cnameStrategy: Follow`. Few
   installations will notice a difference in the propagation check, because
   its other lookups already stopped on these errors; it matters only for a
   nameserver that fails CNAME lookups but answers the others.

   **If you maintain a DNS-01 webhook solver**, its conformance tests may fail
   after you update the cert-manager Go module to v1.22, with this error:

   ```text
   error waiting for DNS record propagation: could not determine whether there is a CNAME record for "cert-manager-dns01-tests.example.com.": DNS query to nameservers [127.0.0.1:59351] returned response code SERVFAIL
   ```

   The cause is the DNS server that the tests start, not your DNS provider.
   The server in older copies of
   [cert-manager/webhook-example](https://github.com/cert-manager/webhook-example)
   answers `SERVFAIL` for every record type that it does not implement,
   including CNAME. Change it to return an empty answer for those record
   types, as in
   [`example/dns.go`](https://github.com/cert-manager/webhook-example/blob/d9d950599aca6fb93e38f75eb40025e08c6a7e8f/example/dns.go#L71-L75).

   > 📖 Read [ACME](../release-notes/release-notes-1.22.md#acme) for more
   > information.

## ECDSA default key size

### What changed

| `spec.privateKey` | v1.21 and earlier | v1.22 |
|---|---|---|
| `algorithm: ECDSA`, `size` unset | P-256 | P-384 |
| `algorithm: ECDSA`, `size: 256` | P-256 | P-256 |
| `algorithm: ECDSA`, `size: 384` | P-384 | P-384 |

### When an existing Certificate moves to P-384

This depends on `spec.privateKey.rotationPolicy`:

- With `rotationPolicy: Always` (the default), the Certificate moves to P-384
  at its next renewal, when a fresh key is generated. No action is required unless
  you want to stay with P-256.
- With `rotationPolicy: Never`, the P-256 key is kept and reused indefinitely,
  because cert-manager is not permitted to replace it. The Certificate keeps
  renewing as normal with its existing key, and a `ReusedLegacyKey` event
  records the situation each time it is issued.

### Moving a Certificate to P-384 sooner

Leave `spec.privateKey.size` unset, make sure `spec.privateKey.rotationPolicy`
is `Always`, and renew the Certificate:

```bash
cmctl renew my-certificate
```

### Staying on P-256

Set the size explicitly, which records the choice and is unaffected by any
future change to the default:

```yaml
spec:
  privateKey:
    algorithm: ECDSA
    size: 256
```

For Certificates managed by the Ingress or Gateway shim, set the
`cert-manager.io/private-key-size` annotation on the Ingress, Gateway or
ListenerSet that owns the Certificate instead, because the shim overwrites
manual edits to the Certificate it manages. A ListenerSet inherits
`cert-manager.io/private-key-algorithm` and `cert-manager.io/private-key-size`
from its parent Gateway as a pair, and only when it sets neither of them. If a
ListenerSet sets neither, set the size on the parent Gateway. If it sets
either one, set both on the ListenerSet: a ListenerSet that sets only
`cert-manager.io/private-key-size` does not inherit `ECDSA` from the Gateway,
so the shim treats the size as an RSA key size, rejects `256` with a
`BadConfig` event, and stops updating the ListenerSet's Certificates.
See [Securing Ingress Resources](../../usage/ingress.md) and
[Securing Gateway Resources](../../usage/gateway.md).

### Rolling back

If you need to roll back, roll back to cert-manager v1.21.4 or later.
v1.21.4 accepts a P-384 key when `spec.privateKey.size` is unset, so it does
not re-issue or block the Certificates that moved to P-384 on v1.22.
Those Certificates keep their P-384 key until they are next issued. v1.21
still generates P-256 keys by default, so with `rotationPolicy: Always` they
return to P-256 at their next renewal.

If you enabled the `ListenerSets` feature gate, v1.21 does not apply the parent
Gateway's `cert-manager.io/private-key-algorithm` and
`cert-manager.io/private-key-size` annotations to a ListenerSet. A Certificate
that got them from the Gateway is updated to the ListenerSet's own annotations
(by default an RSA key) and reissued. To avoid this, before you roll back, set
the annotations that the ListenerSet inherits from the Gateway on the
ListenerSet itself, with the Gateway's values.

A cert-manager release older than v1.21.4 expects a P-256 key when
`spec.privateKey.size` is unset. After a rollback to one of those releases, it
treats the P-384 key of each such Certificate as not matching the spec, and
those Certificates all become not `Ready` at once:

- With `rotationPolicy: Always`, cert-manager re-issues each of them with a
  new P-256 key.
- With `rotationPolicy: Never`, cert-manager cannot replace the key. The
  Certificate stays not `Ready` and stops renewing, with a
  `CannotRegenerateKey` event, until you change it.

If you must roll back to a release older than v1.21.4, first set
`spec.privateKey.size: 384` on those Certificates, which is the size of the
key they already hold. For Certificates managed by the Ingress or Gateway
shim, set the `cert-manager.io/private-key-size: "384"` annotation on the
Ingress, Gateway or ListenerSet that owns the Certificate instead.

## Next Steps

From here on, you can follow the [regular upgrade process](../../installation/upgrade.md).
